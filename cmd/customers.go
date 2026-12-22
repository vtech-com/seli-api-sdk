package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var customersCmd = &cobra.Command{
	Use:   "customers",
	Short: "Read customers and their notes",
	Long: `Read the tenant's customers and the notes kept on them. Read-only. Every
call sees only the customers the key's owner may read; responses are never
cached.

USAGE
  seli customers <command> [<args>]`,
}

// customerFieldsHelp explains the fields list and get share.
const customerFieldsHelp = `  id is the key customers get takes; code can be edited, so do not store it as
  an identifier. phone fields are digits with the country code (84…).
  isProspect is true until an order of the customer is first confirmed.
  firstOrderAt counts drafts; firstConfirmedOrderAt does not. address is the
  primary address, null when there is none. funnelStage null means not
  placed. invoiceInfo null means no invoice details are held. createdBy and
  updatedBy are null for a system or agent write.

  priceGroup null is ambiguous: the customer has none, or the key's owner
  lacks the price-group view right. Do not report "no price group" from it.`

const customerSampleFields = `"id": "…", "tenantCode": "acme", "code": "C-ACME-75",
            "name": "…", "phone": "84901234567", "status": "active",
            "isProspect": false,
            "tags": [ { "key": "…", "name": "VIP", "color": "sky" } ],
            "contacts": [ { "id": "…", "name": "…", "phone": "…",
                            "email": null, "role": null, "isPrimary": true } ],
            "carers": [ { "membershipId": "…", "name": "…" } ],
            "priceGroup": { "id": "…", "code": "…", "name": "…" },
            "funnelStage": { "id": "…", "name": "…" },
            "invoiceInfo": { "buyerName": "…", "legalName": "…", "taxCode": "…",
                             "address": "…", "email": null },
            "address": { "formatted": "…", "countryCode": "VN",
                         "administrativeArea": "…", "locality": "…",
                         "dependentLocality": null, "addressLine1": "…",
                         "addressLine2": null, "postalCode": null },
            "firstOrderAt": "…", "firstConfirmedOrderAt": "…", "lastOrderAt": "…",
            "createdAt": "…", "createdBy": { "membershipId": "…", "name": "…" },
            "updatedAt": "…", "updatedBy": null`

const customerNoteExample = `{ "id": "…", "type": "call", "body": "…",
            "createdAt": "…", "createdBy": { "membershipId": "…", "name": "…" },
            "updatedAt": "…", "updatedBy": { "membershipId": "…", "name": "…" },
            "viaAgent": null }`

const customerNoteFieldsHelp = `  A note's type is call, visit, complaint, preference, payment_promise or
  other. viaAgent is the key of the agent that wrote the current text; null
  when a person wrote it. createdBy null means the author holds no membership
  in the tenant.`

var (
	customersListFlags          listFlags
	customersListParams         api.ListCustomersParams
	customersListHasInvoiceInfo bool
)

var customersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List customers",
	Long: `List customers, newest first.

PURPOSE
  Call GET /api/customers. Every filter narrows the set the key's owner can
  read; none widens it, and different filters combine with AND. This is also
  how to turn a customer's code, phone or name into the id customers get
  takes.

USAGE
  seli customers list [--tenant <code>] [--search <text>] [--code <code>]
                      [--phone <phone>] [--status <status> ...] [--tag <name> ...]
                      [--stage-id <uuid> ...] [--not-placed]
                      [--buyer-state prospect|buyer]
                      [--carer-membership-id <uuid> ... | --no-carer]
                      [--contact-name <text>] [--contact-phone <phone>]
                      [--contact-email <email>]
                      [--price-group-id <uuid>] [--price-group-code <code>]
                      [--no-price-group] [--has-invoice-info[=false]]
                      [--province-code <code>]
                      [--created-from D] [--created-to D]
                      [--updated-from D] [--updated-to D]
                      [--last-order-from D] [--last-order-to D]
                      [--page N] [--page-size N] [--all]
  (D is a day, YYYY-MM-DD)

FLAGS
  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  --search <text>
      Match the customer name, code or phone, or a contact's name or phone,
      ignoring accents and case. Digits match a phone from 4 digits on. An
      exact code match is listed first. At most 256 characters. Sent as the
      API's q parameter.

  --code <code>
      The exact customer code, in any case.

  --phone <phone>
      The customer's own phone, matched exactly on its digits; a leading 0
      also reads as 84. It does not look at contacts: see --contact-phone.

  --status <status>
      active, inactive or suspended. Repeat it to match any of several.

  --tag <name>
      A tag name. Repeated, the customer must carry EVERY tag, unlike the
      other repeatable flags, which match any. An unknown name matches
      nothing.

  --stage-id <uuid>
      A funnel stage. Repeat it to match any of several.

  --not-placed
      Customers in no funnel stage. With --stage-id: in a chosen stage or in
      none.

  --buyer-state prospect|buyer
      prospect: no order confirmed yet. buyer: has one.

  --carer-membership-id <uuid>
      A member who cares for the customer (an id from members list). Repeat
      it to match any of several.

  --no-carer
      Customers nobody cares for. Cannot be combined with
      --carer-membership-id.

  --contact-name <text>
  --contact-phone <phone>
  --contact-email <email>
      Part of a contact's name; a contact's exact phone; a contact's exact
      email. One and the same contact must satisfy all that are given.

  --price-group-id <uuid>
  --price-group-code <code>
  --no-price-group
      Customers in that price group, or in none. --no-price-group cannot be
      combined with the other two. All three need the price-group view right:
      without it the server answers 403 (exit 3).

  --has-invoice-info
      Customers holding invoice details. Append =false to the flag (with the
      equals sign, not a space) to keep those without.

  --province-code <code>
      Province of the primary address, by its current administrative code. A
      code with no customers gives an empty list, not an error.

  --created-from YYYY-MM-DD
  --created-to YYYY-MM-DD
  --updated-from YYYY-MM-DD
  --updated-to YYYY-MM-DD
  --last-order-from YYYY-MM-DD
  --last-order-to YYYY-MM-DD
      Inclusive bounds on the day the customer was created, last changed, or
      last ordered, in the tenant's timezone. A customer with no orders never
      matches a last-order bound, so --last-order-to does not find customers
      who never ordered.

  A malformed UUID exits 5 (INVALID_ID), and a filter flag given an empty
  value or a refused combination exits 5 (VALIDATION_ERROR), all without
  calling the server.

` + listFlagsHelp + `

OUTPUT
  The customers are at .data.

` + customerFieldsHelp + `

      {
        "data": [
          { ` + customerSampleFields + ` }
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 42, "totalPages": 3 }
        }
      }

  Notes, delivery addresses and custom fields are on customers get only.

` + listOutputTail,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		requireFilterValues(cmd)
		p := customersListParams
		requireOptionalUUIDs("--stage-id", p.StageID...)
		requireOptionalUUIDs("--carer-membership-id", p.CarerMembershipID...)
		requireOptionalUUIDs("--price-group-id", p.PriceGroupID)
		if p.NoCarer && len(p.CarerMembershipID) > 0 {
			failValidation("--no-carer cannot be combined with --carer-membership-id")
		}
		if p.NoPriceGroup && (p.PriceGroupID != "" || p.PriceGroupCode != "") {
			failValidation("--no-price-group cannot be combined with --price-group-id or --price-group-code")
		}
		if cmd.Flags().Changed("has-invoice-info") {
			p.HasInvoiceInfo = &customersListHasInvoiceInfo
		}
		params := func(pp api.PageParams) api.ListCustomersParams {
			q := p
			q.PageParams = pp
			return q
		}
		return runList(cmd, &customersListFlags, api.CustomersRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Customer], error) {
				return c.ListCustomers(ctx, t, params(pp))
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Customer], error) {
				return c.ListAllCustomers(ctx, t, params(pp))
			})
	},
}

var customersGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a customer by id",
	Long: `Get one customer with its delivery addresses, custom fields and newest
notes.

PURPOSE
  Call GET /api/customers/{id}. An unknown id, another tenant's id and a
  customer the key's owner may not read all return the same 404. To start
  from a customer code, phone or name, find the id with seli customers list
  --code, --phone or --search.

USAGE
  seli customers get <id> [--tenant <code>]

FLAGS
  <id>
      The customer's id (UUID). Positional, required. Not the customer code.
      Anything but a UUID exits 5 (INVALID_ID) without calling the server.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The customer is at .data: every field customers list has, plus
  customFields (the tenant's own object, as stored), deliveryAddresses,
  notes and notesTotal. notes holds only the 20 newest: when notesTotal is
  larger, read the rest with seli customers notes list <id>.

` + customerFieldsHelp + `

` + customerNoteFieldsHelp + `

      {
        "data": { ` + customerSampleFields + `,
            "customFields": { },
            "deliveryAddresses": [ { "id": "…", "recipientName": "…",
                "recipientPhone": "…", "note": null,
                "address": { "formatted": "…", … } } ],
            "notesTotal": 34,
            "notes": [ ` + customerNoteExample + ` ] },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }

  Exit 4 if no readable customer has that id in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("customer id", args[0])
		client, t, source := tenantClient(api.CustomersRequiresTenant)
		customer, err := client.GetCustomer(cmd.Context(), t, args[0])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, customer, itemMeta(t, source))
	},
}

var customersNotesCmd = &cobra.Command{
	Use:   "notes",
	Short: "Read a customer's notes",
	Long: `Read the notes kept on one customer. Deleted notes are never listed.

