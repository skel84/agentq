# Write AgentQ differentiation memo

## Metadata
- Task ref: `27db1e95`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

AgentQ started as a Taskwarrior-backed planner/sync tool, but the useful parts are now clearer:

- local draft tasks
- task-linked docs
- dependency graphs
- deterministic command outputs
- remote planner sync as an adapter, not the main product

This puts AgentQ close to the same broad category as agent-oriented task managers like Task Master, so the product thesis needs to stay explicit before the native backend grows.

## Goals

- Define what AgentQ is, in one sentence.
- Define which product directions keep AgentQ distinct.
- Define which tempting directions would collapse AgentQ into a generic autonomous agent manager.
- Give the native backend work a stable product boundary.

## Proposed Design

### Product thesis

AgentQ is a repo-local planning and execution memory system for coding agents, with deterministic commands, task-linked docs, and optional remote planner sync.

### What stays in scope

- repo-local task state
- repo-local planning docs in `docs/plans/`
- repo-local task docs in `docs/tasks/`
- deterministic artifact generation
- dependency-aware planning and execution
- git-aware task inspection
- remote planner adapters for import, publish, and push-back

### What stays out of scope

- generic autonomous project management
- freeform chat as the primary interface
- PRD-to-roadmap automation as the core product
- full agent orchestration as the central story
- long-running background services unless they are strictly required later

### Design principles

1. Local state first. The repo is the working set.
2. Deterministic commands over conversational state.
3. Generated docs summarize state; they do not become another hidden database.
4. Human-authored and generated sections are separated explicitly.
5. Remote systems are adapters. They should not shape the local core model.

### Practical differentiation

AgentQ should feel like:

- `git` for agent planning state
- `task` for local execution flow
- docs and graphs that compress context for humans and LLMs

It should not feel like:

- an autopilot PM
- a workflow engine that happens to touch code
- an LLM shell with persistent chatter

## Open Questions

- Should AgentQ ever own autonomous execution loops, or should it stay a deterministic tool invoked by agents?
- How far should remote planner parity go before it starts distorting the local-first product?
- Do we want a hard rule that every high-level plan must map to explicit task docs before publish?
