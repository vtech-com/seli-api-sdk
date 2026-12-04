---
name: seli-api-sync
description: Developer-side workflow for keeping the `seli` CLI in the `seli-api-sdk` repo in step with the Seli Public API. It refreshes the OpenAPI spec and lets the coverage guards report the drift. It agrees the scope with whoever owns the work, builds the commands through `api-command-builder` and syncs the bundled skill through `seli-api-skill-maintainer`. Then it verifies against a live server, releases, and rolls the build out to the host the agent runs on. Activate ONLY when working inside a `seli-api-sdk` checkout and the trigger is "the API changed". This is a repo gate, NOT a topic trigger. A request to *use* the CLI against Seli data belongs to `seli-api`, even when it names the same commands. Signals include "Seli có public API mới", "sync SDK với API mới", "cập nhật spec", "CLI chưa có endpoint này", "make update-spec", "openapi coverage test fail", "release SDK".
metadata:
  domain: cli
  scope: orchestration
  related-skills: api-command-builder, seli-api-skill-maintainer, golang-pro
compatibility: Needs a `seli-api-sdk` checkout and its Go toolchain. `make update-spec` needs SELI_SPEC_URL or SELI_DEFAULT_API_URL. The verify step also needs a reachable Seli API with a key and a tenant. The rollout step needs access to the host that runs the agent.
---

# seli-api-sync

The SDK wraps the Seli Public API. When the API gains a field, a parameter, or a
whole endpoint, the CLI does not find out by itself, and neither does the agent
that drives the CLI. This skill is the route from "the API changed" to "the
change is in a released build and the agent uses it correctly".

It is an orchestrator. The two steps that do the heavy lifting already have
their own skills, so use those skills rather than repeating them here:

- **`api-command-builder`** wraps endpoints: plan in `docs/plans/`, stop for
  approval, implement.
- **`seli-api-skill-maintainer`** keeps the shipped `skills/seli-api/` true to
  the binary.

Know two things before you start:

- **The repo already checks itself.** Tests in `cmd/` compare the committed
  `api/openapi.json` against the registered commands and flags. Refresh the
  document and the test suite tells you what is missing, so you do not have to
  search for it.
- **The document itself can be wrong.** It is maintained by hand upstream, so it
  drifts from the routes it claims to describe. A separate check, `make
  verify-api`, asks a live server instead. Run it before you believe the
  document.

## Hard invariants

These are non-negotiable. If you cannot satisfy one, stop and ask. Do not invent
a workaround.

- **Never hand-edit `api/openapi.json` to make tests pass.** Everything else is
  measured against it, so editing it to fit the code falsifies the check. It
  changes only through `make update-spec`.
- **Never write the API host into source, tests, docs, or commit messages.** It
  comes from `SELI_SPEC_URL` / `SELI_DEFAULT_API_URL` at build time and from
  `SELI_API_URL` at runtime. Use `<host>` in prose. Never take a default from
  the spec's `servers[0].url`.
- **Never delete or loosen a coverage guard to get green.** That brings back the
  class of bug the guard exists to catch, with the alarm turned off. Leaving
  something unexposed on purpose has a supported form, described in step 3.
- **Commit a spec refresh on its own.** Mixed into a feature commit it cannot
  be reviewed or reverted on its own.
- **A change to CLI behaviour ships with the matching edit to `skills/seli-api/`
  in the same PR.** Nothing in CI compares the two, so drift there is a bug that
  no check reports.

## Ground yourself first

Work from the SDK checkout and run every command below from its root. Do not
assume a path. Confirm you are in the checkout: `git remote -v` shows
`seli-api-sdk`, and `Makefile` and `api/` are present. If there is no checkout
on this machine, ask for one. This skill is no use outside the SDK repo.

Then read these files in the repo rather than trusting this skill's summary of
them:

- `Makefile`: the real definition of `update-spec`, `verify-api`, `check`, and
  the environment variables each one reads. Each target has `##` comment lines
  that explain it.
- `AGENTS.md` / `CLAUDE.md`: the must-read list, where logic may live (`cmd/` is
  glue only, behaviour lives under `internal/`), and the API-host rule.
- `CONTRIBUTING.md`: house rules, branch flow (work goes to `develop`; `main`
  takes only `release/vX.Y.Z`), and the release process.
- `docs/api-coverage-gaps.md`: the running list of what the API offers and the
  CLI does not wrap yet.

If something in this skill disagrees with those files, the files win. They sit
next to the code and change with it; this file does not.

## The loop

### 1. Find out where the change actually lives

`make update-spec` pulls the published document from the configured host. An
endpoint that has merged upstream but is not deployed there is invisible to it.

