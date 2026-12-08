package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var capabilitiesCmd = &cobra.Command{
	Use:   "capabilities",
	Short: "Read the capability catalog",
	Long: `Read the capability catalog: every capability key a role can carry.

USAGE
  seli capabilities <command> [<args>]`,
}

var capabilitiesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List declared capabilities",
	Long: `List every capability the platform declares.

PURPOSE
  Call GET /api/capabilities. This is the vocabulary for roles: the keys a
  role's capability set (seli roles set-capabilities) may contain, and whether
  each one takes a recordRange. The list is not paginated.

USAGE
  seli capabilities list [--tenant <code>]

FLAGS
  --tenant <code>
      Tenant code to scope the request to. Required — api/openapi.json
      declares X-Tenant-Code as a required header on this endpoint. Exit 5
      if none resolve (--tenant, SELI_TENANT, config default_tenant).

OUTPUT
  The capabilities are at .data. scopeDimension is tenant or store;
  supportsRecordRange true means a role carrying the key must also name a
  recordRange (all or assigned):

      {
        "data": [
          { "key": "iam:members:view", "cluster": "iam", "isClusterAdmin": false,
            "scopeDimension": "tenant", "supportsRecordRange": true }
        ],
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, t, source := tenantClient(api.CapabilitiesRequiresTenant)
		page, err := client.ListCapabilities(cmd.Context(), t)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, page.Items, listMeta(t, source, page.Meta))
	},
}

func init() {
	capabilitiesCmd.AddCommand(capabilitiesListCmd)
	rootCmd.AddCommand(capabilitiesCmd)
}
