# Add planning questions command

## Metadata
- Task ref: `3`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

One of the hardest parts of planning is that the real unknowns are often scattered across the doc instead of being captured as explicit decisions.

A `questions` command would make the planning artifact more actionable by extracting the unresolved parts into a clear queue.

## Goals

- Surface unresolved questions and assumptions from the current planning doc.
- Keep the output bounded and easy to review.
- Avoid turning this into a freeform chat loop.
- Store the result back into durable task/doc state.

## Proposed Design

Add a command:

- `agentq plan questions <ref>`

Behavior:

- read the task title and planning doc
- ask the model to extract:
  - open questions
  - assumptions
  - decisions that still need validation
- write the result into the `## Open Questions` section
- optionally add a short summary annotation on the task

Important constraint:

- this should work on the existing doc only
- it should not pull in arbitrary extra repo context by default

That keeps the command useful as a bounded synthesis step instead of a new planning conversation.

## Open Questions

- Should the command overwrite `## Open Questions` or append a generated subsection?
- Do assumptions belong in their own section instead of being merged with questions?
- Should repeated runs try to preserve manually written bullets?
