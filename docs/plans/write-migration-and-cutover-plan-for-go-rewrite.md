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

The migration plan should cover:

- dual-running Python and Go against the same local Taskwarrior store in test mode
- a parity checklist for local planning commands
- a separate parity checklist for remote sync commands
- when to flip documentation and install guidance to Go first
- how to roll back to Python if a release causes local-state issues

The cutover should happen in two steps:

1. local planning commands become Go-first
2. remote planner commands become Go-first after parity is proven

## Open Questions

- Do we want an environment flag that selects Python vs Go during transition?
- When should the repo stop shipping the Python entrypoint by default?
- Which failures should block cutover entirely versus remain known limitations?
