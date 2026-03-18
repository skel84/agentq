# Add task dependency graph command

## Metadata
- Task ref: `6`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

Once Taskwarrior dependencies exist, the next useful planning artifact is a compact view of the current open backlog and its dependency edges. A markdown file with Mermaid is a good fit because it is deterministic, versionable, and easy to render on GitHub.

This is useful for keeping coding-agent context clean: instead of reading every task doc to understand ordering, the agent can inspect one generated dependency graph and then open only the relevant task docs.

## Goals

- Generate a markdown file from the current local AgentQ queue.
- Include only open tasks by default.
- Render dependency edges using Mermaid flowchart syntax.
- Keep the command deterministic and filesystem-local.
- Make the output good enough for both humans and downstream agent context.

## Proposed Design

Add a command:

- `agentq graph tasks`

Default behavior:

- read all local AgentQ tasks from Taskwarrior
- keep `status:pending` tasks by default
- resolve Taskwarrior `depends` UUIDs into AgentQ refs and task titles
- write a markdown file such as `docs/plans/task-dependency-graph.md`

Suggested markdown shape:

````md
# Task Dependency Graph

Generated from local AgentQ tasks.

```mermaid
flowchart TD
  T1["1 impact"]
  T2["2 doc lint"]
  T3["3 questions"]
  T4["4 enrich"]
  T5["5 split"]
  T6["6 dependency graph"]

  T1 --> T4
  T2 --> T5
  T4 --> T5
```
````

Implementation notes:

- use short stable node IDs in Mermaid, not raw UUIDs
- include a plain-text legend below the diagram
- sort tasks by local ref for stable output
- optionally support `--include-completed` later, but not in v1

This command should not call an LLM. It is a deterministic projection of local planning state.

## Open Questions

- Should the output file path be fixed or configurable?
- Should tasks with no dependencies still appear as isolated nodes?
- Do we want the graph file to include task status and exec state in node labels?
