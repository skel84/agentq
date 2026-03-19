# Port Taskwarrior local planning flow to Go

## Metadata
- Task ref: `0f978042`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

The local planning flow is the most mature and least risky part of AgentQ. It is also the part that most directly benefits from a portable single binary.

That makes it the right first functional slice to port.

## Goals

- Port local draft task handling to Go.
- Preserve Taskwarrior field semantics and stable local refs.
- Preserve local planning commands and generated docs.
- Keep the Python version available as a behavior oracle during the port.

## Proposed Design

Port these pieces first:

- config loading
- Taskwarrior export/modify/add wrapper
- draft task ref resolution
- `list`
- `start`, `block`, `done`
- `doc init`
- `graph tasks`

This stage should keep using Taskwarrior as the source of local truth and should not introduce SQLite.

Acceptance for this stage:

- a draft can be created via Taskwarrior and seen by the Go CLI
- the Go CLI can start and complete the draft locally
- the Go CLI can scaffold docs and dependency graphs identically enough for practical parity

## Open Questions

- Should the Go port own local-ref backfilling automatically on read, just like Python does now?
- Do we keep the existing Python hook unchanged during this stage?
- Which local commands are essential before remote sync work starts?
