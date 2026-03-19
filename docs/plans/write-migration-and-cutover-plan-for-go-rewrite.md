# Write migration and cutover plan for Go rewrite

## Metadata
- Task ref: `0cb098fe`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

Even if the Go port reaches parity, operators still need a safe path from the Python implementation to the Go binary. That path needs to be explicit so cutover does not disrupt the existing Taskwarrior-backed queue.

## Goals

- Define how Python and Go coexist during migration.
- Define when the Go binary becomes the default entrypoint.
- Document rollback steps if parity gaps are found.
- Keep the cutover boring.

## Proposed Design

### Current state

Today the repo has:

- Python as the reference implementation
- Go parity for the local planning flow and GitHub sync flow
- a parity smoke test that compares Python and Go `list`, `graph tasks`, and `doc init`
- `make build` and `make dist` for local and cross-platform binaries
- `native import taskwarrior` for one-way shadow state generation

That means cutover no longer needs to be blocked on basic portability. It should be blocked only on operator trust and rollback readiness.

### Cutover phases

#### Phase 1: shadow mode stays default

- keep using the Taskwarrior-backed workflow as the only mutable production path
- require `go test ./...`, `make smoke`, and `make build` to stay green
- keep generating native shadow docs with `native import taskwarrior`
- use the Python CLI as the reference when parity questions come up

#### Phase 2: Go becomes the default local operator binary

- switch README examples from Python-first to Go-first for local planning commands
- recommend `bin/agentq` or a release artifact from `make dist`
- keep Python available in the repo as the rollback path
- continue treating remote sync parity as a release gate for planner-specific commands

#### Phase 3: Python becomes fallback only

- only after at least a week of real use with the Go binary
- only after local planning and GitHub sync issues stop requiring Python recovery
- only after the rollback path is documented and tested

### Release gate checklist

The first Go-first cut should require all of these:

- `go test ./...`
- `make smoke`
- `make build`
- `make dist`
- successful `native import taskwarrior` against a live queue
- no known local-planning parity gaps for `list`, `graph tasks`, `doc init`, `start`, `block`, `pr`, `done`, and `doctor`

Remote sync can stay planner-scoped:

- GitHub must preserve `publish`, `sync pull`, and `sync push`
- Linear can remain deferred until after the first Go-first local release

### Rollout procedure

1. cut a Go build from `make dist`
2. use the Go binary for local planning commands only
3. keep Python available for comparison and recovery
4. run `native import taskwarrior` after major planning sessions to confirm shadow-state stability
5. expand Go usage to GitHub sync once no local-planning regressions appear

### Rollback procedure

Rollback should be intentionally boring:

1. stop using the Go binary
2. return to `PYTHONPATH=src python3 -m agentq ...`
3. keep the Taskwarrior queue as the only mutable state during recovery
4. treat native shadow docs and `.agentq/state.db` as disposable projections, not authoritative state
5. capture the parity gap before resuming Go-first use

### Documentation flip

The README should become Go-first when:

- the parity smoke test remains stable
- `make build` and `make dist` are part of the normal workflow
- the team can use the Go binary for a week without needing Python for local recovery

Until then, Python should remain documented as the reference path even if Go is preferred experimentally

## Open Questions

- Do we want a dedicated install location for release binaries, or is `bin/agentq` enough during transition?
- How much GitHub remote confidence is enough before `publish` and `sync` examples become Go-first in the README?
- When Linear parity lands, do we keep one combined cutover policy or one per planner plugin?
