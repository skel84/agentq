# Define native backend schema and repo layout

## Metadata
- Task ref: `67ba809a`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

The Taskwarrior backend proved the workflow, but it is not a good long-term local model for an LLM-focused planner. We now need a native local backend that preserves the current flow while making tasks, docs, dependencies, sync state, and git metadata first-class.

## Goals

- Define the native local data model.
- Define the repo-local filesystem layout.
- Keep docs as normal files in the repo.
- Keep enough structure for deterministic commands and compact context snapshots.

## Proposed Design

### Local storage

Use a repo-local SQLite database as the canonical state store:

- path: `.agentq/state.db`
- no daemon required
- opened directly by CLI commands

SQLite should own:

- tasks
- plans
- task dependencies
- plan-task links
- sync state
- git metadata snapshots
- generated artifact metadata

Markdown files remain in the repo as human-readable and LLM-readable projections with authored sections.

### Filesystem layout

```text
.agentq/
  state.db
  cache/
  exports/
docs/
  plans/
    index.md
    task-dependency-graph.md
    <plan-slug>.md
  tasks/
    <task-ref>-<slug>.md
```

### Core entities

#### `plans`

- `id`
- `ref`
- `slug`
- `title`
- `status`
- `summary`
- `doc_path`
- `created_at`
- `updated_at`

#### `tasks`

- `id`
- `ref`
- `slug`
- `title`
- `status`
- `exec_state`
- `source_mode` (`local`, `imported`, `published`)
- `provider`
- `remote_uid`
- `remote_key`
- `remote_url`
- `plan_id`
- `doc_path`
- `branch`
- `pr_url`
- `assignee`
- `priority`
- `created_at`
- `updated_at`

#### `task_dependencies`

- `task_id`
- `depends_on_task_id`

#### `task_git_state`

- `task_id`
- `head_commit`
- `commit_count`
- `commit_range`
- `changed_files_json`
- `captured_at`

#### `sync_state`

- `task_id`
- `fingerprint`
- `remote_status`
- `last_pushed_at`
- `last_error`
- `push_flags`

### Identity rules

- `ref` is the stable local task identity shown to users.
- local refs should stay short and human-usable.
- remote IDs are adapter metadata, not primary local identity.
- task docs should use the local ref in their filename.

### Why this shape

- SQLite handles exact dependency and sync queries cleanly.
- docs stay plain markdown, which is better for humans and LLMs.
- the repo remains inspectable without special tooling.
- generated artifacts can be rebuilt deterministically from state.

## Open Questions

- Should `plans` and `tasks` share one generic `items` table, or is the explicit split worth the extra schema?
- Do we want local refs to be short opaque IDs, sortable numeric IDs, or prefixed IDs like `T-001`?
- Should generated artifact metadata live in the DB, or be treated as fully disposable caches?
