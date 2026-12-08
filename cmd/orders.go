package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var ordersCmd = &cobra.Command{
	Use:   "orders",
	Short: "Read orders",
	Long: `Read the tenant's orders. Every read sees only the orders the key's owner may
read; responses are never cached.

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
)

var ordersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List orders",
	Long: `List orders, newest first.

PURPOSE
  Call GET /api/orders. Every filter narrows the set the key's owner can
  read; none widens it. The order total here is the exact, unrounded figure;
  the rounded money object is on orders get only.

USAGE
  seli orders list [--tenant <code>] [--status <state> ...] [--store-id <uuid>]
                   [--created-from YYYY-MM-DD] [--created-to YYYY-MM-DD] [--search <text>]
                   [--page N] [--page-size N] [--all]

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

  --search <text>
      Match the order code or the customer name, ignoring accents and case;
      at most 256 characters. Sent as the API's q parameter.

` + listFlagsHelp + `

OUTPUT
  The orders are at .data. total is an exact decimal string. Nullable fields
  are always present: null means unknown or not set, never zero.

      {
        "data": [
          { "id": "…", "code": "OR1042", "status": "confirmed",
            "channel": "counter", "goodsFlow": "pass_through",
            "storeId": "…", "storeCode": "S01",
            "customerId": "…", "customerCode": "C-77", "customerName": "…",
            "customerPhone": null, "lineCount": 3, "total": "1250000.5",
            "createdAt": "2026-11-20T03:12:00.000Z" }
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 154, "totalPages": 8 }
        }
      }

` + listOutputTail,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if ordersListStoreID != "" {
			requireUUID("--store-id", ordersListStoreID)
		}
		params := func(pp api.PageParams) api.ListOrdersParams {
			return api.ListOrdersParams{PageParams: pp, Status: ordersListStatus, StoreID: ordersListStoreID,
				CreatedFrom: ordersListCreatedFrom, CreatedTo: ordersListCreatedTo, Q: ordersListSearch}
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
	Long: `Get one order with its customer, destination, payment, lines and money.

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
  destination, payment, lines and money are passed through exactly as the
  API sends them.

      {
        "data": {
          "id": "…", "code": "OR1042", "status": "confirmed",
          "channel": "counter", "goodsFlow": "pass_through", "storeId": "…",
          "currencyCode": "VND", "note": null,
          "createdAt": "…", "updatedAt": "…", "confirmedAt": "…",
          "completedAt": null, "cancelledAt": null, "cancelledReason": null,
          "customer": { "id": "…", "code": "C-77", "name": "…", "phone": null },
          "destination": { "formattedAddress": "…", "pickupAtStore": false,
                           "recipientName": "…", "recipientPhone": "…" },
          "payment": { "status": "part_paid", "paid": "500000", "remaining": "750000.5" },
          "lines": [ { "lineId": "…", "name": "…", "quantity": 2, "unitPrice": "…", … } ],
          "money": { "amount": "…", "lineValue": "…", "manualDiscount": "0",
                     "total": "…", "lines": [ … ] }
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

	ordersCmd.AddCommand(ordersListCmd, ordersGetCmd)
	rootCmd.AddCommand(ordersCmd)
}