USAGE
  seli customers notes <command> <id> [<args>]`,
}

var customersNotesListFlags listFlags

var customersNotesListCmd = &cobra.Command{
	Use:   "list <id>",
	Short: "List a customer's notes",
	Long: `List the notes on one customer, newest first by creation time.

PURPOSE
  Call GET /api/customers/{id}/notes. customers get already carries the 20
  newest; use this for the rest. To start from a customer code, find the id
  with seli customers list --code.

USAGE
  seli customers notes list <id> [--tenant <code>] [--page N] [--page-size N] [--all]

FLAGS
  <id>
      The customer's id (UUID). Positional, required. Not the customer code.
      Anything but a UUID exits 5 (INVALID_ID) without calling the server.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

` + listFlagsHelp + `

OUTPUT
  The notes are at .data. [] means the customer has no notes, not that it is
  unreadable (that is exit 4).

` + customerNoteFieldsHelp + `

      {
        "data": [
          ` + customerNoteExample + `
        ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 34, "totalPages": 2 }
        }
      }

` + listOutputTail + `

  Exit 4 if no readable customer has that id in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		requireUUID("customer id", id)
		return runList(cmd, &customersNotesListFlags, api.CustomersRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.CustomerNote], error) {
				return c.ListCustomerNotes(ctx, t, id, pp)
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.CustomerNote], error) {
				return c.ListAllCustomerNotes(ctx, t, id, pp)
			})
	},
}

func init() {
	customersListFlags.register(customersListCmd)
	f, p := customersListCmd.Flags(), &customersListParams
	f.StringVar(&p.Q, "search", "", "match name, code, phone, contact name or contact phone")
	f.StringVar(&p.Code, "code", "", "exact customer code, any case")
	f.StringVar(&p.Phone, "phone", "", "the customer's own phone, exact")
	f.StringArrayVar(&p.Status, "status", nil, "active, inactive or suspended (repeatable, matches any)")
	f.StringArrayVar(&p.Tag, "tag", nil, "tag name (repeatable, requires every one)")
	f.StringArrayVar(&p.StageID, "stage-id", nil, "funnel stage id (repeatable, matches any)")
	f.BoolVar(&p.NotPlaced, "not-placed", false, "customers in no funnel stage")
	f.StringVar(&p.BuyerState, "buyer-state", "", "prospect or buyer")
	f.StringArrayVar(&p.CarerMembershipID, "carer-membership-id", nil, "carer's membership id (repeatable, matches any)")
	f.BoolVar(&p.NoCarer, "no-carer", false, "customers nobody cares for")
	f.StringVar(&p.ContactName, "contact-name", "", "part of a contact's name")
	f.StringVar(&p.ContactPhone, "contact-phone", "", "a contact's phone, exact")
	f.StringVar(&p.ContactEmail, "contact-email", "", "a contact's email, exact")
	f.StringVar(&p.PriceGroupID, "price-group-id", "", "price group id")
	f.StringVar(&p.PriceGroupCode, "price-group-code", "", "price group code")
	f.BoolVar(&p.NoPriceGroup, "no-price-group", false, "customers in no price group")
	f.BoolVar(&customersListHasInvoiceInfo, "has-invoice-info", false, "customers holding invoice details (=false for those without)")
	f.StringVar(&p.ProvinceCode, "province-code", "", "province of the primary address")
	f.StringVar(&p.CreatedFrom, "created-from", "", "inclusive lower bound on creation day (YYYY-MM-DD)")
	f.StringVar(&p.CreatedTo, "created-to", "", "inclusive upper bound on creation day (YYYY-MM-DD)")
	f.StringVar(&p.UpdatedFrom, "updated-from", "", "inclusive lower bound on last-change day (YYYY-MM-DD)")
	f.StringVar(&p.UpdatedTo, "updated-to", "", "inclusive upper bound on last-change day (YYYY-MM-DD)")
	f.StringVar(&p.LastOrderFrom, "last-order-from", "", "inclusive lower bound on latest-order day (YYYY-MM-DD)")
	f.StringVar(&p.LastOrderTo, "last-order-to", "", "inclusive upper bound on latest-order day (YYYY-MM-DD)")

	customersNotesListFlags.register(customersNotesListCmd)
	customersNotesCmd.AddCommand(customersNotesListCmd)
	customersCmd.AddCommand(customersListCmd, customersGetCmd, customersNotesCmd)
	rootCmd.AddCommand(customersCmd)
}
