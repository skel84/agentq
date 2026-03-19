# Design git metadata model for native AgentQ

## Metadata
- Task ref: `8a4139f6`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

One of the advantages of a native backend is that AgentQ can become git-aware by design instead of treating branch and PR fields as ad hoc metadata. Tasks should expose enough commit state that a human or LLM can inspect code changes quickly without reconstructing everything from scratch.

## Goals

- Define the git metadata stored per task.
- Prefer deterministic derivation from git over manual entry.
- Make task inspection faster for humans and LLMs.

## Proposed Design

### Core fields

Per task, capture:

- `branch`
- `base_branch`
- `head_commit`
- `commit_count`
- `commit_range`
- `commit_shas`
- `changed_files`
- `working_tree_dirty`
- `pr_url`

### Derivation model

AgentQ should not ask users to type commit SHAs manually.

Commands should derive metadata by:

1. resolving the task branch
2. finding the merge base with `base_branch`
3. listing commits in the range
4. snapshotting changed files

### Storage shape

Persist the current snapshot in SQLite and project the summary into task docs.

Suggested JSON-friendly structure:

```json
{
  "branch": "native-backend-schema",
  "base_branch": "main",
  "head_commit": "abc1234",
  "commit_count": 3,
  "commit_range": "main..native-backend-schema",
  "commit_shas": ["abc1234", "def5678", "9876fed"],
  "changed_files": ["internal/store/db.go", "docs/tasks/t-001-schema.md"],
  "working_tree_dirty": true
}
```

### Useful commands later

- `agentq git capture <task-ref>`
- `agentq git show <task-ref>`
- `agentq task doc refresh <task-ref>`

### Why this matters

- a coding agent can inspect one task and immediately know what code changed
- a human can review work without reconstructing branch history manually
- generated task docs become better execution summaries

## Open Questions

- Should commit snapshots be captured only on demand, or automatically on `done`, `pr`, and `publish`?
- Do we want to persist full changed-file lists, or cap them and fall back to a command for large diffs?
- Should AgentQ support multiple branches per task, or declare one canonical branch only?
