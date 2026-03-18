# Add planning doc lint command

## Metadata
- Task ref: `2`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

Planning docs are only useful if they are complete enough to guide implementation. Right now the workflow can create docs, but nothing checks whether they are actually ready.

A doc lint command is the deterministic gate that keeps the planning phase disciplined.

## Goals

- Fail fast when a planning doc is missing required sections.
- Keep the checks structural and deterministic.
- Give machine-readable output so the command can be reused by other AgentQ flows later.
- Encourage small, focused docs instead of long freeform planning notes.

## Proposed Design

Add a command:

- `agentq doc lint <ref>`

Version one should validate:

- the task exists and has `agentq_doc_path`
- the doc file exists
- required headings are present:
  - `## Context`
  - `## Goals`
  - `## Proposed Design`
  - `## Open Questions`
- required sections are not empty placeholders

The command should exit non-zero on failure and optionally support:

- `--json` for machine-readable results
- `--strict` to require extra sections later, such as rollout or test strategy

This should stay deterministic. No model is needed for the first cut.

## Open Questions

- Should lint check for unresolved placeholders like `TBD` or only missing sections?
- Should `doc lint` become a prerequisite for `publish`?
- Do we want a default severity split between warnings and errors?
