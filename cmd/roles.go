package cmd

import (
	"context"
	"encoding/json"
	"os"

	"github.com/spf13/cobra"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

var rolesCmd = &cobra.Command{
	Use:   "roles",
	Short: "Read and manage tenant roles",
	Long: `Read and manage the tenant's roles and the capabilities each one carries.

Writes need a write-enabled key whose owner is the tenant owner; iam:admin is
not enough to author roles. To give a role to a member, see role-assignments
and stores members.

USAGE
  seli roles <command> [<args>]`,
}

const roleOutputExample = `      {
        "data": {
          "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
          "name": "Store Manager",
          "description": "Runs one store day to day",
          "status": "active",
          "createdAt": "2026-12-01T09:30:00.000Z",
          "capabilities": [
            { "key": "iam:members:view", "recordRange": "all", "scopeDimension": "tenant" }
          ]
        },
        "meta": { "tenant": "acme", "tenant_source": "flag"%s }
      }`

const roleWriteFlagsTenant = `  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.`

const roleWriteExits = `  Exit 2 for a rejected key, 3 if the key is read-only or its owner is not the
  tenant owner, 4 for an unknown role id or one in another tenant, 5 for a body
  the server refuses, 8 for a name already used in the tenant.`

var (
	rolesListFlags  listFlags
	rolesListStatus string
)

var rolesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List roles",
	Long: `List the tenant's roles with their capabilities.

PURPOSE
  Call GET /api/roles. Page-based pagination; optional status filter.

USAGE
  seli roles list [--tenant <code>] [--status active|inactive] [--page N] [--page-size N] [--all]

FLAGS
  --tenant <code>
      Tenant code to scope the request to. Required. Exit 5 if none resolve.

  --status active|inactive
      Filter by role status. Omitted by default (all statuses). Any other
      value is a 400 from the server (exit 5).

` + listFlagsHelp + `

OUTPUT
  The roles are at .data, each shaped as roles get prints it at .data. meta
  names the tenant and carries the API's pagination object as sent:

      {
        "data": [ <role>, ... ],
        "meta": {
          "tenant": "acme", "tenant_source": "flag",
          "pagination": { "page": 1, "pageSize": 20, "total": 7, "totalPages": 1 }
        }
      }

` + listOutputTail,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		params := func(pp api.PageParams) api.ListRolesParams {
			return api.ListRolesParams{PageParams: pp, Status: rolesListStatus}
		}
		return runList(cmd, &rolesListFlags, api.RolesRequiresTenant,
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Role], error) {
				return c.ListRoles(ctx, t, params(pp))
			},
			func(ctx context.Context, c *api.Client, t string, pp api.PageParams) (*api.Page[api.Role], error) {
				return c.ListAllRoles(ctx, t, params(pp))
			})
	},
}

var rolesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a role by ID",
	Long: `Get one role and its capabilities.

PURPOSE
  Call GET /api/roles/{id}. An unknown id and an id in another tenant both
  return 404.

USAGE
  seli roles get <id> [--tenant <code>]

FLAGS
  <id>
      Role UUID. Positional, required. A malformed value exits 5 (INVALID_ID)
      without calling the server.

` + roleWriteFlagsTenant + `

OUTPUT
  The role is at .data. description may be null. status is active or
  inactive. Each capability's recordRange is all or assigned; scopeDimension
  is tenant, store or null:

` + sprintfExample(roleOutputExample, "") + `

  Exit 4 if the id doesn't exist or isn't in the resolved tenant.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("role id", args[0])
		client, t, source := tenantClient(api.RolesRequiresTenant)
		role, err := client.GetRole(cmd.Context(), t, args[0])
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, role, itemMeta(t, source))
	},
}

var (
	rolesCreateName        string
	rolesCreateDescription string
)

var rolesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a role",
	Long: `Create a role with no capabilities.

PURPOSE
  Call POST /api/roles. The new role carries no capabilities; give it some
  with seli roles set-capabilities. Tenant owner only. Audited, with the key
  named in the event.

USAGE
  seli roles create --name <name> [--description <text>] [--tenant <code>]

FLAGS
  --name <name>
      Role name, 1-120 characters, unique within the tenant. Required.

  --description <text>
      What the role is for, up to 2000 characters. Omitted by default; blank
      stores null.

` + roleWriteFlagsTenant + `

OUTPUT
  The created role is at .data, and meta.action is "created":

` + sprintfExample(roleOutputExample, `, "action": "created"`) + `

` + roleWriteExits,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		req := api.CreateRoleRequest{Name: rolesCreateName}
		if cmd.Flags().Changed("description") {
			req.Description = &rolesCreateDescription
		}
		client, t, source := tenantClient(api.RolesRequiresTenant)
		role, err := client.CreateRole(cmd.Context(), t, req)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, role, writeMeta(t, source, actionCreated))
	},
}

var (
	rolesUpdateName        string
	rolesUpdateDescription string
	rolesUpdateStatus      string
)

var rolesUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Rename, re-describe, or turn a role on or off",
	Long: `Change a role's name, description or status.

PURPOSE
  Call PATCH /api/roles/{id}. Only the flags given are sent; anything not
  given is left unchanged. A rename runs first, so a name conflict (exit 8)
  leaves the status unchanged too. Turning a role inactive keeps its grants.
  Tenant owner only. Each change is its own audited event.

USAGE
  seli roles update <id> [--name <name>] [--description <text>] [--status active|inactive] [--tenant <code>]

