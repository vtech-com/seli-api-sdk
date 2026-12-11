---
name: orders-invoice-export
status: done
goal: `seli orders list` takes the 2026-12-10 lifecycle-day filters, `--has-invoice-info` and `--include`, and both order commands print every field the API now returns (lifecycle times, noInvoice, invoiceInfo, storeCode, the include blocks).
description: Builds on plan 003 (orders list/get) and the spec refresh to 2026-12-10 (commit 84a47c9), which only changed GET /api/orders and GET /api/orders/{code}. Adds ten query parameters as flags, a 50-row page ceiling when blocks are included, and the response fields the typed models were silently dropping.
---

# Seli CLI SDK — Implementation Plan 004 (Orders: invoice export)

> **Milestone:** 004
> **Mapping:** `project-context.md` roadmap — keep wrapped reads complete as the API grows
> **Base:** v0.2.1 on `chore/spec-refresh-2026-12-10` (spec refresh commit `84a47c9`); plan 003 code present and passing CI
> **Execution status:** see §8 (Execution tracking) at the bottom of this file.

---

## 1. Context

Plan 003 wrapped `GET /api/orders` (`seli orders list`) and `GET /api/orders/{code}`
(`seli orders get`). Upstream then built a VAT-invoice export on those two endpoints: the list
gained filters on the confirmation, completion, cancellation and last-change days, a
`hasInvoiceInfo` filter, and an `include` parameter that attaches each order's lines, money,
payment and invoice snapshot to the row, so an export needs one call per page. The detail
gained the invoice snapshot, `noInvoice`, `storeCode`, and VAT figures inside `lines` and
`money`.

Authoritative source: `api/openapi.json` (`info.version` `2026-12-10`), fetched with
`make update-spec` and committed alone in `84a47c9`. No other operation changed. The owner
approved scope A–E on 2026-12-10 (every change in this refresh, nothing deferred).

---

## 2. Counter-review findings (pre-implementation audit)

### 2.1 Spec defects — none found

Checked against the live server (read-only, 2026-12-10): a list row carries exactly the
documented keys with and without `include`; repeated `include` and comma-separated `include`
both work; `pageSize=51` with `include` returns 400 as documented.

### 2.2 Client gap: typed models drop the new fields

`api.OrderSummary` and `api.Order` are typed structs, so `encoding/json` discards any key they
do not name. Today that silently drops, on the list, `confirmedAt`, `completedAt`,
`cancelledAt`, `updatedAt`, `noInvoice` and all four include blocks, and on the detail
`invoiceInfo`, `noInvoice` and `storeCode`. No guard catches this (the coverage guards read
requests, not responses). An agent reading stdout would conclude an order has no invoice data
because the key never appears — the exact failure the output rule in `CLAUDE.md` forbids.

Fix: add the fields. Include blocks are `json.RawMessage` with `omitempty`, so a block not
requested stays absent, while a requested `invoiceInfo: null` stays `null` (a raw `null` is
non-empty). Nested objects stay raw, as plan 003 decided for the detail.

### 2.3 Missing output types — not applicable

Orders print the API models through `output.Write`; there is no separate display type.

### 2.4 Flag design

All read-side; no body. Flags follow `toKebab` of the parameter names, so no alias entries:

- `--confirmed-from/--confirmed-to`, `--completed-from/--completed-to`,
  `--cancelled-from/--cancelled-to`, `--updated-from/--updated-to`: strings, passed through
  like the existing `--created-from/--created-to` (the server validates the date).
- `--has-invoice-info`: bool. The API accepts only `true`, so the flag sends `true` when set
  and nothing otherwise; there is no way to send a value the server rejects.
- `--include`: string slice (repeat or comma-separate), validated locally against
  `lines, money, payment, invoice` (exit 5, `VALIDATION_ERROR`, nothing sent), de-duplicated,
  and sent as one comma-separated value (`explode: false` in the spec).
- Page size with `--include`: the API's ceiling drops to 50 and a larger value is a 400. The
  command caps at 50 the way it caps at 100 today, and `--all` pages by 50. The help says so.

### 2.5 CLI tenant enforcement — unchanged

Both commands already check `api.OrdersRequiresTenant`.

---

## 3. Deliverable scope

### Files modified
- `internal/api/orders.go` — new `OrderSummary` / `Order` fields; `ListOrdersParams` filters and `Include`
- `cmd/list.go` — let a command lower the page-size ceiling (`listFlags.maxPageSize`)
- `cmd/orders.go` — new flags, include validation, help text (USAGE, FLAGS, OUTPUT)
- `internal/api/resources_test.go` — query encoding for the new params, new fields decoded
- `cmd/cli_resources_test.go` — flag-to-query cases, include validation, 50 ceiling, fields on stdout
- `skills/seli-api/` — via `seli-api-skill-maintainer` (same PR, per `CLAUDE.md`)
- `CHANGELOG.md` — `[Unreleased]` entry

### Files created
- none

---

## 4. API contract (authoritative — from `api/openapi.json` 2026-12-10)

### Auth
- `Authorization: Bearer {api_key}` — always required
- `X-Tenant-Code: {tenant_code}` — required (CLI rejects early if absent)

### GET /api/orders
Existing query: `page`, `pageSize` (default 20, max 100; **at most 50 with include, larger is a 400**),
`status` (repeatable), `storeId`, `createdFrom`, `createdTo`, `q`.

New query (all optional, strings, `YYYY-MM-DD`, inclusive, tenant timezone; an order with no such
time never matches that bound; bounds combine with AND):
`confirmedFrom`, `confirmedTo`, `completedFrom`, `completedTo`, `cancelledFrom`, `cancelledTo`,
`updatedFrom`, `updatedTo`.