- **Already on the configured host:** step 2 works normally.
- **Merged upstream but not deployed:** read the real route handlers in the Seli
  backend and write the CLI against them. Do not guess where that checkout lives
  or whether this machine has one. Ask whoever runs the task to point you at it,
  and ask which branch to read, since "merged" can mean several branches.
  Confirm the route layout there rather than relying on a remembered path.

  Say in the PR that the change is written against handlers rather than the
  published spec, and that it reconciles on the first spec refresh after the
  deploy.

Do not judge this from a spec file checked into the backend repo. Such files go
stale in ways that quietly narrow the CLI.

### 2. Refresh the spec and commit that alone

Run `make update-spec`. It fetches the published document and pretty-prints it
so the diff can be reviewed. If it says neither variable is set, ask for the
spec URL. Do not guess one.

Read the diff before anything else. It is the clearest statement you will get of
what changed: new paths, new query parameters, new body fields, changed
required/optional flags, changed enums. Then commit it on its own (for example
`chore(spec): refresh OpenAPI for <upstream change>`).

### 3. Let the tests name the drift, then STOP and agree on scope

Run `make test`. Three guards in `cmd/` compare the refreshed document against
the CLI:

| Guard | Catches | Exemption list |
|---|---|---|
| `openapi_path_coverage_test.go` | an operation with no command | `intentionallyUnwrapped` (the wrapped ones are `implementedOps`) |
| `openapi_coverage_test.go` | a query parameter with no flag | `queryParamAliases`, `intentionallyUnexposed` |
| `openapi_body_coverage_test.go` | a request-body field with no flag and no `--from-json` path | `bodyFieldAliasMap`, `intentionallyUnexposedBodyFields` |

What comes back is an **inventory of drift, not a work order**. A spec refresh
often surfaces more than the change you came for: a parameter added months ago
on an endpoint nobody asked about, or a field on a resource this team does not
use yet. Wrapping all of it without asking turns a small sync into a PR nobody
can review, and commits the team to supporting features it never chose.

**STOP here.** Before writing any command code, show the inventory to whoever
owns this work and get a decision. For example:

> The spec refresh surfaced N gaps. `<the thing we came for>` is clearly in
> scope. Also newly visible: `<gap>`, `<gap>`. My read is that A and B are cheap
> and belong in this PR, C is a separate command family and should be its own
> plan, and D looks deliberate and should be recorded as such. How do you want
> to split it?

Bring a recommendation, not only a list. You have read the diff and they may
not have. The split is still theirs to make. Each gap goes to one of three
places:

- **This work:** it is what the work is for, or it is one flag on a command that
  already exists.
- **`docs/api-coverage-gaps.md`:** real and wanted, but not now. Recording it
  means nobody has to rediscover it next quarter.
- **A guard exemption:** deliberately not exposed. Each list in the table takes
  an entry **with a written reason**. The reason is what tells the next person
  this was a decision rather than an oversight.

Write the agreed split into the PR description. Months later, that paragraph is
the only answer to "why does the CLI not expose this?".

### 4. Wire it up through `api-command-builder`

Hand each in-scope gap to the `api-command-builder` skill. It writes a numbered
plan in `docs/plans/`, stops for approval, implements, and keeps the plan's
tracking table current. Do not hand-wire endpoints outside that flow. When a
gap moves from `intentionallyUnwrapped` to `implementedOps`, the query and body
guards start checking its flags, so expect new failures to appear at that
point.

Two habits this repo learned the hard way apply on top of that skill's
conventions:

- **Put the truth where the agent will read it.** The CLI's main consumer is an
  LLM agent reading stdout. Totals, the tenant in effect, deletion state, and
  "this result is partial" must appear in the JSON document on stdout. A fact
  that lives only in an exit code or on stderr gets reported wrongly. For every
  new field, ask: if this matters, does it show up where the reader is looking?
- **A new error code needs a handled meaning.** Errors are rendered from the
  catalog in `internal/api/error_catalog.go`, and their exit codes come from
  `internal/api/errors.go`. An unexplained code invites the agent to invent a
  cause and a destructive workaround. Give a new code a concrete next action.
  Write a meaning by hand only when the server's own message is too generic to
  act on; otherwise you create a second source of truth that will drift.

### 5. Sync the shipped skill through `seli-api-skill-maintainer`

Once the commands work, run the `seli-api-skill-maintainer` skill in the same
PR. It rebuilds the ground truth from a fresh binary, audits
`skills/seli-api/` (frontmatter, body, references, evals), and rewrites
`skills/seli-api/.sync.json`. Every new command group changes the frontmatter
description.

### 6. Verify against something that cannot lie

- `make check` (lint and tests) proves the CLI matches the document. CI's lint
  is stricter than a local build, so run it locally rather than relying on
  `make build`.
