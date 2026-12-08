# Access control: roles, grants, store postings

Read this before changing what someone may do in a tenant, and when answering "what can this
person do". Do not load it for order, delivery, or member-profile reads. Leaf help gives the
flags; this file gives the model they act on.

## The model

- A **capability** is a permission key (`seli capabilities list`). Some take a `recordRange`
  (`all` or `assigned`): required when the catalog's `supportsRecordRange` is true. On a key
  without a range, `all` is ignored and `assigned` is a 400.
- A **role** is a named set of capabilities in one tenant. Its `status` can be `inactive`; an
  inactive role keeps its grants, but do not report them as in force.
- A **role assignment** (grant) gives one role to one membership, either tenant-wide (`storeId`
  null) or at one store. The membership is the member's `id` from `members list`, not `userId`.
- A **store posting** says a member works at a store. `stores members add` creates the posting
  and its store grants in one transaction: if the member already holds one of the roles there
  (409) nothing is kept. A role carrying `iam:admin` cannot be pinned to a store (400). A posting
  can be `active` or `suspended`.

`seli members permissions <id|me>` is the read that answers "what can this person do, and
where": `tenantWide` grants and `byStore` groups. Use it before and after an access change.
Grant ids for revoking come from there or from the create response.

## Changes that remove access

| Intent | Command | What it removes |
|---|---|---|
| Change a role's permissions | `roles set-capabilities` | Every capability not in the document, for every holder of the role |
| Take one role away | `role-assignments delete` | That grant only; the posting and other grants stay |
| Take someone off a store | `stores members remove` | The posting and every grant pinned to that store; tenant-wide grants stay |
| Stop access but keep the setup | `stores members update --status suspended` | Nothing; reactivating restores it |

The first three refuse to run without `--yes`. Pass it only when the user asked for that removal
in those terms. "Pause", "temporarily", or "until they come back" means suspend, not remove.

`roles set-capabilities` is a replacement. To add or drop one capability: `roles get`, edit the
`capabilities` array, send the whole array back. Sending only the new entry silently strips the
rest; sending `[]` clears the role.

## Who may make the change

Writes need a write-enabled key. Role authoring (`roles create`, `update`, `set-capabilities`)
needs the tenant owner; `iam:admin` is not enough. Grants and store postings accept the owner or
an `iam:admin`, but an `iam:admin` who is not the owner may not change an owner's access. Any of
these refusals is a 403 (exit 3): report it, do not look for another route.

## Ids and not-found

Every id here is a UUID; a malformed one exits 5 (`INVALID_ID`) before sending. An unknown id,
another tenant's id, and an already removed grant or posting all return the same 404 — a repeat
delete answers 404, which is not proof the first one failed. Read `members permissions` to see
the current state.
