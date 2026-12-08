---
name: full-api-surface-2026-12
status: done
goal: Every operation in the 2026-12-07 spec has a `seli` command — capabilities, member permissions, roles (read and write), role assignments, stores and store members, orders, and delivery documents.
description: Builds on plan 001 (health, members list/get) and the spec refresh to 2026-12-07 (21 operations, 3 wrapped). Adds 18 operations across seven command groups, the CLI's first write commands with a `--yes` brake on destructive ones, a generic page loop, and the guard updates that put every new flag and body field under coverage.
---

# Seli CLI SDK — Implementation Plan 003 (Full API surface, 2026-12 spec)

> **Milestone:** 003
> **Mapping:** `project-context.md` roadmap — read commands for the remaining resources, then the first writes
> **Base:** v0.1.3 on `chore/spec-refresh-2026-12` (spec refresh commit `0d30911`); plan 001 code present and passing CI
> **Execution status:** see §8 (Execution tracking) at the bottom of this file.

---

## 1. Context

Plan 001 shipped `health`, `members list` and `members get`. The spec at that time (2026-10-21)
already listed seven more read/document operations (capabilities, member permissions, roles,
delivery) recorded in `docs/api-coverage-gaps.md` as "plan 003", but no plan was written.

The API host moved (v0.1.3) and the live spec is now `info.version: 2026-12-07` with 21
operations. The refresh added orders, stores, and the IAM write surface: role authoring, role
grants, and store postings. The owner decided (2026-12-08) to wrap every unwrapped operation in
this round, writes included.

Authoritative source: `api/openapi.json` (`info.version` `2026-12-07`), fetched with
`make update-spec` and committed alone in `0d30911`. Everything in §4 is transcribed from it.

---

## 2. Counter-review findings (pre-implementation audit)

### 2.1 Spec defects (2) — report upstream, do not edit the spec

| # | Defect | Fix |
|---|--------|-----|
| 1 | **`requestBody.required` absent** on six writes whose schema has `required` fields: `POST /api/roles`, `PATCH /api/roles/{id}`, `PUT /api/roles/{id}/capabilities`, `POST /api/role-assignments`, `POST /api/stores/{storeId}/members`, `PATCH /api/stores/{storeId}/members/{membershipId}`. OpenAPI defaults it to `false`, so the document says the body may be omitted. | CLI always sends a body for these. Add to `docs/api-coverage-gaps.md` § API-level issues. |
| 2 | **`page` / `pageSize` typed `string`** on every list (members, roles, orders, stores) while described as integers. | CLI keeps integer flags (as plan 001). Record upstream. |

`servers[0].url` now names the live host, but the rule stands: the CLI never takes a default from it.

### 2.2 Client gap — one page loop per resource

`ListAllMembers` is the only page loop, written against `MembersPage`. Four lists now paginate
(members, roles, orders, stores). Copying the loop four times copies its two correctness rules
(no `meta.pagination` is an error; the 1000-page cap is an error) four times.

Fix: a generic `Page[T]` and `listAll[T]` in `internal/api/pagination.go`. `MembersPage` becomes
`Page[Member]` (field `Members` → `Items`); `members_test.go` updated accordingly. Behaviour,
messages and exit codes unchanged.

### 2.3 Output — write results must say what happened

The API returns the affected record for every write, including the two DELETEs. A deleted
assignment printed as `{"data": {...}}` is indistinguishable from a live one (CLAUDE.md: deleted
state must be salient on stdout).

Fix: `output.Meta` gains a CLI-owned key `action` (`created`, `updated`, `replaced`, `deleted`),
printed after `tenant_source`. Reads leave it empty and omitted. Delivery label/slip print the
link and `expiresAt` as the API sends them (the five-minute lifetime is stated in help).

### 2.4 Flag design for write commands

- Flat bodies get one flag per field: `roles create`, `roles update`, `role-assignments create`,
  `stores members add`, `stores members update`.
- `roleIds` (array of UUIDs) → repeatable `--role-id` (alias in `bodyFieldAliasMap`).
- `extraFields` (≤4 `{label, value}`) → repeatable `--extra-field "<label>=<value>"`, split on the
  first `=` (alias in `bodyFieldAliasMap`, as the guard file already anticipated).
