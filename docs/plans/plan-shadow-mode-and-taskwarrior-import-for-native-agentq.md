# Plan shadow mode and Taskwarrior import for native AgentQ

## Metadata
- Task ref: `05fca1cf`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

The current Taskwarrior-backed AgentQ workflow is the live planning system. The native backend should not replace it abruptly. We need a shadow-mode period where the new backend can prove parity without becoming the only source of truth too early.

## Goals

- Keep the Taskwarrior workflow usable while the native backend is built.
- Define an import path from Taskwarrior into native AgentQ state.
- Define a safe cutover strategy.

## Proposed Design

### Transition phases

#### Phase 1: planning in Taskwarrior, native backend in design only

- current state today
- no dual-write yet

#### Phase 2: import + shadow read

- import Taskwarrior tasks into native AgentQ state
- generate native task and plan docs from imported state
- compare `list`, `graph`, and doc outputs against the current workflow
- Taskwarrior remains the only mutable source

#### Phase 3: dual-read, selective native commands

- use native backend for read-heavy commands first
- keep state mutations flowing through the Taskwarrior-backed workflow
- keep parity checks in place

#### Phase 4: controlled cutover

- select one repo/project
- run planning in native AgentQ for a week
- keep Taskwarrior import available as rollback

### Import contract

Import should preserve:

- local ref
- title
- status
- exec state
- dependency edges
- planning doc path
- milestone
- provider and remote keys
- PR metadata

Import should not try to preserve every Taskwarrior-specific concept.

### Success criteria for cutover

- no lost tasks
- no dependency mismatches
- generated docs remain stable and useful
- remote publish/sync behavior matches current expectations
- a week of real use without needing Taskwarrior for recovery

## Open Questions

- Should import be one-way only, or do we want temporary export back to Taskwarrior during migration?
- What is the rollback path if native docs diverge from the imported Taskwarrior state?
- When we cut over, do we keep a read-only Taskwarrior export path for archival compatibility?