`hasInvoiceInfo` — enum `["true"]`; keeps orders holding an invoice snapshot; any other value is a 400.

`include` — array of `lines | money | payment | invoice`, `style: form`, `explode: false`; unknown value is a 400.

Response 200: `{ data: OrderRow[], meta: { pagination } }`. Every row adds
`confirmedAt`, `completedAt`, `cancelledAt` (string|null), `updatedAt` (string), `noInvoice` (bool);
with include, `lines[]`, `money`, `payment` (object|null), `invoiceInfo` (object|null:
`buyerName, legalName, taxCode, address, email`), each exactly as the detail has it.

### GET /api/orders/{code}
No parameter change. Response `data` adds `storeCode` (string|null), `noInvoice` (bool),
`invoiceInfo` (object|null); `lines[]` add `vatRate`, `vatRateSource`, `discount`; `money` adds
`taxMode`, `priceBasis`, `campaignDiscount`, `netTotal`, `vatTotal`, `groups[]`, and per-line
VAT; `payment` adds `creditPaid`, `fundTypes`. The nested additions already reach stdout
(raw pass-through); the three top-level ones do not.

---

## 5. New error codes — none

400 from a bad date or an over-size page maps to exit 5 through `api.ExitCodeFor`. Local
`--include` validation uses the existing `failValidation` (`VALIDATION_ERROR`, exit 5).

---

## 6. Implementation details

### 6.1 `internal/api/orders.go`

```go
type OrderSummary struct {
    // … existing fields …
    UpdatedAt   string          `json:"updatedAt"`
    ConfirmedAt *string         `json:"confirmedAt"`
    CompletedAt *string         `json:"completedAt"`
    CancelledAt *string         `json:"cancelledAt"`
    NoInvoice   bool            `json:"noInvoice"`
    // Present only when asked for with include; passed through verbatim.
    Lines       json.RawMessage `json:"lines,omitempty"`
    Money       json.RawMessage `json:"money,omitempty"`
    Payment     json.RawMessage `json:"payment,omitempty"`
    InvoiceInfo json.RawMessage `json:"invoiceInfo,omitempty"`
}

type Order struct {
    // … existing fields …
    StoreCode   *string         `json:"storeCode"`
    NoInvoice   bool            `json:"noInvoice"`
    InvoiceInfo json.RawMessage `json:"invoiceInfo"`
}

type ListOrdersParams struct {
    // … existing …
    ConfirmedFrom, ConfirmedTo, CompletedFrom, CompletedTo string
    CancelledFrom, CancelledTo, UpdatedFrom, UpdatedTo     string
    HasInvoiceInfo bool     // sends hasInvoiceInfo=true when set
    Include        []string // sent as one comma-separated include value
}
```

### 6.2 `cmd/list.go`

`listFlags` gains `maxPageSize int` (0 = `listMaxPageSize`). `params` caps at it and `--all`
pages at `min(listAllPageSize, max)`. `orders list` sets it to 50 before running when
`--include` is non-empty.

### 6.3 `cmd/orders.go` command surface

```
seli orders list [--tenant <code>] [--status <state> ...] [--store-id <uuid>]
                 [--created-from D] [--created-to D] [--confirmed-from D] [--confirmed-to D]
                 [--completed-from D] [--completed-to D] [--cancelled-from D] [--cancelled-to D]
                 [--updated-from D] [--updated-to D] [--has-invoice-info]
                 [--include lines,money,payment,invoice] [--search <text>]
                 [--page N] [--page-size N] [--all]
seli orders get <code> [--tenant <code>]
```

Help OUTPUT examples show the new row fields and the include blocks, and say plainly: a
cancelled order keeps `confirmedAt` (filter by `--status` to drop it), `noInvoice: true` means
the buyer declined an invoice, `invoiceInfo: null` means no snapshot, and a block absent from a
row was not requested — not empty.

---

## 7. Implementation order

1. `internal/api/orders.go` — model fields and list params
2. `cmd/list.go` — per-command page-size ceiling
3. `cmd/orders.go` — flags, include validation, help text
4. Tests — `internal/api/resources_test.go`, `cmd/cli_resources_test.go`
5. `skills/seli-api/` sync via `seli-api-skill-maintainer`
6. `CHANGELOG.md` update
7. Verify: `make build`, `make test`, `make lint` (`make check`), then `make verify-api`

---

## 8. Execution tracking

| # | Step | Status |
|---|------|--------|
| 1 | `internal/api/orders.go` — model fields and list params | DONE |
| 2 | `cmd/list.go` — per-command page-size ceiling | DONE |
| 3 | `cmd/orders.go` — flags, include validation, help text | DONE |
| 4 | Tests | DONE |
| 5 | `skills/seli-api/` sync | DONE |
| 6 | `CHANGELOG.md` update | DONE |
| 7 | Verify: build + test + lint, verify-api | DONE |

**Outcome (2026-12-10).** Shipped as planned: ten new `orders list` flags, a per-command
page-size ceiling in `cmd/list.go` (50 with `--include`), and the response fields the models
were dropping. `go test ./...` 383 passed, golangci-lint (latest, as CI) 0 issues,
`make verify-api` matches on every checked endpoint. `orders get` is skipped by verify-api
(needs a code), so it was smoke-tested by hand against the live server: every top-level key the
server returns is printed. The skill sync touched only the frontmatter trigger phrases and added
evals 14–15; the date flags are not repeated in the skill because leaf help owns them.

---

## 9. Out of scope

- An `orders export` command that writes an invoice file: the API returns data, not a file;
  `--include invoice --all` already gives one document an agent can transform.
- Local `YYYY-MM-DD` validation of the date flags: the existing `--created-*` flags leave it to
  the server (exit 5 on 400); the new ones match them.
