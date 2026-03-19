# Define task and plan doc formats for native AgentQ

## Metadata
- Task ref: `1890589d`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

The native backend should keep docs as readable repo artifacts, but the docs cannot become the database. We need a clear authored-vs-generated contract so humans and agents can both use them without accidental overwrites.

## Goals

- Define the role of `docs/tasks/` and `docs/plans/`.
- Define deterministic generated sections.
- Keep docs easy to inspect in git.
- Make task and plan docs useful as compact context for LLMs.

## Proposed Design

### `docs/tasks/`

One file per task:

- path: `docs/tasks/<task-ref>-<slug>.md`
- purpose: execution dossier for one unit of work

Suggested structure:

```md
# <Task title>

## Metadata
... generated ...

## Intent
... authored ...

## Notes
... authored ...

## Generated State
... generated ...

## Git Snapshot
... generated ...
```

### `docs/plans/`

Two categories:

- authored plan docs like `docs/plans/native-backend-v2.md`
- generated overviews like `docs/plans/task-dependency-graph.md` and `docs/plans/index.md`

Plan docs should hold:

- context
- goals
- non-goals
- design shape
- open decisions
- linked task refs

### Generated block contract

Use explicit markers:

```md
<!-- agentq:generated:start section=task-state -->
... generated content ...
<!-- agentq:generated:end section=task-state -->
```

Rules:

- AgentQ only rewrites content inside generated blocks.
- Authored sections remain untouched.
- Missing generated blocks can be inserted deterministically.
- Commands should fail loudly if markers are malformed.

### Deterministically generated plan sections

- linked active tasks
- dependency graph embed/link
- latest status summary
- blockers
- recent task activity

### Deterministically generated task sections

- current task status
- dependencies and dependents
- linked plan
- branch and PR
- commit metadata
- changed files snapshot

## Open Questions

- Should plan docs allow multiple generated sections, or one single generated summary block?
- Should task docs include execution logs directly, or only summarize them?
- Do we want `docs/plans/index.md` to be a generated landing page by default?
