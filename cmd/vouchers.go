package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var vouchersCmd = &cobra.Command{
	Use:   "vouchers",
	Short: "Read cash and bank vouchers",
	Long: `Read the tenant's vouchers: receipts (money in), disbursements (money out)
and transfers between two funds. Read-only. Every call sees only the vouchers
the key's owner may view through their funds; responses are never cached.

USAGE
  seli vouchers <command> [<args>]`,
}

// voucherFieldsHelp explains the fields list and get share.
const voucherFieldsHelp = `  amount is an exact decimal string, and kind says
  the direction (receipt in, disbursement out, transfer from fund to
  destFund). state is draft, submitted, rejected, posted or cancelled: only
  posted has been posted, so do not add the others into money received or
  paid. businessDate is when the money moved; createdAt is when the voucher
  was recorded.

  destFund is null except on a transfer. A fund whose code and name are null
  is one the key's owner cannot read, not an unnamed fund. storeCodes are the
  stores linked to the source fund now, not when the voucher was recorded.
  transferReference is the bank transaction code; null on a cash fund or when
  not entered. In counterparty, counterpart is the payer or payee, partyName
  the person who handed over or took the money, and customer or supplier the
  linked record, null when there is none.`

const voucherSampleFields = `"id": "…", "code": "RC-ACME-111", "kind": "receipt",
            "state": "posted", "businessDate": "2026-12-18T03:00:00.000Z",
            "amount": "1250000", "currencyCode": "VND",
            "fund": { "id": "…", "code": "CASH-01", "name": "…" },
            "destFund": null, "storeCodes": [ "S01" ],
            "category": { "id": "…", "name": "…" },
            "counterparty": {
              "counterpart": "…", "partyName": null, "partyAddress": null,
              "customer": { "id": "…", "code": "C-77", "name": "…", "phone": null },
              "supplier": null },
            "transferReference": null, "createdAt": "…"`

var (
	vouchersListFlags            listFlags
	vouchersListKind             string
	vouchersListState            []string
	vouchersListFundID           string
	vouchersListStoreID          string
	vouchersListCategoryID       string
	vouchersListBusinessDateFrom string
	vouchersListBusinessDateTo   string
	vouchersListSearch           string
)

var vouchersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List vouchers",
	Long: `List vouchers, newest business date first.

PURPOSE
  Call GET /api/vouchers. Every filter narrows the set the key's owner can
  read; none widens it, and different filters combine with AND.

USAGE
  seli vouchers list [--tenant <code>] [--kind <kind>] [--state <state> ...]
                     [--fund-id <uuid>] [--store-id <uuid>] [--category-id <uuid>]
                     [--business-date-from D] [--business-date-to D]
                     [--search <text>] [--page N] [--page-size N] [--all]
  (D is a day, YYYY-MM-DD)

FLAGS
  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  --kind <kind>
      receipt, disbursement or transfer. One value.

  --state <state>
      draft, submitted, rejected, posted or cancelled. Repeat it to match
      several states. Without it every state is listed, cancelled included.

  --fund-id <uuid>
      The fund, or the destination fund of a transfer.

  --store-id <uuid>
      A store (an id from stores list). Matches a voucher whose fund is
      linked to the store now, or a transfer whose destination fund is; that
      store may then be missing from storeCodes, which covers the source fund
      only.

  --category-id <uuid>
      The category and everything under it.

      A malformed UUID in any of these three exits 5 (INVALID_ID) without
      calling the server.

  --business-date-from YYYY-MM-DD
  --business-date-to YYYY-MM-DD
      Inclusive bounds on the business day, in the tenant's timezone.

  --search <text>
      Part of the voucher code only; it does not match names or notes. At
      most 256 characters. Sent as the API's q parameter.

      A filter flag given an empty value exits 5 without calling the server.

` + listFlagsHelp + `

OUTPUT
  The vouchers are at .data. The API returns no money totals: to total a
  period, fetch every page with --all and add the amounts per kind and
  currency.

` + voucherFieldsHelp + `

      {
        "data": [
          { ` + voucherSampleFields + ` }
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 111, "totalPages": 6 }
        }
      }

  note, the posting times and the order lines are on vouchers get only.

` + listOutputTail,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		requireFilterValues(cmd)
		requireOptionalUUIDs("--fund-id", vouchersListFundID)
		requireOptionalUUIDs("--store-id", vouchersListStoreID)
		requireOptionalUUIDs("--category-id", vouchersListCategoryID)
		params := func(pp api.PageParams) api.ListVouchersParams {
			return api.ListVouchersParams{PageParams: pp, Kind: vouchersListKind, State: vouchersListState,
				FundID: vouchersListFundID, StoreID: vouchersListStoreID, CategoryID: vouchersListCategoryID,
				BusinessDateFrom: vouchersListBusinessDateFrom, BusinessDateTo: vouchersListBusinessDateTo,
				Q: vouchersListSearch}
		}
		return runList(cmd, &vouchersListFlags, api.VouchersRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Voucher], error) {
				return c.ListVouchers(ctx, t, params(pp))
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Voucher], error) {
				return c.ListAllVouchers(ctx, t, params(pp))
			})
	},
}

var vouchersGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get a voucher by code",
	Long: `Get one voucher with its note, posting times and order lines.

PURPOSE
  Call GET /api/vouchers/{code}. An unknown code, another tenant's code and a
  voucher the key's owner may not read all return the same 404.

USAGE
  seli vouchers get <code> [--tenant <code>]

FLAGS
  <code>
      The voucher code (e.g. RC-ACME-111). Positional, required. It never
      changes after creation.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The voucher is at .data: every field vouchers list has, plus note,
  rejectionReason, submittedAt, postedAt, rejectedAt, cancelledAt and lines.
  Each line is an amount and the order it pays: salesOrderCode or
  purchaseOrderCode, null when it has none. [] means the voucher has no
  lines, not that it has no amount. Attachments and the state history are not
  available through the API.

` + voucherFieldsHelp + `

      {
        "data": { ` + voucherSampleFields + `,
            "note": null, "rejectionReason": null, "submittedAt": "…",
            "postedAt": "…", "rejectedAt": null, "cancelledAt": null,
            "lines": [ { "id": "…", "salesOrderCode": "OR1042",
                         "purchaseOrderCode": null, "amount": "1250000" } ] },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }

  Exit 4 if no readable voucher has that code in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireNonEmpty("voucher code", args[0])
		client, t, source := tenantClient(api.VouchersRequiresTenant)
		voucher, err := client.GetVoucher(cmd.Context(), t, args[0])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, voucher, itemMeta(t, source))
	},
}

func init() {
	vouchersListFlags.register(vouchersListCmd)
	f := vouchersListCmd.Flags()
	f.StringVar(&vouchersListKind, "kind", "", "receipt, disbursement or transfer")
	f.StringArrayVar(&vouchersListState, "state", nil, "filter by posting state (repeatable)")
	f.StringVar(&vouchersListFundID, "fund-id", "", "source fund, or destination fund of a transfer")
	f.StringVar(&vouchersListStoreID, "store-id", "", "store linked to the voucher's fund now")
	f.StringVar(&vouchersListCategoryID, "category-id", "", "category and its whole subtree")
	f.StringVar(&vouchersListBusinessDateFrom, "business-date-from", "", "inclusive lower bound on business day (YYYY-MM-DD)")
	f.StringVar(&vouchersListBusinessDateTo, "business-date-to", "", "inclusive upper bound on business day (YYYY-MM-DD)")
	f.StringVar(&vouchersListSearch, "search", "", "match part of the voucher code")

	vouchersCmd.AddCommand(vouchersListCmd, vouchersGetCmd)
	rootCmd.AddCommand(vouchersCmd)
}
