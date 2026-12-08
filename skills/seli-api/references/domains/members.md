# Member domain relationships

Read this for any member lookup, or when resolving an exact person's identity for some other
write. `seli members list` and `seli members get <id>` are live commands backed by
`GET /api/members` and `GET /api/members/{id}`. For what a member may do, and for changing it,
read `access.md`.

## Read model

- A member record represents a **membership**, not a user account: `id` is the membership UUID,
  `userId` is the underlying user UUID. Use `id` when the leaf help asks for a member ID.
- `level` is `owner` or `member`. `status` is `active` or `inactive`. Both are enums — do not
  invent other values.
- `displayName`, `avatarUrl`, `contactEmail`, `contactPhone`, `jobTitle`, `department`, and
  `memberCode` are all nullable. A `null` means the field was never set for that member, not a
  broken record — do not treat it as missing data to report as an error.
- There is no `email` field distinct from `contactEmail`; when a request needs an identity
  resolved by "exact work email", match against `contactEmail`.

## Tenant scope

`X-Tenant-Code` is a **required** header on every `members` command in the Public API spec — the CLI rejects the command locally (exit 5, `TENANT_REQUIRED`) if no tenant resolves.
Always resolve a tenant before a member lookup — do not expect a global, cross-tenant listing.

## Resolving an exact member

1. Prefer `seli members list --tenant <code> --status active` and match on `contactEmail`
   case-insensitively. Accept only a single unambiguous match.
2. If more than one member shares a `contactEmail` (should not happen but do not assume it can't),
   or none match, ask the user rather than guessing which one they mean.
3. `seli members get <id>` only accepts a UUID — both "no such id" and "id belongs to another
   tenant" return the same 404, so a 404 here is not proof the member doesn't exist anywhere, only
   that it isn't visible in the resolved tenant.
4. Never resolve identity from the OS account, git author, API key, or local config — those are
   not Seli identities.

## Pagination

`members list` returns `meta.pagination.{page, pageSize, total, totalPages}` — there is no
`has_more` field and no `limit`; do not look for them. Use `--all` to auto-paginate (if it fails
after the first page the rows fetched so far come back beside an `error` key — they are not the
full set), or `--page-size 1` plus `meta.pagination.total` to answer a "how many members"
question without fetching every row.

## Out of scope (API does not expose this yet)

Inviting a new member, editing a member's profile, and removing a member from the tenant are
**not** in the Public API spec. Do not construct a call for them; say the CLI cannot do it and
point the user to the web UI. Changing what a member may do is in scope — through roles, role
grants and store postings (see `access.md`).
