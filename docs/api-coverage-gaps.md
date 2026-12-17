# API coverage gaps

Living backlog of what the Seli Public API offers versus what the `seli` CLI wraps,
plus API-level problems to report to the backend. Update it whenever a command lands
or the live spec changes.

**Last assessed:** 2026-12-17
**Source:** the live spec at `<host>/api/openapi` (`info.version: 2026-12-16`, 23 operations).
Every query parameter of the wrapped operations has a flag, and every field the order reads
return reaches stdout (plans 004 and 005; checked against the live server 2026-12-16). Order
comments are wrapped by plan 006.
`<host>` is the configured API host (`SELI_API_URL`); it is deliberately not written down here.

## Wrapped — every operation in the spec (plan 003)

| Endpoint | CLI command |
|---|---|
| `GET /api/health` | `seli health` |
| `GET /api/members` | `seli members list` |
| `GET /api/members/{id}` | `seli members get` |
| `GET /api/members/{id}/permissions` | `seli members permissions` |
| `GET /api/capabilities` | `seli capabilities list` |
| `GET /api/roles` | `seli roles list` |
| `GET /api/roles/{id}` | `seli roles get` |
| `POST /api/roles` | `seli roles create` |
| `PATCH /api/roles/{id}` | `seli roles update` |
| `PUT /api/roles/{id}/capabilities` | `seli roles set-capabilities` |
| `POST /api/role-assignments` | `seli role-assignments create` |
| `DELETE /api/role-assignments/{id}` | `seli role-assignments delete` |
| `GET /api/stores` | `seli stores list` |
| `POST /api/stores/{storeId}/members` | `seli stores members add` |
| `PATCH /api/stores/{storeId}/members/{membershipId}` | `seli stores members update` |
| `DELETE /api/stores/{storeId}/members/{membershipId}` | `seli stores members remove` |
| `GET /api/orders` | `seli orders list` |
| `GET /api/orders/{code}` | `seli orders get` |
| `GET /api/orders/{code}/comments` | `seli orders comments list` (plan 006) |
| `POST /api/orders/{code}/comments` | `seli orders comments add` (plan 006) |
| `GET /api/delivery/{code}` | `seli delivery get` |
| `POST /api/delivery/{code}/label/100x150` | `seli delivery label` |
| `POST /api/delivery/{code}/slip/a4` | `seli delivery slip` |

## In the API, not yet wrapped

Nothing. When `make update-spec` brings new operations, the coverage guards in `cmd/` list
them; record the ones deferred here.

## API-level issues to report to the backend

1. **`servers[0].url` is not a contract.** It pointed at a host that did not resolve until the
   2026-12-07 spec, which names the live host. The CLI still never reads its default from the
   spec; `make update-spec` must not turn it into one.
2. **No request-id echo.** Responses do not return an `X-Request-Id` header and error bodies
   carry no `request_id`, so a client-generated id cannot be correlated with a server log line
   from the response alone.
3. **`requestBody.required` is absent on six writes** whose body schema has `required` fields:
   `POST /api/roles`, `PATCH /api/roles/{id}`, `PUT /api/roles/{id}/capabilities`,
   `POST /api/role-assignments`, `POST /api/stores/{storeId}/members`,
   `PATCH /api/stores/{storeId}/members/{membershipId}`. OpenAPI then defaults it to `false`,
   so the document says the body may be left out. The CLI always sends one.
4. **`page` / `pageSize` are typed `string`** on every list, while described as integers.
5. **The committed spec was stale.** `api/openapi.json` in this repo was three versions behind
   the live spec (3 operations versus 10). Nothing in the API signals a spec change; the CLI
   needs `make update-spec` plus the coverage tests to notice drift.

## How this was determined

The live spec fetched from `<host>/api/openapi` (public, no auth), compared operation by
operation against the commands registered in `cmd/`. Behaviour of the wrapped endpoints and the
header observations in the issues above were confirmed with authenticated `GET` probes; no
write endpoint was called.
