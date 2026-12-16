---
name: orders-issue-day-and-goods
status: done
goal: `seli orders list` takes the 2026-12-15 issue-day filters, and both order commands print every field the API now returns (issuedAt on list and get; createdBy, participants and goods on get).
description: Builds on plan 004 (orders invoice export) and the spec refresh to 2026-12-15 (commit 92fd58c), which only changed GET /api/orders and GET /api/orders/{code}. Adds two query parameters as flags and the response fields the typed models were silently dropping.
---

# Seli CLI SDK — Implementation Plan 005 (Orders: issue day and goods state)

> **Milestone:** 005
> **Mapping:** `project-context.md` roadmap — keep wrapped reads complete as the API grows
> **Base:** v0.3.0 on `chore/spec-refresh-2026-12-16` (spec refresh commit `92fd58c`); plan 004 code present and passing CI
> **Execution status:** see §8 (Execution tracking) at the bottom of this file.

---

## 1. Context

Plan 004 brought `seli orders list` / `seli orders get` up to the 2026-12-10 spec. Upstream
then added the **issue day** (when an order's goods first left the warehouse) as a list filter
and a field, and enriched the detail with who created the order, who is credited with it, and
its goods state (goods-issue request, per-line quantities, outbounds).

Authoritative source: `api/openapi.json` (`info.version` `2026-12-15`), fetched with
`make update-spec` and committed alone in `92fd58c`. No other operation changed. The owner
approved the full scope on 2026-12-16 (every change in this refresh, nothing deferred), to be
released as v0.4.0.

---

## 2. Counter-review findings (pre-implementation audit)

### 2.1 Spec defects — none found

Checked against the live server (read-only, 2026-12-16): `make verify-api` matches on every
endpoint it can reach; for `GET /api/orders/{code}` (which the script skips) a real order's
keys, its `goods` keys (including `passThrough` and `requests`) and its outbound keys are all
declared in the spec, and `issuedFrom/issuedTo` filter as documented.

### 2.2 Client gap: typed models drop the new fields

`api.OrderSummary` and `api.Order` are typed structs, so `encoding/json` discards any key they
do not name. Today that silently drops `issuedAt` on the list, and `issuedAt`, `createdBy`,
`participants` and `goods` on the detail. No coverage guard catches it (they read requests,
not responses). An agent reading stdout would conclude an order has no goods state or no
salesperson because the key never appears.

Fix: add the fields. `issuedAt` is `*string` (always present, null until goods leave).
`createdBy`, `participants` and `goods` are `json.RawMessage` **without** `omitempty`: all three
are required keys in the spec, and `createdBy: null` / `goods: null` carry meaning (system
write; not confirmed yet or unreadable) that must reach stdout as `null`, not vanish.

### 2.3 Missing output types — not applicable

Orders print the API models through `output.Write`; there is no separate display type.

### 2.4 Flag design

Read-side only. `--issued-from` / `--issued-to` follow `toKebab` of `issuedFrom` / `issuedTo`,
so no alias entries. They join the existing lifecycle-day map in `cmd/orders.go` and are
passed through as strings (the server validates the date).

### 2.5 CLI tenant enforcement — unchanged

Both commands already check `api.OrdersRequiresTenant`.

---

## 3. Deliverable scope

### Files modified
- `internal/api/orders.go` — `IssuedAt` on both models; `CreatedBy`, `Participants`, `Goods` on `Order`; `IssuedFrom/IssuedTo` in `ListOrdersParams`
- `cmd/orders.go` — two flags, help text (USAGE, FLAGS, OUTPUT)
- `cmd/cli_resources_test.go` — flag-to-query case, new fields reach stdout (including nulls)
- `skills/seli-api/` — via `seli-api-skill-maintainer` (same PR, per `CLAUDE.md`)
- `CHANGELOG.md` — `[Unreleased]` entry

### Files created
- none

---

## 4. API contract (authoritative — from `api/openapi.json` 2026-12-15)

### Auth
- `Authorization: Bearer {api_key}` — always required
- `X-Tenant-Code: {tenant_code}` — required (CLI rejects early if absent)

### GET /api/orders
New query (optional, string, `YYYY-MM-DD`, inclusive, tenant timezone; an order with no issue
time never matches this bound; combines with the other day bounds by AND):
`issuedFrom`, `issuedTo`.

Response 200: every row adds `issuedAt` (date-time | null, required) — "when the order's goods
first left the warehouse: the warehouse's reported time, or Seli's record of it when earlier;
null until they do. Kept when the order is later put on hold or cancelled".

### GET /api/orders/{code}
No parameter change. Response `data` adds (all required keys):
- `issuedAt` — date-time | null.
- `createdBy` — `{ membershipId (uuid), name (string|null) }` | null; null when the creator holds
  no membership in the tenant (a system or agent write).
- `participants` — array of `{ membershipId, name (string|null), relation: sales | referrer }`,
  sales before referrer, then by name; empty when none.
- `goods` — object | null; null before confirmation, when the order has no goods card yet, and
  when the caller cannot read it. Keys: `passThrough` (bool; true → requests, lines and
  outbounds empty), `requests[]` (every goods-issue request, cancelled included, newest first),
  `allocationState` (`not_allocated | allocated | null`),
  `girStatus` (`draft | in_progress | done | cancelled | null`), `lines[]` (`lineId, ordered,
  allocated, issued, unallocated`, catalog lines only), `outbounds[]` (`code, shipmentCode
  (string|null), status, warehouseCode, totalQuantity`, oldest first; a cancelled request's outbounds are left out).

---

## 5. New error codes — none

A bad date is a 400 → exit 5 through `api.ExitCodeFor`.

---

## 6. Implementation details

### 6.1 `internal/api/orders.go`

```go
type OrderSummary struct {
    // … existing …
    ConfirmedAt *string `json:"confirmedAt"`
    IssuedAt    *string `json:"issuedAt"`
    // …
}

type Order struct {
    // … existing …
    IssuedAt     *string         `json:"issuedAt"`
    CreatedBy    json.RawMessage `json:"createdBy"`
    Participants json.RawMessage `json:"participants"`
    Goods        json.RawMessage `json:"goods"`
}

type ListOrdersParams struct {
    // … existing …
    IssuedFrom, IssuedTo string
}
```

### 6.2 `cmd/orders.go` command surface

```
seli orders list … [--confirmed-from D] [--confirmed-to D] [--issued-from D] [--issued-to D] …
seli orders get <code> [--tenant <code>]
```

Help states: an order whose goods have not left the warehouse has `issuedAt: null` and never
matches an issue bound; `issuedAt` survives hold and cancellation; `goods: null` means not
confirmed yet / no goods card / unreadable — not "no goods"; `createdBy: null` means a system
or agent write; `participants: []` means nobody is credited.

---

## 7. Implementation order

1. `internal/api/orders.go` — model fields and list params
2. `cmd/orders.go` — flags and help text
3. Tests — `cmd/cli_resources_test.go`
4. `skills/seli-api/` — via `seli-api-skill-maintainer`
5. `CHANGELOG.md` and `docs/api-coverage-gaps.md`
6. Verify: `make build`, `make test`, `make lint`, `make verify-api`

---

## 8. Execution tracking

| # | Step | Status |
|---|------|--------|
| 1 | `internal/api/orders.go` | DONE |
| 2 | `cmd/orders.go` | DONE |
| 3 | Tests | DONE |
| 4 | `skills/seli-api/` sync | DONE |
| 5 | `CHANGELOG.md`, `docs/api-coverage-gaps.md` | DONE |
| 6 | Verify: build + test + lint + verify-api | DONE |

Outcome: shipped as planned. `--issued-from/--issued-to` on `orders list`; `issuedAt` on rows
and the detail; `createdBy`, `participants` and `goods` on the detail, passed through raw so
their nulls survive. Deviation: the help also documents `goods.passThrough` and
`goods.requests`, which the live check showed matter for reading empty goods lines. Tests,
`golangci-lint` (0 issues) and `make verify-api` pass.

---

## 9. Out of scope

- A dedicated command for outbounds or goods-issue requests: the spec has no such endpoint; the
  goods block on `orders get` is the only read.
- Filtering by participant or creator: the spec has no such parameter.
