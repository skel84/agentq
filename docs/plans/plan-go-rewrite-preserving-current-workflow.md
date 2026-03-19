# Plan Go rewrite preserving current workflow

## Metadata
- Task ref: `9cabf0e3`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

AgentQ now has enough real surface area to justify a rewrite if portability is the goal. The local-first workflow is no longer hypothetical: draft tasks, planning docs, local execution state, dependency graphs, publish, and sync all exist and have been used against real Taskwarrior state.

The rewrite should not invent a new product. It should preserve the current workflow and replace the Python runtime with a single Go binary where that materially improves portability.

## Goals

- Preserve the existing Taskwarrior-backed workflow and data model.
- Produce a portable Go binary as the primary operator tool.
- Keep local draft planning first-class, including docs and dependency graphs.
- Migrate incrementally instead of replacing everything in one step.
- Use the current Python implementation as the parity oracle.

## Non-Goals

- Reimagining the workflow during the rewrite.
- Building a new local database as part of the migration.
- Eliminating Taskwarrior in the first rewrite pass.

## Proposed Design

The rewrite should proceed in phases:

1. define a compatibility contract for commands, config, UDAs, and generated artifacts
2. scaffold a Go CLI that can coexist with the current Python implementation
3. port the Taskwarrior local planning flow first
4. port remote planner integrations and sync flows second
5. add parity smoke tests and a cutover plan

The Go version should initially preserve:

- the same config file shape
- the same Taskwarrior UDA names
- the same local doc paths and generated markdown shape
- the same command surface where practical

The Python tool should remain in the repo during the migration so it can serve as the reference implementation for parity testing.

## Open Questions

- Should the Go rewrite keep the current Python hook during transition or replace it with a minimal Go helper immediately?
- Should the Go binary ship as `agentq-go` first or take over the `agentq` entrypoint as soon as the local planning flow is ready?
- Is GitHub parity good enough with `gh` subprocesses in v1 of the Go rewrite, or should the Go port remove that dependency immediately?
