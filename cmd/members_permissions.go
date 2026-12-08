package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var membersPermissionsCmd = &cobra.Command{
	Use:   "permissions <id|me>",
	Short: "Get a member's roles and capabilities",
	Long: `Get the roles a member holds, tenant-wide and per store.

PURPOSE
  Call GET /api/members/{id}/permissions. Answers "what can this member do,
  and where": every grant, grouped into tenant-wide grants and grants pinned
  to a store. An unknown id and an id in another tenant both return 404.

USAGE
  seli members permissions <id|me> [--tenant <code>]

FLAGS
  <id|me>
      Membership UUID (the id members list returns), or the literal me for
      the key owner's own membership. Anything else exits 5 (INVALID_ID)
      without calling the server.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  .data.tenantWide holds tenant-wide grants; .data.byStore holds one entry per
  store with that store's grants. A grant whose roleStatus is inactive is
  still listed: read roleStatus before assuming it is in force.
  effectiveCapabilities is passed through as the API sends it, null included:

      {
        "data": {
          "tenantWide": [
            { "id": "…", "roleId": "…", "roleName": "Store Manager",
              "roleDescription": null, "roleStatus": "active", "storeId": null,
              "grantedAt": "2026-12-01T09:30:00.000Z", "unconfinedCapabilities": [ … ] }
          ],
          "byStore": [
            { "storeId": "…", "storeCode": "S01", "storeName": "Main", "grants": [ … ] }
          ],
          "effectiveCapabilities": [ … ]
        },
        "meta": { "tenant": "acme", "tenant_source": "flag" }
      }`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		if id != "me" {
			requireUUID("member id (or me)", id)
		}
		client, t, source := tenantClient(api.MembersRequiresTenant)
		perms, err := client.GetMemberPermissions(cmd.Context(), t, id)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, perms, itemMeta(t, source))
	},
}

func init() {
	membersCmd.AddCommand(membersPermissionsCmd)
}
