# Add planning split command

## Metadata
- Task ref: `5`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

Once a planning doc is good enough, the next step is to break it into executable work. Doing that manually is slow, but doing it automatically in the remote planner too early creates noise.

The split step should stay local-first and create draft tasks, not remote issue spam.

## Goals

- Turn one planning doc into a small set of local draft tasks.
- Preserve focus by keeping the generated tasks concrete and implementation-shaped.
- Keep the output local until the plan is reviewed and ready.
- Make the parent-child relationship obvious in the task titles or metadata.

## Proposed Design

Add a command:

- `agentq split <ref>`

Behavior:

- read the task title and planning doc
- ask the model for 3-7 concrete child tasks
- create local draft Taskwarrior tasks for each result
- scaffold docs only when needed, not by default for every child
- annotate each child with the parent ref

The command should bias toward implementation slices that can be completed independently, not organizational buckets like "backend work" or "frontend work."

## Open Questions

- Should child tasks inherit the same doc type/status as the parent?
- When should split create child docs automatically versus plain tasks?
- Do we want a parent-ref UDA for local draft hierarchies?
