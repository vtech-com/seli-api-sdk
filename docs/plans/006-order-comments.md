---
name: order-comments
status: done
goal: `seli orders comments list <code>` and `seli orders comments add <code>` wrap the 2026-12-16 order comments endpoints, and `seli delivery get` help states the new pickup status semantics.
description: Builds on plan 005 and the spec refresh to 2026-12-16 (commit 015d26d), which added GET and POST /api/orders/{code}/comments and clarified the waybill status of a pickup. Adds the first write on an order, with an idempotent retry the agent can see on stdout.
---

# Seli CLI SDK — Implementation Plan 006 (Order comments)

> **Milestone:** 006
> **Mapping:** `project-context.md` roadmap — keep the CLI in step with the Public API
> **Base:** v0.4.0 on `chore/spec-refresh-2026-12-17` (spec refresh commit `015d26d`)
> **Execution status:** see §8 (Execution tracking) at the bottom of this file.

---

## 1. Context

v0.4.0 wrapped every operation of the 2026-12-15 spec. The 2026-12-16 spec adds the order
comments thread: a paginated read and a post. It also rewords the waybill `status` and `type`
descriptions on `GET /api/delivery/{code}`: for a pickup, `awaiting_dispatch` and `in_delivery`
mean the goods are still travelling to the pickup store; only `awaiting_pickup` means ready to
collect. That second change touches no guard but is exactly the kind of field an agent reads
wrongly.

Authoritative source: `api/openapi.json` (`info.version` `2026-12-16`), fetched with
`make update-spec` and committed alone in `015d26d`. The owner asked for a release of the new
API on 2026-12-17 and declined to split the scope, so the recommended full scope was taken:
both endpoints, the help note, the skill sync, released as v0.5.0.

---

## 2. Counter-review findings (pre-implementation audit)

### 2.1 Spec defects — none found

### 2.2 Client gap: the 200/201 distinction and the Idempotency-Key header

`doItem` discards the status code, but the POST answers 201 for a new comment and 200 for a
replay of an earlier idempotency key. An agent that retries after a timeout must be able to
tell "posted now" from "already posted". Fix: a dedicated client method uses `DoWithHeaders`
(sending `Idempotency-Key` only when given) and reports `replayed` only when a key was sent
and the status is 200. The command maps it to `meta.action` `created` / `replayed`.

### 2.3 Missing output types — not applicable

The comment is printed through `output.Write`; `author` and `mentions` are passed through raw
so a null author survives.

### 2.4 Flag design

`body` → `--body` (required, non-blank, at most 2000 characters checked locally).
`mentions` (array of UUID) → repeated `--mention`, alias recorded in `bodyFieldAliasMap`;
each is UUID-checked locally and at most 20 are accepted. The header `Idempotency-Key` →
`--idempotency-key` (1–255 printable ASCII, checked locally). No `--from-json`: the body has
two flat fields.

### 2.5 CLI tenant enforcement

Both operations require `X-Tenant-Code`; both commands reuse `api.OrdersRequiresTenant`.

---

## 3. Deliverable scope

### Files modified
- `cmd/orders.go` — group text; registers `comments` after `list` and `get`
- `cmd/write.go` — `actionReplayed`
- `cmd/delivery.go` — pickup status note in `delivery get` OUTPUT
- `internal/output/json.go` — `Meta.Action` doc lists `replayed`
- `cmd/openapi_path_coverage_test.go`, `cmd/openapi_body_coverage_test.go` — wrap the two ops, `mentions` alias
- `cmd/cli_resources_test.go` — request, refusal, tenant and replay tests
- `skills/seli-api/` — via `seli-api-skill-maintainer`
- `CHANGELOG.md`, `docs/api-coverage-gaps.md`

### Files created
- `internal/api/order_comments.go` — `OrderComment`, list/list-all, `PostOrderComment`
- `cmd/order_comments.go` — `orders comments list`, `orders comments add`

---

## 4. API contract (authoritative — from `api/openapi.json` 2026-12-16)

