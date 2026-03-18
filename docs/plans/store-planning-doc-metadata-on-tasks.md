# Store planning doc metadata on tasks

## Metadata
- Task ref: `1`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

AgentQ already supports local draft tasks in Taskwarrior before a GitHub issue exists. That makes local planning possible, but the task does not yet carry a structured reference to the planning doc that defines the feature.

The missing link is simple: when a draft task is created locally, it should already know which markdown doc belongs to it. That keeps the plan attached to the task from the start instead of relying on annotations or memory.

## Goals

- Store one primary planning doc per task as structured Taskwarrior metadata.
- Make the doc metadata appear automatically when a local draft task is created.
- Keep the planning flow local-first: create task, create doc, publish later when ready.
- Include the doc metadata when a draft task is published to GitHub.

## Non-Goals

- Multiple structured docs per task in v1.
- Parsing GitHub issue bodies back into local doc metadata.
- Turning AgentQ into a general document management system.

## Proposed Design

Add three Taskwarrior UDAs:

- `agentq_doc_path`: repo-relative path to the primary planning doc
- `agentq_doc_type`: freeform doc kind such as `design`
- `agentq_doc_status`: freeform planning state such as `draft`

Extend the local `on-add` hook used by `agentq.github.toml`:

- keep the existing draft defaults (`agentq_mode`, provider, project, milestone)
- add default doc type and doc status from config
- derive `agentq_doc_path` automatically from the task description using a configured `default_doc_dir`

Add a new CLI command:

- `agentq doc init <ref>`

That command should:

- resolve the task by local id, uuid, or tracked uid
- read `agentq_doc_path`
- create the markdown file inside the repo
- seed it with task metadata and planning sections
- refuse to overwrite an existing file unless forced

When a draft task is later published to GitHub, AgentQ should include the planning doc metadata in the initial issue body so the remote issue points back to the local planning artifact.

## Open Questions

- Do we eventually want one secondary doc list in annotations or a dedicated UDA?
- Should `doctor` warn when `agentq_doc_path` exists but the file does not?
- Do we want `agentq publish` to add a repo link to the doc once the file is committed?
