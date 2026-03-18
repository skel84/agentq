# Add doc enrich command

## Metadata
- Task ref: `4`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

After deterministic commands have narrowed the scope, there is still a real need for one bounded synthesis step that can turn a sparse draft into a usable planning doc.

That is the role of `doc enrich`, but it only helps if it stays tightly constrained.

## Goals

- Fill missing planning sections without opening a long conversational loop.
- Use a fixed document shape and explicit inputs.
- Keep the output durable by writing directly to the doc.
- Reduce future coding-agent context by compiling planning context into a stable artifact.

## Proposed Design

Add a command:

- `agentq doc enrich <ref>`

Default behavior:

- read the task title
- read the current planning doc
- optionally read one bounded context source such as `impact` output
- ask the model to fill only missing or explicitly requested sections

Guardrails:

- default to specific sections, not whole-document rewrites
- print a diff or patch preview before writing
- keep prompt inputs narrow and reproducible
- avoid automatic repo-wide retrieval

This command should sit after `impact` and before `split`, not replace them.

## Open Questions

- Should enrich write directly by default or require `--apply`?
- How do we preserve hand-edited text when rerunning the command?
- Should the first version support only a small allowlist of sections?