- `PUT /api/roles/{id}/capabilities` takes an array of objects → `--from-json <file|->` only, the
  whole body `{"capabilities": [...]}`.
- `roles update --description ""` sends `null` (the spec: blank clears it); omitting the flag
  omits the key. At least one of `--name`, `--description`, `--status` is required locally.

**`--yes` brake.** Three operations remove access and cannot be undone by the CLI:
`roles set-capabilities` (replaces the full set; `[]` clears it), `role-assignments delete`,
`stores members remove`. Each refuses to run without `--yes` (exit 5, `CONFIRMATION_REQUIRED`,
nothing sent). Agents are non-interactive, so there is no prompt; the flag forces the caller to
state intent. Additive or reversible writes (`create`, `update`, `add`) need no `--yes`.

### 2.5 CLI tenant enforcement

Every new operation declares `X-Tenant-Code` `required: true`. One constant per group in
`internal/api/errors.go` (`CapabilitiesRequiresTenant`, `RolesRequiresTenant`,
`RoleAssignmentsRequiresTenant`, `StoresRequiresTenant`, `OrdersRequiresTenant`,
`DeliveryRequiresTenant`); member permissions reuse `MembersRequiresTenant`. Each command calls
`requireTenant` before the request, as `members` does.

### 2.6 Local id validation

`format: uuid` path/body ids (role, assignment, store, membership, `--store-id`, `--role-id`,
`--membership-id`) are checked locally; a malformed one exits 5 (`INVALID_ID`) with nothing sent.
`members permissions` accepts a UUID or the literal `me`. Order and waybill codes are free text
(`OR{N}`, `WB-{N}` are documented, not enforced): only non-empty is checked.

---

## 3. Deliverable scope

### Files modified
- `internal/api/models.go` — move members paging to `Page[Member]`
- `internal/api/errors.go` — tenant constants, `ErrInvalidID`, `ErrConfirmationRequired`
- `internal/api/members_test.go` — `Members` → `Items`
- `internal/output/json.go` — `Meta.Action`
- `cmd/members.go` — `members permissions`, list via shared helper
- `cmd/help_topics.go` — tenancy table, exit-code list (new local codes), write commands
- `cmd/openapi_path_coverage_test.go` — move all 18 ops to `implementedOps`; `intentionallyUnwrapped` empty
- `cmd/openapi_coverage_test.go` — `queryParamAliases`: `q` → `search`
- `cmd/openapi_body_coverage_test.go` — aliases `extraFields` → `extra-field`, `roleIds` → `role-id`; self-test fixture moved to the slip op (label gained `qrValue`) and made to save/restore the real alias map instead of deleting from it
- `cmd/cli_test.go` — command-level tests for the new groups
- `README.md` — command overview
- `docs/api-coverage-gaps.md` — everything wrapped; §2.1 defects added
- `CHANGELOG.md` — `[Unreleased]`

### Files created
- `internal/api/pagination.go` — `Page[T]`, `listPage[T]`, `listAll[T]`
- `internal/api/capabilities.go`, `roles.go`, `role_assignments.go`, `stores.go`, `orders.go`, `delivery.go`, `permissions.go` — types and client methods
- `internal/api/*_test.go` for each of the above (httptest)
- `cmd/list.go` — shared page/page-size/all flags and run loop
- `cmd/write.go` — `--yes` check, `--from-json` reader, `--extra-field` parser, UUID helpers
- `cmd/capabilities.go`, `cmd/roles.go`, `cmd/role_assignments.go`, `cmd/stores.go`, `cmd/orders.go`, `cmd/delivery.go`

`skills/seli-api/` is updated afterwards through `seli-api-skill-maintainer`, in the same PR.

---

## 4. API contract (authoritative — `api/openapi.json` 2026-12-07)

### Auth
- `Authorization: Bearer {api_key}` — every operation.
- `X-Tenant-Code` — `required: true` on every operation below.
- Writes: the key must be write-enabled; owner or `iam:admin` rules per operation (403 otherwise).

Lists return `{ data: [...], meta?: { pagination: { page, pageSize, total, totalPages } } }`.
Query `page` (default 1), `pageSize` (default 20, max 100). Single records return `{ data: {...} }`.

### GET /api/capabilities
No params. 200 `data: [{ key, cluster, isClusterAdmin, scopeDimension: tenant|store, supportsRecordRange }]`, no meta.

