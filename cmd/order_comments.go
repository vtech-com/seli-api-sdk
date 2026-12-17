package cmd

import (
	"context"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var ordersCommentsCmd = &cobra.Command{
	Use:   "comments",
	Short: "Read and post an order's comments",
	Long: `Read and post the comments on one order. Only comments: the order's
generated history entries are never listed.

Both commands see only orders the key's owner may read: an unknown code,
another tenant's code and an unreadable order all return the same 404.

USAGE
  seli orders comments <command> <code> [<args>]`,
}

const orderCommentExample = `{ "id": "…", "createdAt": "2026-12-16T03:00:00.123Z",
            "body": "@[c3d4e5f6-a7b8-4012-8def-123456789012] Please confirm the delivery",
            "author": { "membershipId": "…", "name": "Trần Văn An" },
            "mentions": [ { "membershipId": "c3d4e5f6-a7b8-4012-8def-123456789012",
                            "name": "Lê Thị Hoa" } ] }`

const orderCommentFieldsHelp = `  body is the text exactly as stored: each mention is the markup
  @[<membershipId>] inside it. Read the names from mentions (in order of
  first mention), never from body. author is null when the poster holds no
  membership in the tenant; a name is null when no name source knows the
  member.`

var ordersCommentsListFlags listFlags

var ordersCommentsListCmd = &cobra.Command{
	Use:   "list <code>",
	Short: "List an order's comments",
	Long: `List the comments on one order, newest first by posting time.

PURPOSE
  Call GET /api/orders/{code}/comments. Comments only; the order's generated
  entries (status changes and the like) are not part of this list.

USAGE
  seli orders comments list <code> [--tenant <code>] [--page N] [--page-size N] [--all]

FLAGS
  <code>
      The order code, OR{N} (e.g. OR1042). Positional, required.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

` + listFlagsHelp + `

OUTPUT
  The comments are at .data, newest first. [] means the order has no
  comments, not that it is unreadable (that is exit 4).

` + orderCommentFieldsHelp + `

      {
        "data": [
          ` + orderCommentExample + `
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 3, "totalPages": 1 }
        }
      }

` + listOutputTail + `

  Exit 4 if no readable order has that code in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		code := args[0]
		requireNonEmpty("order code", code)
		return runList(cmd, &ordersCommentsListFlags, api.OrdersRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.OrderComment], error) {
				return c.ListOrderComments(ctx, t, code, pp)
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.OrderComment], error) {
				return c.ListAllOrderComments(ctx, t, code, pp)
			})
	},
}

var (
	ordersCommentsAddBody           string
	ordersCommentsAddMentions       []string
	ordersCommentsAddIdempotencyKey string
)

var ordersCommentsAddCmd = &cobra.Command{
	Use:   "add <code>",
	Short: "Post a comment on an order",
	Long: `Post one comment on an order, as the key's owner.

PURPOSE
  Call POST /api/orders/{code}/comments. This writes to the order: the
  comment is visible to everyone who can read the order and cannot be
  edited or deleted through the CLI. Posting needs only read access to the
  order, in any order status.

USAGE
  seli orders comments add <code> --body <text> [--mention <membershipId> ...]
                           [--idempotency-key <key>] [--tenant <code>]

FLAGS
  <code>
      The order code, OR{N} (e.g. OR1042). Positional, required.

  --body <text>
      The comment text. Required, not blank. At most 2000 characters,
      counted together with the mention markup the server adds (each
      mention adds @[<membershipId>], about 40 characters).

  --mention <membershipId>
      Mention a member: a membership id from members list (not a user id).
      Repeat it for several, at most 20. Each becomes @[<membershipId>]
      ahead of the text. An id that is not an active member of the tenant is
      DROPPED by the server while the comment still posts: compare
      .data.mentions with what you sent. A malformed UUID exits 5
      (INVALID_ID) without calling the server.

  --idempotency-key <key>
      Up to 255 printable ASCII characters, sent as the Idempotency-Key
      header. Re-running with the same key on the same order returns the
      first comment and posts nothing (meta.action "replayed"). Pass one
      whenever a retry is possible, so a timeout cannot post twice.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The comment as stored is at .data. meta.action is "created" when this call
  posted it, or "replayed" when the idempotency key was already used and
  nothing new was posted.

` + orderCommentFieldsHelp + `

      {
        "data": ` + orderCommentExample + `,
        "meta": { "tenant": "acme", "tenant_source": "flag", "action": "created" }
      }

  Exit 2 for a rejected key, 3 if the key is read-only, 4 if no readable
  order has that code, 5 for a body the server refuses (empty, over 2000
  characters with its markup, over 20 mentions, an unknown field), 7 when
  rate limited. On any non-zero exit nothing was written.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		code := args[0]
		requireNonEmpty("order code", code)
		if strings.TrimSpace(ordersCommentsAddBody) == "" {
			failValidation("--body is required and must not be blank")
		}
		if n := utf8.RuneCountInString(ordersCommentsAddBody); n > api.OrderCommentMaxBody {
			failValidation("--body holds %d characters; the limit is %d, mention markup included", n, api.OrderCommentMaxBody)
		}
		if n := len(ordersCommentsAddMentions); n > api.OrderCommentsMaxMentions {
			failValidation("--mention given %d times; the limit is %d", n, api.OrderCommentsMaxMentions)
		}
		for _, m := range ordersCommentsAddMentions {
			requireUUID("--mention", m)
		}
		if k := ordersCommentsAddIdempotencyKey; cmd.Flags().Changed("idempotency-key") && !validIdempotencyKey(k) {
			failValidation("--idempotency-key must be 1-%d printable ASCII characters", api.IdempotencyKeyMaxLen)
		}

		client, t, source := tenantClient(api.OrdersRequiresTenant)
		req := api.PostOrderCommentRequest{Body: ordersCommentsAddBody, Mentions: ordersCommentsAddMentions}
		comment, replayed, err := client.PostOrderComment(cmd.Context(), t, code, req, ordersCommentsAddIdempotencyKey)
		if err != nil {
			return handleErr(err)
		}
		action := actionCreated
		if replayed {
			action = actionReplayed
		}
		return output.Write(os.Stdout, comment, writeMeta(t, source, action))
	},
}

// validIdempotencyKey reports whether k is 1-255 printable ASCII characters,
// the form the spec states for the Idempotency-Key header.
func validIdempotencyKey(k string) bool {
	if k == "" || len(k) > api.IdempotencyKeyMaxLen {
		return false
	}
	for i := 0; i < len(k); i++ {
		if k[i] < 0x20 || k[i] > 0x7e {
			return false
		}
	}
	return true
}

func init() {
	ordersCommentsListFlags.register(ordersCommentsListCmd)

	f := ordersCommentsAddCmd.Flags()
	f.StringVar(&ordersCommentsAddBody, "body", "", "comment text (required, 1-2000 characters)")
	f.StringArrayVar(&ordersCommentsAddMentions, "mention", nil, "membership id to mention (repeatable, at most 20)")
	_ = ordersCommentsAddCmd.MarkFlagRequired("body")
	f.StringVar(&ordersCommentsAddIdempotencyKey, "idempotency-key", "", "Idempotency-Key header; a repeat posts nothing")

	// ordersCmd registers ordersCommentsCmd itself (cmd/orders.go), after list
	// and get: this file's init runs first, and registration order is display order.
	ordersCommentsCmd.AddCommand(ordersCommentsListCmd, ordersCommentsAddCmd)
}