### Auth
- `Authorization: Bearer {api_key}` — always required
- `X-Tenant-Code` — required (CLI rejects early if absent)

### GET /api/orders/{code}/comments
Path: `code` (string, `OR{N}`). Query: `page`, `pageSize` (default 20, max 100).
Comments only, never generated entries, newest first. Unknown, foreign or unreadable order → 404.
Response 200: `{ data: Comment[], meta: { pagination: { page, pageSize, total, totalPages } } }`.

Comment (all keys required): `id` (uuid), `body` (stored text; a mention is `@[<membershipId>]`
inside it), `createdAt` (date-time), `author` (`{ membershipId, name: string|null }` | null —
null when the author holds no membership in the tenant), `mentions` (array of
`{ membershipId, name: string|null }`, in order of first mention).

### POST /api/orders/{code}/comments
Header: `Idempotency-Key` (optional, ≤255 printable ASCII; a repeat on the same order by the
same key owner returns the first comment with 200 and posts nothing).
Body (`additionalProperties: false`): `body` (required, 1–2000 characters counted with the
mention markup), `mentions` (optional, array of uuid, at most 20; each becomes
`@[<membershipId>]` ahead of the text; a non-active member is dropped while the comment posts).
Needs the order's view reach only, in any status. 400 for empty / too long / unknown key /
over 20 mentions, nothing written. Response 201 (posted) or 200 (replay): `{ data: Comment }`.

### GET /api/delivery/{code} — description change only
`status`: a pickup can be at `awaiting_dispatch` or `in_delivery` while its goods travel to the
pickup store; only `awaiting_pickup` means ready to collect.

---

## 5. New error codes — none

Local refusals use the existing `VALIDATION_ERROR` and `INVALID_ID`; server statuses map
through `api.ExitCodeFor` unchanged.

---

## 6. Implementation details

### 6.1 Command surface

```
seli orders comments list <code> [--tenant <code>] [--page N] [--page-size N] [--all]
seli orders comments add  <code> --body <text> [--mention <membershipId> ...]
                          [--idempotency-key <key>] [--tenant <code>]
```

`add` prints the stored comment with `meta.action` `created` or `replayed`. Help states that
a dropped mention is visible only by comparing `.data.mentions` with what was sent, and that
a retry is safe only with the same idempotency key.

---

## 7. Implementation order

1. `internal/api/order_comments.go`
2. `cmd/order_comments.go`, `cmd/orders.go`, `cmd/write.go`, `internal/output/json.go`
3. `cmd/delivery.go` pickup note
4. Coverage guards and tests
5. `skills/seli-api/` — via `seli-api-skill-maintainer`
6. `CHANGELOG.md` and `docs/api-coverage-gaps.md`
7. Verify: `go test -race ./...`, `golangci-lint run ./...`

---

## 8. Execution tracking

| # | Step | Status |
|---|------|--------|
| 1 | `internal/api/order_comments.go` | DONE |
| 2 | Commands and action constant | DONE |
| 3 | `delivery get` pickup note | DONE |
| 4 | Coverage guards and tests | DONE |
| 5 | `skills/seli-api/` sync | DONE |
| 6 | `CHANGELOG.md`, `docs/api-coverage-gaps.md` | DONE |
| 7 | Verify: test + lint | DONE |

NOTE: the approval gate (Phase 3) was skipped at the owner's request: they asked for the
release directly and declined the scope question, so the recommended full scope was built.

NOTE: `make verify-api` was not run: no `SELI_API_KEY` / `SELI_TENANT` was available in this
session. It is GET-only and would not exercise the POST in any case.

Outcome: shipped as planned. Deviation: `replayed` is reported only when an idempotency key
was sent, so a server answering 200 to a keyless post is not mistaken for a replay.
`go test -race ./...` passes and `golangci-lint` reports 0 issues.

---

## 9. Out of scope

- Editing or deleting a comment: the spec has no such operation.
- Reading an order's generated history entries: the list excludes them and no other endpoint
  serves them.
