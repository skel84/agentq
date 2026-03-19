# Define Go rewrite compatibility contract

## Metadata
- Task ref: `3657a5e3`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

The rewrite only stays focused if the new implementation is judged against a concrete behavior contract. Without that, a Go port will drift into redesign instead of portability work.

## Goals

- Define the minimum behavior the Go implementation must preserve.
- Separate required parity from deferred improvements.
- Make the rewrite testable with golden fixtures and smoke tests.
- Keep the contract small enough to finish.

## Proposed Design

Define a compatibility matrix covering:

- config loading
- Taskwarrior UDA usage
- local refs and draft lifecycle
- `doc init`
- `graph tasks`
- `publish`
- `sync pull`
- `sync push`

For each command, capture:

- required inputs
- expected side effects
- output files or task field mutations
- known non-goals for the first Go version

The current Python implementation should generate the first golden fixtures. The Go port should then be checked against those fixtures before cutover.

## Open Questions

- Which commands are required for the first portable release: only local planning commands, or remote sync too?
- Should the contract freeze the exact CLI text output, or only the state transitions and file contents?
- How much backward compatibility do we want for transitional flags and config aliases?
