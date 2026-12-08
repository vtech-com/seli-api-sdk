package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var storesCmd = &cobra.Command{
	Use:   "stores",
	Short: "Read stores and manage who works at them",
	Long: `Read the tenant's stores, and post members to a store with roles there.

USAGE
  seli stores <command> [<args>]
  seli stores members <command> [<args>]`,
}

var (
	storesListFlags  listFlags
	storesListStatus string
)

var storesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List stores",
	Long: `List the tenant's live stores.

PURPOSE
  Call GET /api/stores. Use it to turn a store's name or code into the
  storeId that role-assignments and stores members take. Soft-deleted stores
  are never listed; inactive ones are, marked by status. Ordered by code.

USAGE
  seli stores list [--tenant <code>] [--status active|inactive] [--page N] [--page-size N] [--all]

FLAGS
  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  --status active|inactive
      Filter by store status. Omitted by default (both). Any other value is a
      400 from the server (exit 5).

` + listFlagsHelp + `

OUTPUT
  The stores are at .data. meta names the tenant and carries the API's
  pagination object as sent:

      {
        "data": [
          { "id": "d4e5f6a7-b8c9-0123-def4-567890123456", "code": "S01",
            "name": "Main street", "status": "active" }
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 3, "totalPages": 1 }
        }
      }

` + listOutputTail,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		params := func(pp api.PageParams) api.ListStoresParams {
			return api.ListStoresParams{PageParams: pp, Status: storesListStatus}
		}
		return runList(cmd, &storesListFlags, api.StoresRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Store], error) {
				return c.ListStores(ctx, t, params(pp))
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Store], error) {
				return c.ListAllStores(ctx, t, params(pp))
			})
	},
}

var storesMembersCmd = &cobra.Command{
	Use:   "members",
	Short: "Post members to a store, suspend them, remove them",
	Long: `Manage a store's postings: which members work at the store, with which roles.

Writes need a write-enabled key whose owner is the tenant owner or holds
iam:admin; an iam:admin who is not the owner may not change an owner's
posting. Malformed, unknown and foreign ids all return 404.

USAGE
  seli stores members <command> [<args>]`,
}

const postingExample = `      {
        "data": {
          "id": "f6a7b8c9-d0e1-2345-f678-901234567890",
          "storeId": "d4e5f6a7-b8c9-0123-def4-567890123456",
          "membershipId": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
          "status": "%s",
          "createdAt": "2026-12-01T09:30:00.000Z"%s
        },
        "meta": { "tenant": "acme", "tenant_source": "flag", "action": "%s" }
      }`

const storeMemberArgs = `  <storeId>
      Store UUID (an id from stores list). Positional, required.

  <membershipId>
      Membership UUID of the member posted at the store. Positional, required.

  A malformed UUID exits 5 (INVALID_ID) without calling the server.`

var (
	smAddMembershipID string
	smAddRoleIDs      []string
)