FLAGS
  <id>
      Role UUID. Positional, required. A malformed value exits 5 (INVALID_ID)
      without calling the server.

  --name <name>
      New name, 1-120 characters, unique within the tenant.

  --description <text>
      New description, up to 2000 characters. --description "" clears it
      (sends null).

  --status active|inactive
      Turn the role on or off.

  At least one of --name, --description, --status is required; with none the
  command exits 5 without calling the server.

` + roleWriteFlagsTenant + `

OUTPUT
  The role as it stands after the change is at .data, and meta.action is
  "updated":

` + sprintfExample(roleOutputExample, `, "action": "updated"`) + `

` + roleWriteExits,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("role id", args[0])
		var req api.UpdateRoleRequest
		f := cmd.Flags()
		if f.Changed("name") {
			req.Name = &rolesUpdateName
		}
		if f.Changed("description") {
			if rolesUpdateDescription == "" {
				req.ClearDescription = true
			} else {
				req.Description = &rolesUpdateDescription
			}
		}
		if f.Changed("status") {
			if rolesUpdateStatus != "active" && rolesUpdateStatus != "inactive" {
				failValidation("--status must be active or inactive, got %q", rolesUpdateStatus)
			}
			req.Status = &rolesUpdateStatus
		}
		if req.Empty() {
			failValidation("nothing to change: pass at least one of --name, --description, --status")
		}
		client, t, source := tenantClient(api.RolesRequiresTenant)
		role, err := client.UpdateRole(cmd.Context(), t, args[0], req)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, role, writeMeta(t, source, actionUpdated))
	},
}

var (
	rolesSetCapsFromJSON string
	rolesSetCapsYes      bool
)

var rolesSetCapabilitiesCmd = &cobra.Command{
	Use:   "set-capabilities <id>",
	Short: "Replace a role's full capability set",
	Long: `Replace the role's capability set with the one given.

PURPOSE
  Call PUT /api/roles/{id}/capabilities. This is a replacement, not an
  addition: every capability not in the document is removed from the role,
  and from every member who holds it. An empty array clears the role. To add
  one capability, read the role first (seli roles get), append to its
  capabilities, and send the whole list back. Tenant owner only.

USAGE
  seli roles set-capabilities <id> --from-json <file|-> --yes [--tenant <code>]

FLAGS
  <id>
      Role UUID. Positional, required. A malformed value exits 5 (INVALID_ID)
      without calling the server.

  --from-json <file|->
      The request body, from a file or from stdin with -. Required. It must
      be one JSON object with a capabilities array of at most 200 entries:

          { "capabilities": [
              { "key": "iam:members:view", "recordRange": "all" },
              { "key": "orders:view" }
          ] }

      key is a key from seli capabilities list. recordRange (all or
      assigned) is required for a capability whose supportsRecordRange is
      true; on one where it is false, all is ignored and assigned is a 400.
      scopeDimension is accepted and ignored, so the capabilities array that
      roles get prints can be sent back as it is. An unknown key, a
      duplicate, assigned on a key without a range, or iam:admin on a role
      held at a store is a 400 (exit 5) and changes nothing.

  --yes
      Confirm the replacement. Without it the command exits 5
      (CONFIRMATION_REQUIRED) and sends nothing.

` + roleWriteFlagsTenant + `

OUTPUT
  The role with its new capability set is at .data, and meta.action is
  "replaced":

` + sprintfExample(roleOutputExample, `, "action": "replaced"`) + `

` + roleWriteExits,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireUUID("role id", args[0])
		if rolesSetCapsFromJSON == "" {
			failValidation("--from-json is required: the capability set to apply")
		}
		requireYes(rolesSetCapsYes, "replacing a role's capability set")
		body := readJSONObject(rolesSetCapsFromJSON)
		var doc struct {
			Capabilities *[]json.RawMessage `json:"capabilities"`
		}
		if err := json.Unmarshal(body, &doc); err != nil || doc.Capabilities == nil {
			failValidation(`--from-json must hold {"capabilities": [...]}; send [] to clear the role`)
		}
		client, t, source := tenantClient(api.RolesRequiresTenant)
		role, err := client.SetRoleCapabilities(cmd.Context(), t, args[0], body)
		if err != nil {
			return handleErr(err)
		}
		return output.Write(os.Stdout, role, writeMeta(t, source, actionReplaced))
	},
}

func init() {
	rolesListFlags.register(rolesListCmd)
	rolesListCmd.Flags().StringVar(&rolesListStatus, "status", "", "filter by role status (active, inactive)")

	rolesCreateCmd.Flags().StringVar(&rolesCreateName, "name", "", "role name, unique within the tenant")
	rolesCreateCmd.Flags().StringVar(&rolesCreateDescription, "description", "", "what the role is for")
	_ = rolesCreateCmd.MarkFlagRequired("name")

	rolesUpdateCmd.Flags().StringVar(&rolesUpdateName, "name", "", "new role name")
	rolesUpdateCmd.Flags().StringVar(&rolesUpdateDescription, "description", "", `new description ("" clears it)`)
	rolesUpdateCmd.Flags().StringVar(&rolesUpdateStatus, "status", "", "active or inactive")

	rolesSetCapabilitiesCmd.Flags().StringVar(&rolesSetCapsFromJSON, "from-json", "", "request body file, or - for stdin")
	rolesSetCapabilitiesCmd.Flags().BoolVar(&rolesSetCapsYes, "yes", false, "confirm replacing the capability set")

	rolesCmd.AddCommand(rolesListCmd, rolesGetCmd, rolesCreateCmd, rolesUpdateCmd, rolesSetCapabilitiesCmd)
	rootCmd.AddCommand(rolesCmd)
}