### GET /api/members/{id}/permissions
Path `id`: membership UUID or literal `me`.
200 `data: { tenantWide: [grant], byStore: [{ storeId, storeCode|null, storeName|null, grants: [grant] }], effectiveCapabilities: [...] | null }`;
grant = `{ id, roleId, roleName, roleDescription|null, roleStatus: active|inactive, storeId|null, grantedAt, unconfinedCapabilities: [...] }`.

### GET /api/roles
Query `page`, `pageSize`, `status` (`active`|`inactive`; other → 400). 200 list of role.
role = `{ id, name, description|null, status: active|inactive, createdAt, capabilities: [{ key, recordRange: all|assigned, scopeDimension: tenant|store|null }] }`.

### GET /api/roles/{id}
Path `id` (uuid). 200 role.

### POST /api/roles
Body `name` (required, 1–120, unique in tenant), `description` (string|null, ≤2000; blank stores null). Creates with no capabilities. Tenant owner only (`iam:admin` is not enough). 409 duplicate name. 201 role.

### PATCH /api/roles/{id}
Path `id` (uuid). Body, at least one of: `name` (1–120), `description` (string|null; null/blank clears, omission keeps), `status` (`active`|`inactive`). Rename runs first; a name conflict (409) leaves status unchanged. Owner only. 200 role.

### PUT /api/roles/{id}/capabilities
Path `id` (uuid). Body `capabilities` (required, ≤200 items, `[]` clears): item `key` (required, 1–100), `recordRange` (`all`|`assigned`; required iff the capability supports a range, refused otherwise), `scopeDimension` (read-only, ignored). Unknown key, duplicate, or bad `recordRange` → 400. Owner only. 200 role.

### POST /api/role-assignments
Body `membershipId` (uuid, required), `roleId` (uuid, required), `storeId` (uuid, optional; omitted = tenant-wide). Owner or `iam:admin`; a non-owner `iam:admin` may not target an owner membership. Duplicate grant → 409.
201 assignment = `{ id, membershipId, roleId, storeId|null, createdAt }`.

### DELETE /api/role-assignments/{id}
Path `id` (uuid). Removes one grant; the store posting stays. Malformed, unknown and foreign ids are all 404. 200 assignment (the removed one).

### GET /api/stores
Query `page`, `pageSize`, `status` (`active`|`inactive`; other → 400). Live stores ordered by code, inactive included and marked.
200 list of `{ id, code, name, status: active|inactive }`.

### POST /api/stores/{storeId}/members
Path `storeId` (uuid). Body `membershipId` (uuid, required), `roleIds` (1–50 unique uuids, required). One transaction. 409 per spec.
201 `{ id, storeId, membershipId, status: active|suspended, createdAt, roleAssignments: [assignment] }`.

### PATCH /api/stores/{storeId}/members/{membershipId}
Path `storeId`, `membershipId` (uuid). Body `status` (`active`|`suspended`, required). Same status again still 200 (audited). Grants untouched.
200 posting = `{ id, storeId, membershipId, status, createdAt }`.

### DELETE /api/stores/{storeId}/members/{membershipId}
Removes the posting and every store-pinned grant there; tenant-wide grants and other stores stay. Malformed, never-posted, repeat and foreign ids are all 404. 200 posting (the removed one).

### GET /api/orders
Query `page`, `pageSize`, `status` (array, repeatable; `draft|in_review|confirmed|processing|on_hold|completed|cancelled`), `storeId` (uuid), `createdFrom`, `createdTo` (YYYY-MM-DD, inclusive, tenant timezone), `q` (code or customer name, ≤256). Newest first. Never cached.
200 list of `{ id, code, status, channel: counter|chat_agent|online, goodsFlow: via_warehouse|pass_through, storeId, storeCode|null, customerId|null, customerCode|null, customerName|null, customerPhone|null, lineCount, total (exact decimal string), createdAt }`.

### GET /api/orders/{code}
Path `code` (`OR{N}`). Unknown, foreign and unreadable all 404.
200 order detail: `customer`, `destination`, `payment { status, paid, remaining }`, `lines[]`, `money { amount, lineValue, lines, manualDiscount, total }`, timestamps, `note`. Money figures are decimal strings; a missing price is null, never zero.

