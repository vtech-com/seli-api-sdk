package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var deliveryCmd = &cobra.Command{
	Use:   "delivery",
	Short: "Read waybills and issue their documents",
	Long: `Read a waybill, and issue links to its printable documents.

The key's owner needs waybill read access for the waybill's store. A blank
code, an unknown code and another tenant's code all return 404.

USAGE
  seli delivery <command> [<args>]`,
}

var deliveryGetCmd = &cobra.Command{
	Use:   "get <code>",
	Short: "Get a waybill by code",
	Long: `Get one waybill.

PURPOSE
  Call GET /api/delivery/{code}.

USAGE
  seli delivery get <code> [--tenant <code>]

FLAGS
  <code>
      The waybill code, WB-{N} (e.g. WB-1024), as the shipment's tracking
      number holds it. Positional, required.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The waybill is at .data. Money figures (codAmount, declaredValue,
  estimatedFee) are decimal strings or null; null means not set, not zero.
  direction is outbound or return; type is delivery or pickup.
  For a pickup, only status awaiting_pickup means the goods are at the
  pickup store and ready to collect: awaiting_dispatch or in_delivery on a
  pickup means they are still waiting for, or on the way to, that store.

      {
        "data": {
          "id": "…", "code": "WB-1024", "orderCode": "OR1042", "outboundId": null,
          "direction": "outbound", "type": "delivery", "status": "…",
          "feePayer": "recipient", "codAmount": "250000", "declaredValue": null,
          "estimatedFee": "30000", "currencyCode": "VND", "note": null,
          "sender": { "name": "…", "phone": "…", "address": "…" },
          "recipient": { "name": "…", "phone": "…", "address": "…" },
          "createdAt": "…", "updatedAt": "…"
        },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }

  Exit 4 if no such waybill is readable in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireNonEmpty("waybill code", args[0])
		client, t, source := tenantClient(api.DeliveryRequiresTenant)
		wb, err := client.GetWaybill(cmd.Context(), t, args[0])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, wb, itemMeta(t, source))
	},
}

const extraFieldHelp = `  --extra-field "<label>=<value>"
      A label and value pair to print on the document, split at the first =.
      Repeat for up to four pairs, printed in order. Label 1-20 characters,
      value 1-60, both trimmed by the server. Seli stores none of them.`

const documentLinkOutput = `  The link is at .data.url. It opens without a key and stops working at
  .data.expiresAt, five minutes after issue; run the command again for a fresh
  one rather than storing it. The CLI does not download the PDF.

      {
        "data": { "url": "https://…", "expiresAt": "2026-12-01T09:35:00.000Z" },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }

  Exit 4 if no such waybill is readable in the resolved tenant, 5 if the
  server refuses an extra field.`

var (
	deliveryLabelExtra []string
	deliveryLabelQR    string
)

var deliveryLabelCmd = &cobra.Command{
	Use:   "label <code>",
	Short: "Issue a 100 x 150 mm shipping label link",
	Long: `Issue a link to the waybill's 100 x 150 mm shipping label PDF.

PURPOSE
  Call POST /api/delivery/{code}/label/100x150. Nothing is created or stored:
  the call only signs a short-lived link. Extra fields print under the QR
  code and the order date.

USAGE
  seli delivery label <code> [--extra-field "<label>=<value>" ...] [--qr-value <text>] [--tenant <code>]

FLAGS
  <code>
      The waybill code, WB-{N}. Positional, required.

` + extraFieldHelp + `

  --qr-value <text>
      Text, 1-255 characters, for the label's QR code to encode exactly,
      e.g. a warehouse's own tracking page. Signed into the link, never
      stored. Omitted, the QR encodes "{waybill code}|{order code}".

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
` + documentLinkOutput,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireNonEmpty("waybill code", args[0])
		var req *api.DeliveryDocumentRequest
		if len(deliveryLabelExtra) > 0 || cmd.Flags().Changed("qr-value") {
			req = &api.DeliveryDocumentRequest{ExtraFields: parseExtraFields(deliveryLabelExtra)}
			if cmd.Flags().Changed("qr-value") {
				req.QRValue = &deliveryLabelQR
			}
		}
		client, t, source := tenantClient(api.DeliveryRequiresTenant)
		link, err := client.IssueLabel(cmd.Context(), t, args[0], req)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, link, itemMeta(t, source))
	},
}

var deliverySlipExtra []string

var deliverySlipCmd = &cobra.Command{
	Use:   "slip <code>",
	Short: "Issue an A4 delivery slip link",
	Long: `Issue a link to the waybill's A4 delivery slip PDF.

PURPOSE
  Call POST /api/delivery/{code}/slip/a4. Nothing is created or stored: the
  call only signs a short-lived link. Extra fields print under "Thông tin
  thêm", after the goods table.

USAGE
  seli delivery slip <code> [--extra-field "<label>=<value>" ...] [--tenant <code>]

FLAGS
  <code>
      The waybill code, WB-{N}. Positional, required.

` + extraFieldHelp + `

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
` + documentLinkOutput,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireNonEmpty("waybill code", args[0])
		var req *api.DeliveryDocumentRequest
		if len(deliverySlipExtra) > 0 {
			req = &api.DeliveryDocumentRequest{ExtraFields: parseExtraFields(deliverySlipExtra)}
		}
		client, t, source := tenantClient(api.DeliveryRequiresTenant)
		link, err := client.IssueSlip(cmd.Context(), t, args[0], req)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, link, itemMeta(t, source))
	},
}

func init() {
	deliveryLabelCmd.Flags().StringArrayVar(&deliveryLabelExtra, "extra-field", nil, `"<label>=<value>" to print (repeatable, up to 4)`)
	deliveryLabelCmd.Flags().StringVar(&deliveryLabelQR, "qr-value", "", "text for the QR code to encode")
	deliverySlipCmd.Flags().StringArrayVar(&deliverySlipExtra, "extra-field", nil, `"<label>=<value>" to print (repeatable, up to 4)`)

	deliveryCmd.AddCommand(deliveryGetCmd, deliveryLabelCmd, deliverySlipCmd)
	rootCmd.AddCommand(deliveryCmd)
}
