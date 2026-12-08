package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var roleAssignmentsCmd = &cobra.Command{
	Use:   "role-assignments",
	Short: "Grant and revoke roles",
	Long: `Grant a role to a member, tenant-wide or at one store, and revoke a grant.

Writes need a write-enabled key whose owner is the tenant owner or holds
iam:admin; an iam:admin who is not the owner may not change an owner's grants.
To see a member's grants, use seli members permissions.

USAGE
  seli role-assignments <command> [<args>]`,
}

const roleAssignmentExample = `      {
        "data": {
          "id": "e5f6a7b8-c9d0-1234-ef56-789012345678",
          "membershipId": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
          "roleId": "c3d4e5f6-a7b8-9012-cdef-123456789012",
          "storeId": null,
          "createdAt": "2026-12-01T09:30:00.000Z"
        },
        "meta": { "tenant": "acme", "tenant_source": "flag", "action": "%s" }
      }`

var (
	raCreateMembershipID string
	raCreateRoleID       string
	raCreateStoreID      string
)

var roleAssignmentsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Grant a role to a member",
	Long: `Grant one existing role to one membership.

PURPOSE
  Call POST /api/role-assignments. Without --store-id the grant is
  tenant-wide; with it, the grant applies at that store only. Granting the
  same role at the same scope twice is a conflict (exit 8). Audited, with the
  key named in the event.

USAGE
  seli role-assignments create --membership-id <uuid> --role-id <uuid> [--store-id <uuid>] [--tenant <code>]

FLAGS
  --membership-id <uuid>
      The member who will hold the role (an id from members list). Required.

  --role-id <uuid>
      An existing role in the tenant (an id from roles list). Required.

  --store-id <uuid>
      Pin the grant to one store (an id from stores list). Omit for a
      tenant-wide grant.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  A malformed UUID in any of the three id flags exits 5 (INVALID_ID) without
  calling the server.

OUTPUT
  The new grant is at .data; keep its id to revoke it later. storeId is null
  for a tenant-wide grant. meta.action is "created":

` + sprintfExample(roleAssignmentExample, "created") + `

  Exit 3 if the key is read-only or its owner may not grant this role, 4 if
  the membership, role or store is not in the tenant, 8 if the grant exists.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("--membership-id", raCreateMembershipID)
		requireUUID("--role-id", raCreateRoleID)
		req := api.CreateRoleAssignmentRequest{MembershipID: raCreateMembershipID, RoleID: raCreateRoleID}
		if cmd.Flags().Changed("store-id") {
			requireUUID("--store-id", raCreateStoreID)
			req.StoreID = &raCreateStoreID
		}
		client, t, source := tenantClient(api.RoleAssignmentsRequiresTenant)
		ra, err := client.CreateRoleAssignment(cmd.Context(), t, req)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, ra, writeMeta(t, source, actionCreated))
	},
}

var raDeleteYes bool

var roleAssignmentsDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Revoke a role grant",
	Long: `Revoke one role grant.

PURPOSE
  Call DELETE /api/role-assignments/{id}. The member loses that role at that
  scope at once; their store posting, and every other grant, stays. A
  malformed id, an unknown id, an already revoked grant and another tenant's
  grant all return 404, indistinguishable by design.

USAGE
  seli role-assignments delete <id> --yes [--tenant <code>]

FLAGS
  <id>
      Grant UUID (the id role-assignments create returned, or a grant id from
      members permissions). Positional, required. A malformed value exits 5
      (INVALID_ID) without calling the server.

  --yes
      Confirm the revocation. Without it the command exits 5
      (CONFIRMATION_REQUIRED) and sends nothing.

  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

OUTPUT
  The grant that was removed is at .data, and meta.action is "deleted": the
  record no longer exists, whatever .data looks like.

` + sprintfExample(roleAssignmentExample, "deleted") + `

  Exit 3 if the key is read-only or its owner may not revoke this grant, 4 if
  there is no such grant in the tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("role assignment id", args[0])
		requireYes(raDeleteYes, "revoking a role grant")
		client, t, source := tenantClient(api.RoleAssignmentsRequiresTenant)
		ra, err := client.DeleteRoleAssignment(cmd.Context(), t, args[0])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, ra, writeMeta(t, source, actionDeleted))
	},
}

func init() {
	f := roleAssignmentsCreateCmd.Flags()
	f.StringVar(&raCreateMembershipID, "membership-id", "", "membership that will hold the role")
	f.StringVar(&raCreateRoleID, "role-id", "", "role to grant")
	f.StringVar(&raCreateStoreID, "store-id", "", "pin the grant to one store (omit for tenant-wide)")
	_ = roleAssignmentsCreateCmd.MarkFlagRequired("membership-id")
	_ = roleAssignmentsCreateCmd.MarkFlagRequired("role-id")

	roleAssignmentsDeleteCmd.Flags().BoolVar(&raDeleteYes, "yes", false, "confirm the revocation")

	roleAssignmentsCmd.AddCommand(roleAssignmentsCreateCmd, roleAssignmentsDeleteCmd)
	rootCmd.AddCommand(roleAssignmentsCmd)
}
