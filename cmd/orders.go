package cmd

import (
	"context"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var ordersCmd = &cobra.Command{
	Use:   "orders",
	Short: "Read orders and their comments",
	Long: `Read the tenant's orders, and read or post an order's comments. Every call
sees only the orders the key's owner may read; responses are never cached.

USAGE
  seli orders <command> [<args>]`,
}

var (
	ordersListFlags       listFlags
	ordersListStatus      []string
	ordersListStoreID     string
	ordersListCreatedFrom string
	ordersListCreatedTo   string
	ordersListSearch      string
	ordersListLifecycle   = map[string]*string{ // flag name → value, for the lifecycle-day bounds
		"confirmed-from": new(string), "confirmed-to": new(string),
		"issued-from": new(string), "issued-to": new(string),
		"completed-from": new(string), "completed-to": new(string),
		"cancelled-from": new(string), "cancelled-to": new(string),
		"updated-from": new(string), "updated-to": new(string),
	}
	ordersListHasInvoiceInfo bool
	ordersListInclude        []string
)

// ordersInclude validates --include against the API's block names and drops
// repeats, so a typo fails here with the accepted list instead of as a 400.
func ordersInclude(raw []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range raw {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			continue
		}
		if !slices.Contains(api.OrdersIncludeBlocks, v) {
			failValidation("--include: unknown block %q; accepted: %s", v, strings.Join(api.OrdersIncludeBlocks, ", "))
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

var ordersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List orders",
	Long: `List orders, newest first.

PURPOSE
  Call GET /api/orders. Every filter narrows the set the key's owner can
  read; none widens it, and all filters combine with AND. The order total
  here is the exact, unrounded figure. With --include each row also carries
  its lines, money, payment and invoice snapshot exactly as orders get has
  them, so a VAT invoice export needs one call per page instead of one per
  order.

USAGE
  seli orders list [--tenant <code>] [--status <state> ...] [--store-id <uuid>]
                   [--created-from D] [--created-to D]
                   [--confirmed-from D] [--confirmed-to D]
                   [--issued-from D] [--issued-to D]
                   [--completed-from D] [--completed-to D]
                   [--cancelled-from D] [--cancelled-to D]
                   [--updated-from D] [--updated-to D]
                   [--has-invoice-info] [--include <block>,...] [--search <text>]
                   [--page N] [--page-size N] [--all]
  (D is a day, YYYY-MM-DD)

FLAGS
  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  --status <state>
      Filter by order state: draft, in_review, confirmed, processing,
      on_hold, completed or cancelled. Repeat it to match several states.

  --store-id <uuid>
      Only one store's orders (an id from stores list). A malformed UUID
      exits 5 (INVALID_ID) without calling the server.

  --created-from YYYY-MM-DD
  --created-to YYYY-MM-DD
      Inclusive bounds on the day the order was created, in the tenant's
      timezone.

  --confirmed-from YYYY-MM-DD
  --confirmed-to YYYY-MM-DD
  --issued-from YYYY-MM-DD
  --issued-to YYYY-MM-DD
  --completed-from YYYY-MM-DD
  --completed-to YYYY-MM-DD
  --cancelled-from YYYY-MM-DD
  --cancelled-to YYYY-MM-DD
  --updated-from YYYY-MM-DD
  --updated-to YYYY-MM-DD
      Inclusive bounds on the day the order was confirmed, issued (its goods
      first left the warehouse), completed, cancelled or last changed, in the
      tenant's timezone. An order with no such time never matches that bound
      (a never-confirmed order is excluded by either confirmation bound; an
      order whose goods have not left is excluded by either issue bound). A
      cancelled or on-hold order keeps its confirmedAt and issuedAt: add
      --status to drop it. Paging over a day still being confirmed can
      shift between pages, so export closed days. A malformed day exits 5.

  --has-invoice-info
      Keep only orders that hold an invoice snapshot (sent as
      hasInvoiceInfo=true; the API has no "false" form).

  --include <block>
      Attach blocks to every row: lines, money, payment, invoice. Repeat the
      flag or comma-separate the values. invoice adds the invoiceInfo key.
      An unknown block exits 5 (VALIDATION_ERROR) without calling the server.
      With --include the API serves at most 50 rows a page: --page-size is
      capped at 50 and --all pages by 50.

  --search <text>
      Match the order code or the customer name, ignoring accents and case;
      at most 256 characters. Sent as the API's q parameter.

` + listFlagsHelp + `

OUTPUT
  The orders are at .data. total is an exact decimal string. Nullable fields
  are always present: null means unknown or not set, never zero.
  noInvoice is on every row: true means the buyer asked for no invoice.

      {
        "data": [
          { "id": "…", "code": "OR1042", "status": "confirmed",
            "channel": "counter", "goodsFlow": "pass_through",
            "storeId": "…", "storeCode": "S01",
            "customerId": "…", "customerCode": "C-77", "customerName": "…",
            "customerPhone": null, "lineCount": 3, "total": "1250000.5",
            "createdAt": "2026-11-20T03:12:00.000Z",
            "updatedAt": "…", "confirmedAt": "…", "issuedAt": null,
            "completedAt": null, "cancelledAt": null, "noInvoice": false }
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 154, "totalPages": 8 }
        }
      }

  With --include, each row adds the requested blocks, each exactly as
  orders get has it: "lines" (array), "money" (object), "payment" (object
  or null) and, for invoice, "invoiceInfo" (object or null; null means the
  order holds no invoice snapshot). A block key absent from a row was not
  requested; it does not mean the order has none.

` + listOutputTail,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if ordersListStoreID != "" {
			requireUUID("--store-id", ordersListStoreID)
		}
		include := ordersInclude(ordersListInclude)
		ordersListFlags.maxPageSize = 0
		if len(include) > 0 {
			ordersListFlags.maxPageSize = api.OrdersIncludeMaxPageSize
		}
		day := func(name string) string { return *ordersListLifecycle[name] }
		params := func(pp api.PageParams) api.ListOrdersParams {
			return api.ListOrdersParams{PageParams: pp, Status: ordersListStatus, StoreID: ordersListStoreID,
				CreatedFrom: ordersListCreatedFrom, CreatedTo: ordersListCreatedTo, Q: ordersListSearch,
				ConfirmedFrom: day("confirmed-from"), ConfirmedTo: day("confirmed-to"),
				IssuedFrom: day("issued-from"), IssuedTo: day("issued-to"),
				CompletedFrom: day("completed-from"), CompletedTo: day("completed-to"),
				CancelledFrom: day("cancelled-from"), CancelledTo: day("cancelled-to"),
				UpdatedFrom: day("updated-from"), UpdatedTo: day("updated-to"),
				HasInvoiceInfo: ordersListHasInvoiceInfo, Include: include}
		}
		return runList(cmd, &ordersListFlags, api.OrdersRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.OrderSummary], error) {
				return c.ListOrders(ctx, t, params(pp))
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.OrderSummary], error) {
				return c.ListAllOrders(ctx, t, params(pp))
			})
	},
}

var ordersGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get an order by code",
	Long: `Get one order with its invoice snapshot, customer, destination, payment,
lines, money, creator, participants and goods state.

PURPOSE
  Call GET /api/orders/{code}. An unknown code, another tenant's code and an
  order the key's owner may not read all return the same 404.

USAGE
  seli orders get <code> [--tenant <code>]

FLAGS
  <code>
      The order code, OR{N} (e.g. OR1042). Positional, required.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The order is at .data. Every money figure is an exact decimal string, and a
  missing price is null, never zero: do not read null as free. customer,
  destination, payment, lines, money and invoiceInfo are passed through
  exactly as the API sends them. Each line carries its VAT rate and
  discount. On a line, manualPriceByMembershipId, manualPriceAt and
  manualPriceReplaced say who set the current price by hand, when, and which
  resolved price the first manual edit replaced; all three are null on a line
  never priced by hand. money carries the VAT per rate group (groups, netTotal,
  vatTotal). noInvoice true means the buyer asked for no invoice;
  invoiceInfo null means the order holds no invoice snapshot.

  issuedAt is when the goods first left the warehouse; null until they do,
  and kept if the order is later put on hold or cancelled.
  createdBy is { membershipId, name }; null means a system or agent write,
  not an unknown creator. participants lists the members who work on the
  order, one relation each: owner (mainly responsible), sales (who sold it),
  support, follower, referrer (who referred the buyer), in that order. Read
  relation before naming anyone: the first entry is not always the seller.
  [] means nobody is on it.
  goods is the goods state, passed through as the API sends it:
  passThrough (true when the goods do not leave through a warehouse; then
  requests, lines and outbounds are empty by design), allocationState,
  girStatus (the live goods-issue request), requests (every goods-issue
  request, cancelled ones included, newest first), lines (per catalog line:
  ordered, allocated, issued, unallocated) and outbounds (code,
  shipmentCode, status, warehouseCode, totalQuantity). goods null means
  the order is not confirmed yet, has no goods card, or the key's owner
  cannot read it: it does NOT mean the order has no goods.

      {
        "data": {
          "id": "…", "code": "OR1042", "status": "confirmed",
          "channel": "counter", "goodsFlow": "pass_through", "storeId": "…",
          "storeCode": "S01", "currencyCode": "VND", "note": null,
          "createdAt": "…", "updatedAt": "…", "confirmedAt": "…",
          "issuedAt": "…", "completedAt": null, "cancelledAt": null,
          "cancelledReason": null,
          "noInvoice": false,
          "invoiceInfo": { "buyerName": "…", "legalName": "…", "taxCode": "…",
                           "address": "…", "email": null },
          "customer": { "id": "…", "code": "C-77", "name": "…", "phone": null },
          "destination": { "formattedAddress": "…", "pickupAtStore": false,
                           "recipientName": "…", "recipientPhone": "…" },
          "payment": { "status": "part_paid", "paid": "500000", "remaining": "750000.5",
                       "creditPaid": "0", "fundTypes": [ … ] },
          "lines": [ { "lineId": "…", "name": "…", "quantity": 2, "unitPrice": "…",
                       "priceSource": "manual", "manualPriceByMembershipId": "…",
                       "manualPriceAt": "…", "manualPriceReplaced": "120000", … } ],
          "money": { "amount": "…", "lineValue": "…", "manualDiscount": "0",
                     "campaignDiscount": "0", "taxMode": "…", "priceBasis": "…",
                     "netTotal": "…", "vatTotal": "…", "total": "…",
                     "groups": [ { "rate": "…", "net": "…", "vat": "…" } ],
                     "lines": [ … ] },
          "createdBy": { "membershipId": "…", "name": "…" },
          "participants": [ { "membershipId": "…", "name": "…", "relation": "sales" } ],
          "goods": { "passThrough": false, "allocationState": "allocated",
                     "girStatus": "in_progress",
                     "requests": [ { "code": "GIR-000012", "status": "in_progress", … } ],
                     "lines": [ { "lineId": "…", "ordered": 10, "allocated": 5,
                                  "issued": 4, "unallocated": 1 } ],
                     "outbounds": [ { "code": "OB-123", "shipmentCode": "OUT-1042",
                                      "status": "…", "warehouseCode": "…",
                                      "totalQuantity": 5 } ] }
        },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }

  Exit 4 if no readable order has that code in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireNonEmpty("order code", args[0])
		client, t, source := tenantClient(api.OrdersRequiresTenant)
		order, err := client.GetOrder(cmd.Context(), t, args[0])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, order, itemMeta(t, source))
	},
}

func init() {
	ordersListFlags.register(ordersListCmd)
	f := ordersListCmd.Flags()
	f.StringArrayVar(&ordersListStatus, "status", nil, "filter by order state (repeatable)")
	f.StringVar(&ordersListStoreID, "store-id", "", "only this store's orders")
	f.StringVar(&ordersListCreatedFrom, "created-from", "", "inclusive lower bound on creation day (YYYY-MM-DD)")
	f.StringVar(&ordersListCreatedTo, "created-to", "", "inclusive upper bound on creation day (YYYY-MM-DD)")
	f.StringVar(&ordersListSearch, "search", "", "match order code or customer name")
	for _, name := range []string{"confirmed", "issued", "completed", "cancelled", "updated"} {
		f.StringVar(ordersListLifecycle[name+"-from"], name+"-from", "", "inclusive lower bound on "+name+" day (YYYY-MM-DD)")
		f.StringVar(ordersListLifecycle[name+"-to"], name+"-to", "", "inclusive upper bound on "+name+" day (YYYY-MM-DD)")
	}
	f.BoolVar(&ordersListHasInvoiceInfo, "has-invoice-info", false, "only orders holding an invoice snapshot")
	f.StringSliceVar(&ordersListInclude, "include", nil, "attach blocks to each row: lines,money,payment,invoice (max 50 rows a page)")

	ordersCmd.AddCommand(ordersListCmd, ordersGetCmd, ordersCommentsCmd)
	rootCmd.AddCommand(ordersCmd)
}
