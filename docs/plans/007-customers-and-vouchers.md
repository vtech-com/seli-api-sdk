---
name: customers-and-vouchers
status: done
goal: `seli customers` and `seli vouchers` wrap the five read operations the 2026-12-19 API added, and `seli orders get` help states the new participant relations and manual-price fields.
description: Builds on plan 006 and the spec refresh to 2026-12-19. Adds two read-only command groups that pass records through verbatim, and refuses empty filter values so a dropped filter cannot look like an answer.
---

# Seli CLI SDK — Implementation Plan 007 (Customers and vouchers)

> **Milestone:** 007
> **Mapping:** `project-context.md` roadmap — keep the CLI in step with the Public API
> **Base:** v0.5.0 on `chore/spec-refresh-2026-12-22` (spec refresh commit `5e12a94`)
> **Execution status:** see §8 (Execution tracking) at the bottom of this file.

---

## 1. Context

The 2026-12-19 spec adds five GET operations: customers (list, detail, notes) and vouchers
(list, detail). It also adds three manual-price fields to order lines and widens
`participants[].relation` from two values to five. The coverage guards report the operations;
they do not see response changes, which came from comparing the two documents.

The owner approved the full scope on 2026-12-22, knowing that `GET /api/customers` was failing
on the server.

---

## 2. Counter-review findings (pre-implementation audit)

### 2.1 Spec and server defects

`GET /api/customers` answers 500 on the test tenant whenever customers match; only filters that
match nobody answer 200. Recorded as issue 6 in `docs/api-coverage-gaps.md`. The CLI does not
work around it: the 500 reaches stdout as an `error` with exit 1 and no `data` key.

### 2.2 Records are passed through, not modelled

`Voucher`, `Customer` and `CustomerNote` are `json.RawMessage`. The CLI reads no field of them,
nulls and decimal strings carry meaning, and `customFields` has no fixed shape. This departs from
the structs used for orders, which would drop any top-level field the API adds.

### 2.3 Order changes need no code

Order lines and participants were already raw, so the new fields reach stdout today. The help
was wrong: it said participants are sales then referrer.

### 2.4 Flag design

Names follow the guard's kebab-case rule; `q` is `--search`, as on orders. `hasInvoiceInfo`
filters both ways, so it is sent only when the flag is given and accepts `=false`. For
`notPlaced`, `noCarer` and `noPriceGroup` the spec defines `false` as no filter or gives it no
meaning, so only `true` is sent. The two combinations the spec answers with 400 are refused locally.

### 2.5 Empty filter values

The client omits empty parameters, so `--code "$UNSET"` would list every customer. The new list
commands refuse an empty filter value (exit 5). Older list commands keep their behaviour; see §9.

### 2.6 CLI tenant enforcement

All five operations require `X-Tenant-Code`: `CustomersRequiresTenant`, `VouchersRequiresTenant`.

---

## 3. Deliverable scope

### Files created
- `internal/api/customers.go`, `internal/api/vouchers.go`
- `cmd/customers.go`, `cmd/vouchers.go`

### Files modified
- `internal/api/pagination.go`, `internal/api/errors.go`, `cmd/list.go`, `cmd/write.go` — shared helpers
- `cmd/orders.go`, `cmd/help_topics.go` — help text
- `cmd/*_test.go` — coverage maps, request, refusal, tenant, pass-through and 500 tests
- `scripts/verify_api.py` — live help samples for the new pages
- `skills/seli-api/`, `CHANGELOG.md`, `README.md`, `docs/api-coverage-gaps.md`, `docs/project-context.md`

---

## 4. API contract (authoritative — from `api/openapi.json` 2026-12-19)

All: `Authorization: Bearer {api_key}`, `X-Tenant-Code` required. Lists take `page`, `pageSize`
(default 20, max 100) and return `{ data: [], meta: { pagination } }`.

- `GET /api/vouchers` — `kind` (receipt|disbursement|transfer), `state` repeated
  (draft|submitted|rejected|posted|cancelled), `fundId`, `storeId`, `categoryId` (uuid),
  `businessDateFrom`, `businessDateTo`, `q` (code only).
- `GET /api/vouchers/{code}` — list fields plus `note`, `rejectionReason`, `submittedAt`,
  `postedAt`, `rejectedAt`, `cancelledAt`, `lines`.
- `GET /api/customers` — `q`, `code`, `phone`, `status` repeated (active|inactive|suspended),
  `tag` repeated (requires all), `stageId` repeated, `notPlaced`, `buyerState` (prospect|buyer),
  `carerMembershipId` repeated, `noCarer`, `contactName`, `contactPhone`, `contactEmail`,
  `priceGroupId`, `priceGroupCode`, `noPriceGroup` (403 without the price-group view right),
  `hasInvoiceInfo`, `provinceCode`, and From/To pairs for `created`, `updated`, `lastOrder`.
- `GET /api/customers/{id}` — list fields plus `customFields`, `deliveryAddresses`, `notes`
  (20 newest) and `notesTotal`. `id` is a UUID, not the code.
- `GET /api/customers/{id}/notes` — live notes, newest first.

---

## 5. New error codes — none

---

## 6. Command surface

```
seli vouchers list [filters] [--page N] [--page-size N] [--all]
seli vouchers get <code>
seli customers list [filters] [--page N] [--page-size N] [--all]
seli customers get <id>
seli customers notes list <id> [--page N] [--page-size N] [--all]
```

---

## 7. Implementation order

1. API client
2. Commands and shared helpers
3. Order help
4. Coverage guards and tests
5. `skills/seli-api/` sync
6. Documentation and `CHANGELOG.md`
7. Verify: test, lint, `make verify-api`

---

## 8. Execution tracking

| # | Step | Status |
|---|------|--------|
| 1 | API client | DONE |
| 2 | Commands and shared helpers | DONE |
| 3 | Order help | DONE |
| 4 | Coverage guards and tests | DONE |
| 5 | `skills/seli-api/` sync | DONE |
| 6 | Documentation and `CHANGELOG.md` | DONE |
| 7 | Verify: test, lint, `make verify-api` | DONE |

NOTE: the approval gate was given in chat for the scope; the owner did not ask to review this
file before implementation.

Outcome: shipped as planned. `go test -race ./...` passes and `golangci-lint` reports 0 issues.
`make verify-api` matches the spec on every endpoint it could read except `GET /api/customers`,
which answers 500 (§2.1), so the customer commands were not verified against live records.
`vouchers list` and `vouchers get` were run against live records.

---

## 9. Out of scope

- Creating or changing customers, notes or vouchers: the spec has no such operation.
- Refusing empty filter values on the older list commands: a behaviour change of its own.