var storesMembersAddCmd = &cobra.Command{
	Use:   "add <storeId>",
	Short: "Post a member to a store with roles",
	Long: `Post a member to a store and grant them roles there.

PURPOSE
  Call POST /api/stores/{storeId}/members. The posting and every grant are
  one transaction: either all of it happens or none does. Audited.

USAGE
  seli stores members add <storeId> --membership-id <uuid> --role-id <uuid> [--role-id <uuid> ...] [--tenant <code>]

FLAGS
  <storeId>
      Store UUID (an id from stores list). Positional, required.

  --membership-id <uuid>
      The member to post (an id from members list). Required.

  --role-id <uuid>
      A role to grant at the store. Repeat it for several roles: 1 to 50,
      no duplicates. Required at least once.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  A malformed UUID exits 5 (INVALID_ID) without calling the server.

OUTPUT
  The posting is at .data with the grants it made at .data.roleAssignments,
  and meta.action is "created":

` + sprintfExample(postingExample, "active", `,
          "roleAssignments": [
            { "id": "…", "membershipId": "…", "roleId": "…", "storeId": "…", "createdAt": "…" }
          ]`, "created") + `

  Exit 3 if the key may not do this, 4 if the store, member or a role is not
  in the tenant, 5 if a role carries iam:admin (it cannot be pinned to a
  store), 8 if the member already holds one of the roles at this store; on 8
  nothing from the call is kept.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("store id", args[0])
		requireUUID("--membership-id", smAddMembershipID)
		for _, id := range smAddRoleIDs {
			requireUUID("--role-id", id)
		}
		client, t, source := tenantClient(api.StoresRequiresTenant)
		posting, err := client.AddStoreMember(cmd.Context(), t, args[0],
			api.AddStoreMemberRequest{MembershipID: smAddMembershipID, RoleIDs: smAddRoleIDs})
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, posting, writeMeta(t, source, actionCreated))
	},
}

var smUpdateStatus string

var storesMembersUpdateCmd = &cobra.Command{
	Use:   "update <storeId> <membershipId>",
	Short: "Suspend or reactivate a store member",
	Long: `Set a member's posting at a store to active or suspended.

PURPOSE
  Call PATCH /api/stores/{storeId}/members/{membershipId}. Suspending keeps
  the member's grants but stops them applying, at once; reactivating restores
  them. Setting the status the posting already has still succeeds and is
  audited.

USAGE
  seli stores members update <storeId> <membershipId> --status active|suspended [--tenant <code>]

FLAGS
` + storeMemberArgs + `

  --status active|suspended
      The new posting status. Required.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The posting as it now stands is at .data, and meta.action is "updated":

` + sprintfExample(postingExample, "suspended", "", "updated") + `

  Exit 3 if the key may not do this, 4 if the member is not posted there.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("store id", args[0])
		requireUUID("membership id", args[1])
		if smUpdateStatus != "active" && smUpdateStatus != "suspended" {
			failValidation("--status must be active or suspended, got %q", smUpdateStatus)
		}
		client, t, source := tenantClient(api.StoresRequiresTenant)
		posting, err := client.UpdateStoreMember(cmd.Context(), t, args[0], args[1],
			api.UpdateStoreMemberRequest{Status: smUpdateStatus})
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, posting, writeMeta(t, source, actionUpdated))
	},
}

var smRemoveYes bool

var storesMembersRemoveCmd = &cobra.Command{
	Use:   "remove <storeId> <membershipId>",
	Short: "Remove a member from a store",
	Long: `Remove a member's posting at a store.

PURPOSE
  Call DELETE /api/stores/{storeId}/members/{membershipId}. Removes the
  posting and every grant pinned to that store. The member's tenant-wide
  grants and their grants at other stores stay. To stop access but keep the
  grants, suspend instead (stores members update --status suspended).

USAGE
  seli stores members remove <storeId> <membershipId> --yes [--tenant <code>]

FLAGS
` + storeMemberArgs + `

  --yes
      Confirm the removal. Without it the command exits 5
      (CONFIRMATION_REQUIRED) and sends nothing.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The posting that was removed is at .data, and meta.action is "deleted": the
  posting no longer exists, whatever .data.status says.

` + sprintfExample(postingExample, "active", "", "deleted") + `

  Exit 3 if the key may not do this, 4 if the member is not posted there
  (including a repeat remove).`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("store id", args[0])
		requireUUID("membership id", args[1])
		requireYes(smRemoveYes, "removing a member from a store")
		client, t, source := tenantClient(api.StoresRequiresTenant)
		posting, err := client.RemoveStoreMember(cmd.Context(), t, args[0], args[1])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, posting, writeMeta(t, source, actionDeleted))
	},
}

func init() {
	storesListFlags.register(storesListCmd)
	storesListCmd.Flags().StringVar(&storesListStatus, "status", "", "filter by store status (active, inactive)")

	storesMembersAddCmd.Flags().StringVar(&smAddMembershipID, "membership-id", "", "membership to post to the store")
	storesMembersAddCmd.Flags().StringArrayVar(&smAddRoleIDs, "role-id", nil, "role to grant at the store (repeatable)")
	_ = storesMembersAddCmd.MarkFlagRequired("membership-id")
	_ = storesMembersAddCmd.MarkFlagRequired("role-id")

	storesMembersUpdateCmd.Flags().StringVar(&smUpdateStatus, "status", "", "active or suspended")
	_ = storesMembersUpdateCmd.MarkFlagRequired("status")

	storesMembersRemoveCmd.Flags().BoolVar(&smRemoveYes, "yes", false, "confirm the removal")

	storesMembersCmd.AddCommand(storesMembersAddCmd, storesMembersUpdateCmd, storesMembersRemoveCmd)
	storesCmd.AddCommand(storesListCmd, storesMembersCmd)
	rootCmd.AddCommand(storesCmd)
}
