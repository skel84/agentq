# Add planning impact command

## Metadata
- Task ref: `1`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

If the goal is to keep coding-agent context clean, the first thing the planning workflow needs is a deterministic way to answer "what parts of the repo does this task probably touch?" without dumping the whole repo into the model.

An `impact` command should be the bridge between a local planning doc and a bounded implementation context pack.

## Goals

- Produce a small, reviewable list of likely files, modules, and tests affected by a task.
- Prefer deterministic repo inspection before any LLM synthesis.
- Write the result into the planning doc so later commands can reuse it instead of rescanning.
- Be useful even before a task is published remotely.

## Proposed Design

Add a command:

- `agentq impact <ref>`

Initial behavior:

- read the task title and planning doc
- extract stable keywords from the title and headings
- use deterministic repo search (`rg`, `git ls-files`) to find matching files, tests, and docs
- group results into:
  - likely code paths
  - likely tests
  - related docs
- write or refresh a `## Likely Impact` section in the planning doc

The first version should stay deterministic. If we later add an LLM assist, it should rank or summarize the already-found candidates, not replace the search step.

## Open Questions

- Should `impact` update the doc in place by default, or print a preview unless `--write` is passed?
- Should the command also store a short impact summary on the Taskwarrior task as an annotation?
- How aggressive should the keyword extraction be before it starts producing noisy matches?
