# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

## [0.6.0] — 2026-12-22

### Added

- `seli vouchers list` and `seli vouchers get <code>` read the 2026-12-19 API's receipts,
  disbursements and transfers (plan 007), filtered by kind, state, fund, store, category,
  business day and voucher code.
- `seli customers list`, `seli customers get <id>` and `seli customers notes list <id>` read
  customers, their contacts, addresses, invoice details and notes (plan 007). **Known issue:**
  on 2026-12-22 the API itself answered 500 (exit 1) to `customers list` whenever customers
  matched, so these three commands are tested against the published spec only, not against live
  records.
- The new list commands refuse a filter flag with an empty value (exit 5) instead of dropping it
  and listing everything.
- The `seli-api` skill routes customer and voucher requests, with evals for a failing customer
  list, voucher states, and an order's owner versus its seller.

### Changed

- `seli orders get` help covers the five participant relations (owner, sales, support, follower,
  referrer) and the lines' manual-price fields (`manualPriceByMembershipId`, `manualPriceAt`,
  `manualPriceReplaced`). The first participant is no longer always the seller.

## [0.5.0] — 2026-12-17

### Added

- `seli orders comments list <code>` and `seli orders comments add <code>` wrap the
  2026-12-16 API's order comments (plan 006). `add` takes `--body`, repeated `--mention
  <membershipId>` and `--idempotency-key`; `meta.action` is `created` for a new post and
  `replayed` when the key was already used and nothing new was written.
- The `seli-api` skill routes order-comment requests and teaches the idempotent retry, with
  evals for a mention after a timeout and for pickup readiness.

### Changed

- `seli delivery get` help states the 2026-12-16 pickup semantics: only `awaiting_pickup`
  means ready to collect; `awaiting_dispatch` or `in_delivery` on a pickup means the goods are
  still on their way to the pickup store.

## [0.4.0] — 2026-12-16

### Added

- `orders list` takes the 2026-12-15 API's issue-day filters (plan 005):
  `--issued-from/--issued-to` bound the day an order's goods first left the warehouse.
- The `seli-api` skill routes "which orders left the warehouse" and "who sold this order /
  how much has shipped" requests, with evals for the issue-day filter and a null goods block.

### Fixed

- `orders list` rows and `orders get` no longer drop the fields the 2026-12-15 API added:
  rows and the detail carry `issuedAt`; the detail carries `createdBy`, `participants` and
  `goods` (goods-issue requests, per-line ordered/allocated/issued/unallocated units, and
  outbounds). A null `createdBy` or `goods` stays `null` on stdout.

## [0.3.0] — 2026-12-11

### Added

- `orders list` takes the 2026-12-10 API filters (plan 004): `--confirmed-from/--confirmed-to`,
  `--completed-from/--completed-to`, `--cancelled-from/--cancelled-to`,
  `--updated-from/--updated-to`, `--has-invoice-info`, and
  `--include lines,money,payment,invoice`, which attaches each order's blocks to its row so a
  VAT invoice export needs one call per page. With `--include` the page size is capped at 50
  (the API's limit) and `--all` pages by 50; an unknown block exits 5 without a request.
- The `seli-api` skill routes invoice-export requests and gains evals for lifecycle-day
  filters and the include export.

### Fixed

- `orders list` rows and `orders get` no longer drop fields the API returns: rows now carry
  `updatedAt`, `confirmedAt`, `completedAt`, `cancelledAt` and `noInvoice` (and the include
  blocks); the detail carries `storeCode`, `noInvoice` and `invoiceInfo`.

### Security

- Built with Go 1.26.12, which fixes the `net/http` vulnerabilities GO-2026-7049,
  GO-2026-7051 and GO-2026-7052 that `govulncheck` reports on 1.26.11.

## [0.2.1] — 2026-12-09

### Changed

- Synced with the 2026-12-08 API spec: IAM writes (`roles`, `role-assignments`,
  `stores members`) no longer require a write-enabled key, only the owner / `iam:admin`
  rules. Help text, README and the `seli-api` skill no longer mention write-enabled keys.

## [0.2.0] — 2026-12-08

### Added

- Commands for every operation in the 2026-12-07 API spec (plan 003):
  `members permissions`, `capabilities list`, `roles list|get|create|update|set-capabilities`,
  `role-assignments create|delete`, `stores list`, `stores members add|update|remove`,
  `orders list|get`, and `delivery get|label|slip` (`--extra-field`, `--qr-value`).
- The CLI's first write commands. Each prints `meta.action` (`created`, `updated`,
  `replaced`, `deleted`) so a deleted record is never mistaken for a live one.
- `--yes` is required by the three writes that remove access (`roles set-capabilities`,
  `role-assignments delete`, `stores members remove`); without it they exit 5 with
  `CONFIRMATION_REQUIRED` and send nothing.
- New local error code `INVALID_ID` for a malformed UUID argument or flag (exit 5, nothing sent).
- The bundled `seli-api` skill covers the new surface: its description names every command
  group, a new `references/domains/access.md` explains roles, grants and store postings (replace
  semantics of `set-capabilities`, remove versus suspend, when `--yes` is warranted), and four
  new evals test those judgements.
- `seli-api-sync` developer skill (`.agents/skills/seli-api-sync/`): the process for bringing the
  CLI in step with a changed Seli Public API. It refreshes the spec, uses the coverage guards as
  the drift inventory, and stops to agree the scope. It builds through `api-command-builder`,
  syncs the shipped skill through `seli-api-skill-maintainer`, then verifies against a live
  server, releases, and rolls out to the agent's host. Adapted from Capigo's `capigo-api-sync`.

### Changed

- `api/openapi.json` refreshed to the live spec `2026-12-07` (21 operations, up from 10).
- The `--all` page loop is shared by every paginated list. Its page-cap message now says
  "records" and "filter flags" instead of naming members.

## [0.1.3] — 2026-11-18

### Changed

- The Seli API host moved to a new domain. The `SELI_DEFAULT_API_URL` and
  `SELI_HOMEPAGE` repository variables now point at it, so this release
  defaults to the new host. Earlier releases default to a host that no longer
  resolves: set `SELI_API_URL` (or pass `--api-url`) to keep using them.

## [0.1.2] — 2026-10-23

### Changed

- The `.deb` and Homebrew cask now name the Seli homepage instead of the
  GitHub repository: the `SELI_HOMEPAGE` repository variable is set, and the
  release reads it.
- README reorganised to match the Capigo CLI SDK layout: per-channel install
  sections (install script, `.deb`, Homebrew, Releases, source, `go install`),
  a command overview, configuration precedence and headless-host guidance, a
  JSON contract table, and AI-agent integration examples including the
  bundled `seli-api` skill install.

## [0.1.1] — 2026-10-23

### Fixed

- v0.1.0 published its GitHub Release but no Homebrew cask: the tap token in
  `.goreleaser.yml` used `envOrDefault`, and GoReleaser renders repository
  tokens with an env-only template that accepts nothing but `{{ .Env.NAME }}`.
  The token is now `{{ .Env.TAP_GITHUB_TOKEN }}`, and a test fails on any other
  form — `goreleaser check` and a `--skip=publish` rehearsal both miss it.
- `release-on-merge.yml` skipped the main → develop back-merge whenever Publish
  failed, leaving develop without the released CHANGELOG section. It now runs
  as soon as the tag exists.

## [0.1.0] — 2026-10-23

### Added

- Homebrew cask: `brew install --cask vtech-com/tap/seli` (macOS), published to
  the same tap as capigo. A release without the `TAP_GITHUB_TOKEN` secret warns
  and skips the cask instead of failing.
- `release.yml` checks the tap token before anything is published: missing →
  warning and no cask; set but expired, revoked, or not granted the tap → the
  release stops before publishing.

### Fixed

- `release.yml` passed `SELI_HOMEPAGE` / `SELI_MAINTAINER` to the wrong step, so
  the package metadata always used the fallback. They now reach GoReleaser.
- `CONTRIBUTING.md`: release PRs are merged with a merge commit, not squashed.

### Fixed

- `SECURITY.md` sent vulnerability reports to an email on a domain that belongs to
  an unrelated site, and said 0.x releases are unsupported. Reports now go
  through GitHub private vulnerability reporting, and the latest release is the
  supported one. Package `homepage` / `maintainer` come from the `SELI_HOMEPAGE`
  / `SELI_MAINTAINER` repository variables instead of being hardcoded.
- **Every API call was broken.** The base URL ended in `/api/v1` and the paths
  were `/health` and `/members`, but the service answers on `/api/health`,
  `/api/members` and `/api/members/{id}` — `/api/v1/*` is a 404. The base URL is
  now the host only and each endpoint carries its spec path verbatim.
  `api/openapi.json` is refreshed from the live spec with `make update-spec`.
- `--verbose` printed nothing. It now traces every request and response to
  stderr, with the `Authorization` header always redacted.
- A hung server hung the CLI forever. Requests now time out after 30 seconds
  (exit 6).
- A missing API key still sent `Authorization: Bearer ` and spent a round trip
  to learn it. It is now diagnosed locally — exit 2, `AUTH_MISSING_HEADER`,
  naming `SELI_API_KEY` and `seli auth login` — and nothing is sent.
- A plain `http://` base URL was accepted, sending the key in clear text. It is
  now refused (exit 5, `INSECURE_BASE_URL`) unless the host is `localhost` or
  `127.0.0.1`.
- A wrapped error fell through to exit 1, and 409 and 422 had no exit code.
  Exit codes are now resolved with `errors.As`: 409 maps to 8, 422 to 5, and a
  timeout or any other transport failure to 6.
- The server's request id was dropped. The service sends none today, so the
  id the client generates for each request (`X-Request-Id`) is now named in
  every error envelope as `request_id`.
- A failure part-way through `members list --all` discarded the pages already
  fetched. They are now printed, with an `error` key above them (see Added).
- `seli config set` help pointed at `auth login` before it existed and showed a
  base URL with a stale path.
- Generic `API_KEY`, `API_URL` and `TENANT` environment variables were honoured,
  and won over the `SELI_*` ones, so a stranger's `API_URL` could receive the
  API key. The CLI now reads only `SELI_API_KEY`, `SELI_API_URL` and
  `SELI_TENANT`.
- A redirect was followed, and Go forwards the `Authorization` header to the same
  host whatever the scheme, so an https origin redirecting to http leaked the key
  in clear text. Redirects are never followed: a 3xx is reported as
  `UNEXPECTED_REDIRECT` (exit 1) naming where it pointed.
- A base URL with a path, query, fragment or credentials produced garbage
  request URLs (`https://h/x?y=1/api/health`). It must be host only, e.g.
  `https://<host>`; anything else is refused locally with exit 5. Messages about
  a bad base URL no longer repeat it, since it can carry a password.
- `members list --page 0`, `--page-size 0` and negative values were silently
  dropped, reading page 1 or the server's default. They now exit 5.
- `members list --all` trusted the server's `totalPages` with no ceiling, and
  read a reply with no `meta.pagination` as "that was the last page". It now
  stops after 1000 pages with `PAGE_LIMIT_EXCEEDED`, and fails when pagination
  is missing; both print the rows fetched so far under an `error` key.
- Saving the config wrote to a fixed `config.json.tmp`, so a symlink planted at
  that name received the config, API key included. It now writes through a
  unique temp file created exclusively, and tightens an existing `~/.seli` to
  mode 0700 on every save.

### Changed

- The API host is configuration, never code. The base URL is the first of
  `--api-url`, `SELI_API_URL`, the profile's `api_url`, and a default baked in at
  build time from `SELI_DEFAULT_API_URL` (`-ldflags -X`, set by the Makefile and
  `.goreleaser.yml`). The hardcoded default is gone; if every layer is empty the
  CLI fails locally with exit 5 and `API_URL_MISSING`. `seli version` prints the
  baked-in default as `default_api_url`.
- The release workflow now takes `vars.SELI_DEFAULT_API_URL` and fails before
  building if it is unset or not `https://`, can be called from another workflow
  with a `tag` input, and refuses a tag that is not `vX.Y.Z`, not on `main`, or
  has no matching `CHANGELOG.md` section.
- One error type, `api.APIError` (code, message, request id, HTTP status, the
  server's raw body), replaces both `api.Error` and `cmd.CLIError`. Failures
  print `{"error": {…}}` on stdout with `request_id`, `http_status` and `raw`
  (the server's body, verbatim) beside `code` and `message`, and a one-line
  summary on stderr.
- Every command prints through `internal/output`: `{"data": …, "meta": …}`,
  indented. The API's own `meta` is passed through untouched — `members list`
  keeps its `pagination` object as the API sends it.
- `meta.tenant` and `meta.tenant_source` (`flag`, `env` or `config`) name the
  tenant every tenant-scoped command resolved to and where that came from.
- `members list --all` asks for pages of 100 unless `--page-size` is given,
  instead of 20: fewer round trips for the same rows.
- Commands are listed in the order they are registered, reads first, not
  alphabetically: `seli members --help` shows `list` before `get`.
- `seli members get --help` now shows a complete member in its OUTPUT section
  (all twelve fields, the seven nullable ones included), and `members list`
  points at it. The pages named none of them before.
- The client refuses to read a response body over 16 MiB, and `members get`
  escapes the id in the request path.
- Docs: the README, `docs/project-context.md`, the shipped `seli-api` agent skill
  (with new evals) and the `api-command-builder` conventions now describe the
  hardened CLI: `/api/...` paths, the host as configuration (`<host>`), the
  `auth login` quickstart, exit codes 0–8, the error envelope, `meta.tenant_source`,
  and the API's own `meta.pagination`.

### Added

- `seli auth login --key <ssk_…>` stores the API key in the active profile,
  creating the profile if the config has none, and `seli auth logout` removes it.
  The key is never echoed.
- `members list --all` prints the rows fetched so far under an `error` key when
  a page after the first fails, in one JSON document, with a non-zero exit.
- A `GETTING STARTED` section in `seli --help`.
- `make update-spec` fetches the OpenAPI document from `SELI_SPEC_URL` (default
  `$SELI_DEFAULT_API_URL/api/openapi`) and pretty-prints it.
- Spec-drift guards that fail `make test` (and so CI) the moment `api/openapi.json`
  outgrows the CLI:
  - every `METHOD /path` in the spec is either wrapped (`implementedOps`) or
    listed as deliberately unwrapped with a reason (`intentionallyUnwrapped`;
    the seven operations plan 003 will wrap today);
  - every query parameter of a wrapped GET has a flag, camelCase and snake_case
    becoming kebab-case (`pageSize` is `--page-size`), with a documented alias
    map for renames;
  - every body field of a wrapped write has a flag or the command registers
    `--from-json`. No wrapped operation has a body yet; the mechanism is proven
    against the spec's own POSTs so the first write command lands under guard.
- Help-page tests: every runnable command carries PURPOSE, USAGE, FLAGS and
  OUTPUT in that order, FLAGS documents exactly the flags the command defines,
  OUTPUT names `.data`, no page advertises an output mode, `list` leads its
  group, no subcommand is registered twice, and an unknown subcommand exits 5
  with a suggestion.
- `seli help tenancy`, `seli help output` and `seli help exit-codes`: the
  cross-cutting contracts (tenant resolution and `meta.tenant_source`, the
  `{error?, data, meta}` envelope and partial results, exit codes 0-8 and the
  CLI-side error codes) stated once. A test fails if a page points at a topic
  that does not exist.
- `make verify-api` (`scripts/verify_api.py`) calls the live API, read-only and
  GET only, with `SELI_API_URL`, `SELI_API_KEY` and `SELI_TENANT`. For every
  GET in the spec that needs no path parameter, and every by-id GET reachable
  from a collection, it reports MISSING, EXTRA or STATUS against the response
  schema, and checks that each wrapped command's help OUTPUT names every field
  the API returned. The key is never printed.
- `.env.example` documenting `SELI_API_URL`, `SELI_API_KEY`, `SELI_TENANT`,
  `SELI_DEFAULT_API_URL` and `SELI_SPEC_URL`, with placeholders only.
- An empty-but-wired error catalog (`internal/api/error_catalog.go`): entries
  are added only from the Seli backend's own error code list.
- Tests for the client (timeout, redacted `--verbose`, `http://` refused,
  request id, exit-code mapping) and, for the first time, end-to-end tests of
  the commands themselves in `cmd/`.
- `internal/api` HTTP client: base URL resolution, `Authorization`,
  `X-Tenant-Code`, `User-Agent`, and `X-Request-Id` header injection, and
  `ErrorEnvelope` decoding.
- `--tenant` global flag (`--tenant` / `SELI_TENANT` / `config.default_tenant`
  resolution order).
- `seli health` — `GET /api/health`.
- `seli members list` / `seli members get <id>` — `GET /api/members` and
  `GET /api/members/{id}`, with `--page`, `--page-size`, `--status`, and
  `--all` auto-pagination on `list`.
- Initial project scaffold: cobra/viper CLI skeleton, config profile store,
  build tooling (Makefile, golangci-lint, goreleaser), CI/CodeQL workflows,
  and install script — cloned from the shared project structure, without any
  Seli-specific API client or domain commands yet.