### GET /api/delivery/{code}
Path `code` (`WB-{N}`). 200 waybill `{ id, code, orderCode, outboundId|null, direction: outbound|return, type: delivery|pickup, status, feePayer, codAmount|null, declaredValue|null, estimatedFee|null, currencyCode, note|null, sender {name,phone,address}, recipient {…}, createdAt, updatedAt }`.

### POST /api/delivery/{code}/label/100x150
Path `code`. Body optional: `extraFields` (≤4 × `{ label 1–20, value 1–60 }`), `qrValue` (1–255; default QR is `{waybill code}|{order code}`). 200 `{ url, expiresAt }`: the link needs no key and expires after five minutes; asking again returns a fresh one.

### POST /api/delivery/{code}/slip/a4
Path `code`. Body optional: `extraFields` (as above). 200 `{ url, expiresAt }`.

---

## 5. New error codes (`internal/api/errors.go`)

```go
const (
    ErrInvalidID            = "INVALID_ID"            // a uuid path/body id is malformed; exit 5, nothing sent
    ErrConfirmationRequired = "CONFIRMATION_REQUIRED" // a destructive write was called without --yes; exit 5, nothing sent
)
```

Both are local and map to exit 5 through `HTTPStatus: 400`. `ExitCodeFor` unchanged.
`ErrInvalidMemberID` stays for `members get` (existing contract). No catalog entries: the
backend's error code list is not in hand, so `error_catalog.go` stays empty.

---

## 6. Implementation details

### 6.1 `internal/api/pagination.go`

```go
type Page[T any] struct {
    Items      []T
    Pagination Pagination
    Meta       json.RawMessage
    hasPagination bool
    resp          *Response
}
func listPage[T any](ctx context.Context, c *Client, path string, q url.Values, tenant string) (*Page[T], error)
func listAll[T any](ctx context.Context, fetch func(page int) (*Page[T], error)) (*Page[T], error)
```

Each resource keeps a typed façade: `ListRoles` / `ListAllRoles`, `ListOrders` / `ListAllOrders`, …

### 6.2 Types (one file per resource)

