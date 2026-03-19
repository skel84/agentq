# Native Backend V2

## Metadata
- Plan ref: `native-backend-v2`
- Status: `draft`

## Context

AgentQ was validated using Taskwarrior as the live local backend, but the useful product shape is now clearer than the Taskwarrior integration itself.

The native backend should preserve the current local-first workflow while making the local model repo-native, deterministic, and easier for coding agents to inspect without carrying around terminal-oriented Taskwarrior semantics.

## Goals

- keep Taskwarrior-backed AgentQ as the live planning system during transition
- establish a repo-local native state store under `.agentq/`
- make `docs/tasks/` and `docs/plans/` first-class artifacts
- preserve explicit command-driven workflows instead of chat-driven hidden state

## Non-Goals

- replacing the live Taskwarrior workflow immediately
- building a background daemon before the local model is stable
- turning AgentQ into a generic autonomous project manager

## Proposed Design

The native backend will grow in slices:

1. store bootstrap and schema
2. native task/plan doc generation
3. git metadata capture
4. shadow-mode import from Taskwarrior
5. controlled cutover after parity is proven

The native store is the canonical source of local state. Markdown docs remain readable projections with authored sections and generated sections kept separate by explicit markers.

## Open Questions

- what should the first cutover repo/project be once shadow mode exists?
- should native refs stay human-authored, or be generated automatically for most tasks?
- how much remote sync behavior should be shared between the Taskwarrior and native paths during transition?

## Generated Summary
<!-- agentq:generated:start section=plan-summary -->
No generated summary yet.
<!-- agentq:generated:end section=plan-summary -->

## Linked Tasks
<!-- agentq:generated:start section=linked-tasks -->
No linked tasks yet.
<!-- agentq:generated:end section=linked-tasks -->