- `make verify-api` proves the document, and the help pages, match a running
  server. It is read-only (GET only) and needs `SELI_API_URL`, `SELI_API_KEY`,
  and `SELI_TENANT`; the Makefile comment is the authority on these. Its most
  valuable output is fields the server returns that the spec never declared,
  because a field the CLI never prints is one its caller cannot know exists.
  The API key belongs to the person: let them export it in their own shell, and
  never ask for it in chat or print it.

Findings from that second check are drift too, so **STOP again** and treat them
as in step 3: report them, recommend a split, and let the owner decide. This is
the gate most often skipped, because the work feels nearly done by then. These
findings are also the ones most likely to belong upstream. A field the server
returns that the published spec never mentions is a bug in the spec. The useful
move is to tell the API team, not to wrap it by hand.

### 7. Ship it

Add a `CHANGELOG.md` `[Unreleased]` entry, open the PR into `develop`, get CI
green, and merge. A release is a `release/vX.Y.Z` branch cut from `develop` and
merged into `main`. `release-on-merge.yml` tags it and publishes through
`release.yml`: GitHub Release assets, the `.deb`, and the Homebrew cask. Check
`CONTRIBUTING.md` § Release Process for the current mechanics (branch naming,
merge style, the back-merge into `develop`). Never push a tag by hand.

### 8. Hand it to the agent

A released build is not the same as the agent using it. Ask where the agent
runs. The SDK repo is public and deliberately names no internal host, so do not
look for the answer there.

**Find out how the binary got onto that host before you try to upgrade it.**
Each install path needs its own upgrade. The wrong one can look as if it worked:

- **`scripts/install.sh`** (the Linux VPS path, installed directly on the host):
  run the same command again. It replaces the binary in place. If the first
  install set `SELI_BIN_DIR`, set it again, or the new binary lands in
  `/usr/local/bin` and the old one may still come first on `PATH`.
- **`.deb`**: install the newer package the same way. There is no APT
  repository, so `apt upgrade` will not find it.
- **Homebrew cask (macOS)**: `brew update`, then `brew upgrade --cask seli`. If
  it reports no update, the tap metadata is stale; refresh it first.
- **Baked into a container image**: there is nothing to upgrade in place. Change
  the version in the image definition, rebuild, and recreate the container. A
  binary installed into the running container disappears at the next rebuild.

Then update the skill through whatever installed *it*. Published installs use
`npx skills add vtech-com/seli-api-sdk --skill seli-api`. Check which path is in
place before pushing a new copy, so you do not end up with two copies competing.
An install written to the host filesystem is invisible to an agent running
inside a container, and nothing reports the failure: the old skill just keeps
being used.

Confirm the versions where the agent actually runs (`seli version`, run as the
agent's user, in the agent's environment), not on your laptop.

Then do the step most often skipped, which matters most: **have a real
conversation with the agent that exercises the change.** The CLI behaving
correctly in your hands proves the tool works. It does not prove the agent reads
what the tool now says. Ask a person who uses the agent to try the new path and
report what they got back.

## Done means

Guards green · `verify-api` shows nothing undeclared (or each finding has an
agreed home) · `skills/seli-api/` matches the binary · changelog and release out
· the host upgraded · someone has seen the agent handle the new capability
correctly in a real exchange.

Anything short of the last two is "merged", not "done". Say which one you mean.

## Traps worth naming

- **Spec sync is not code generation.** Nothing in the repo generates Go from
  the document; the client and its types are written by hand. Refreshing the
  spec only changes what the CLI is measured against.
- **Green tests after a spec refresh are not always good news.** If you expected
  a new endpoint and nothing failed, it is probably not deployed on the
  configured host yet. Go back to step 1.
- **The spec can point somewhere wrong.** Its `servers[0].url` can name a host
  that does not resolve. The refresh must never turn it into a default.
- **A rollout that does not survive a rebuild is not a rollout.** On a host
  where the agent runs from an image, anything installed into the running
  container disappears at the next rebuild without warning.
- **The gaps document is shared memory.** When you close a gap it lists, or find
  a new one, edit it in the same PR. People read it before asking "can the CLI
  do X yet", and a stale answer costs someone a day.

## What this skill does NOT do

- **Run Seli operations.** Looking up members, issuing delivery labels, and the
  like belong to `seli-api`. This skill only changes the tool that skill uses.
- **Change the backend.** If the API is missing an endpoint or its spec is
  wrong, the fix belongs upstream. Raise it; do not compensate in the CLI.
- **Generate code from the spec.** See the first trap above.
- **Decide scope.** Steps 3 and 6 hand that back to the owner, with a
  recommendation attached.