JSON tags exactly as the spec spells them. Nullable required fields are pointers without
`omitempty`. Nested objects whose shape the CLI does not act on (order `lines`, `money`,
permission grants' `unconfinedCapabilities`, `effectiveCapabilities`) are kept as
`json.RawMessage` so no key is dropped on the way to stdout.

Request bodies:

```go
type CreateRoleRequest struct { Name string `json:"name"`; Description *string `json:"description,omitempty"` }
type UpdateRoleRequest map[string]any            // only the keys the caller set; description may be nil → null
type SetRoleCapabilitiesRequest json.RawMessage  // passed through from --from-json after a shape check
type CreateRoleAssignmentRequest struct { MembershipID string `json:"membershipId"`; RoleID string `json:"roleId"`; StoreID *string `json:"storeId,omitempty"` }
type AddStoreMemberRequest struct { MembershipID string `json:"membershipId"`; RoleIDs []string `json:"roleIds"` }
type UpdateStoreMemberRequest struct { Status string `json:"status"` }
type DeliveryDocumentRequest struct { ExtraFields []ExtraField `json:"extraFields,omitempty"`; QRValue *string `json:"qrValue,omitempty"` }
```

Label/slip send no body when no flag is set (the spec allows it).

### 6.3 `output.Meta`

```go
Action string `json:"action,omitempty"` // created | updated | replaced | deleted — set by write commands only
```

### 6.4 Command surface

```
seli capabilities list
seli members permissions <id|me>
seli roles list               [--status active|inactive] [--page N] [--page-size N] [--all]
seli roles get <id>
seli roles create             --name <str> [--description <str>]
seli roles update <id>        [--name <str>] [--description <str>] [--status active|inactive]   (≥1 required; --description "" clears)
seli roles set-capabilities <id> --from-json <file|-> --yes
seli role-assignments create  --membership-id <uuid> --role-id <uuid> [--store-id <uuid>]
seli role-assignments delete <id> --yes
seli stores list              [--status active|inactive] [--page N] [--page-size N] [--all]
seli stores members add <storeId>                  --membership-id <uuid> --role-id <uuid> [--role-id …]
seli stores members update <storeId> <membershipId> --status active|suspended
seli stores members remove <storeId> <membershipId> --yes
seli orders list              [--status <s> …] [--store-id <uuid>] [--created-from YYYY-MM-DD] [--created-to YYYY-MM-DD]
                              [--search <text>] [--page N] [--page-size N] [--all]
seli orders get <code>
seli delivery get <code>
seli delivery label <code>    [--extra-field "<label>=<value>" …] [--qr-value <text>]
seli delivery slip <code>     [--extra-field "<label>=<value>" …]
```

All commands resolve and require a tenant before sending, and print the standard envelope.
Write commands add `meta.action`. `--from-json -` reads stdin; the document must be an object
with a `capabilities` array, checked locally (exit 5) before sending.

Every page has PURPOSE / USAGE / FLAGS / OUTPUT (enforced by `help_skeleton_test.go`), naming
the permission rule, the 404-for-foreign-ids rule, and the exit codes it can produce.

---

## 7. Implementation order

1. `internal/api/pagination.go` — generic page loop; migrate members onto it
2. `internal/api/errors.go` + `internal/output/json.go` — tenant constants, local codes, `Meta.Action`
3. Read clients + httptest tests — capabilities, permissions, roles get/list, stores list, orders list/get, delivery get
4. Write clients + httptest tests — roles create/update/set-capabilities, role-assignments, store members, delivery label/slip
5. `cmd/list.go` + `cmd/write.go` — shared list flags/loop, `--yes`, `--from-json`, `--extra-field`, UUID checks
6. Read commands — `capabilities list`, `members permissions`, `roles list/get`, `stores list`, `orders list/get`, `delivery get`
7. Write commands — `roles create/update/set-capabilities`, `role-assignments create/delete`, `stores members add/update/remove`, `delivery label/slip`
8. Coverage guards — `implementedOps`, aliases, body self-test fixture fix
9. `cmd/cli_test.go` — per group: path + tenant header + envelope + one failure; `--yes` refusal sends nothing; `meta.action`
10. `cmd/help_topics.go`, `README.md`, `docs/api-coverage-gaps.md`, `CHANGELOG.md`
11. Verify: `make build`, `make test`, `make lint`

---

## 8. Execution tracking

| # | Step | Status |
|---|------|--------|
| 1 | `internal/api/pagination.go` — generic page loop; migrate members | DONE |
| 2 | `errors.go` + `output/json.go` — constants, local codes, `Meta.Action` | DONE |
| 3 | Read clients + httptest tests | DONE |
| 4 | Write clients + httptest tests | DONE |
| 5 | `cmd/list.go` + `cmd/write.go` | DONE |
| 6 | Read commands | DONE |
| 7 | Write commands | DONE |
| 8 | Coverage guards | DONE |
| 9 | `cmd/cli_test.go` command-level tests | DONE |
| 10 | Help topics, README, coverage-gaps doc, CHANGELOG | DONE |
| 11 | Verify: build + test + lint | DONE |

NOTE: steps 3-4 put the client tests for all new resources in one table-driven file,
`internal/api/resources_test.go`, rather than one file per resource; step 9 put the command
tests in `cmd/cli_resources_test.go` beside `cmd/cli_test.go`; `members permissions` lives in
`cmd/members_permissions.go` rather than `cmd/members.go`. `cmd/main_test.go`'s fake API now
records request bodies, and the tenancy help topic and its test list every command.

**Outcome.** All 18 operations are wrapped; `intentionallyUnwrapped` is empty and the three
coverage guards check every wrapped operation (8 body-carrying pairs). `members list` moved onto
the shared `runList` / `listAll` without a behaviour change except the page-cap message wording.
`make build`, `make test` (race) and `golangci-lint run ./...` (latest, as CI) pass with 0 issues.

---

## 9. Out of scope

- `skills/seli-api/` sync — done in the same PR, but through `seli-api-skill-maintainer`, after step 11.
- `make verify-api` against the live server and its findings — `seli-api-sync` step 6.
- A `--dry-run` for writes — the API offers none; the CLI could only echo the request. Revisit if agents need a preview.
- Downloading the label/slip PDF — the API returns a link; fetching it is the caller's job.
- Error catalog entries for the new 403/409 cases — wait for the backend's error code list.
- Release and rollout — `seli-api-sync` steps 7–8.
