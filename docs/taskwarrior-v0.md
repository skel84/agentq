# AgentQ v0: Taskwarrior-Only Design

This is the smallest version that is likely to be useful without adding a local SQLite store.

## Goal

Keep the remote planner as the strategic source of truth and use Taskwarrior as the local execution surface.

For v0:

- support GitHub and Linear
- support one machine and one human operator
- support explicit sync commands, not background sync
- push only a tiny set of agent events back upstream

This version is intentionally not a general integration platform.

## Boundaries

GitHub owns:

- issue title
- issue body
- issue open/closed state
- GitHub-side labels used for planning state
- assignee and milestone
- canonical URL and issue number

Taskwarrior owns:

- local execution state
- active agent ID
- branch name
- PR URL
- blocker reason
- local notes

AgentQ owns:

- mapping GitHub issues into Taskwarrior tasks
- computing a remote fingerprint
- reconciling remote-owned fields on pull
- pushing explicit local events on `sync push`

## Why No SQLite Yet

Taskwarrior can already store the integration metadata needed for a personal v0:

- remote identifiers via UDAs
- remote change detection via a fingerprint UDA
- local execution metadata via UDAs
- task listing/filtering via reports and tags

What you lose without SQLite:

- durable outbox and retries beyond "leave the task dirty"
- incremental cursors
- multi-machine leases
- rich conflict journaling

That is acceptable for a GitHub-first, single-user CLI.

## Exact UDA Set

Use flat UDA names for v0 because they are easier to define and use in Taskwarrior reports and filters.
The Taskwarrior docs recommend namespaced UDA keys in task data; this v0 uses `agentq_*` as a pragmatic legacy-style naming scheme.

Remote metadata:

- `agentq_uid` string
  - stable internal ID
  - example: `github:owner/repo#123`
- `agentq_provider` string
  - allowed values: `github,linear`
- `agentq_remote_key` string
  - example: `owner/repo#123`
- `agentq_remote_url` string
- `agentq_remote_status` string
  - allowed values: `ready,active,blocked,done,canceled`
- `agentq_remote_updated` date
- `agentq_fingerprint` string
  - SHA-256 of the remote strategic fields
- `agentq_milestone` string
  - GitHub milestone title, or Linear cycle/project grouping for v0
- `agentq_doc_path` string
  - repo-relative planning doc path, for example `docs/plans/task-doc-metadata.md`
- `agentq_doc_type` string
  - planning doc kind, for example `design`
- `agentq_doc_status` string
  - planning doc state, for example `draft`
- `agentq_mode` string
  - `tracked` for synced remote items, `draft` for local planning items

Local execution metadata:

- `agentq_exec_state` string
  - allowed values: `queued,active,blocked,done`
- `agentq_agent_id` string
- `agentq_branch` string
- `agentq_pr_url` string
- `agentq_block_reason` string

Sync bookkeeping:

- `agentq_push_flags` string
  - comma-separated pending events
  - example: `start,pr`
- `agentq_last_pushed` date
- `agentq_last_error` string

Use native Taskwarrior fields instead of inventing duplicates:

- `description` for the remote title
- `project` for the repo slug, for example `agentq` or `api`
- `start` for started timestamp
- `entry`, `modified`, `end` from Taskwarrior itself
- annotations for local notes
- tags such as `+agentq` and `+github`

For local planning, add tasks directly in Taskwarrior with `+agentq` and let an `on-add` hook prefill draft metadata like `agentq_mode`, provider, local project, an optional default milestone, and doc UDAs such as `agentq_doc_path`.

## Task Shape

One GitHub issue becomes one Taskwarrior task.

Suggested mapping:

- `description` = GitHub issue title
- `project` = repo name
- tags = `+agentq +github`
- priority = optional later
- body is not mirrored locally in v0

Not mirroring the full body is deliberate. It keeps local state small and avoids turning Taskwarrior into a second issue database. When needed, `agentq show <uid>` can call `gh issue view`.

## GitHub Status Mapping

Keep this label-based and explicit for v0.

GitHub to local:

- open + `agent-ready` -> `ready`
- open + `agent-active` -> `active`
- open + `agent-blocked` -> `blocked`
- open with none of those labels -> `ready`
- closed -> `done`

Local to GitHub on push:

- `start` event -> add `agent-active`, remove `agent-ready` and `agent-blocked`
- `block` event -> add `agent-blocked`, remove `agent-active`
- `done` event -> close issue
- `pr` event -> comment with PR URL

Avoid mutating GitHub Projects in v0.

## Minimal Command Set

This is enough:

- `agentq sync pull`
- `agentq list`
- `agentq start <uid> --agent <id>`
- `agentq block <uid> --reason <text>`
- `agentq pr <uid> --url <url>`
- `agentq done <uid>`
- `agentq sync push`
- `agentq doctor`

Do not build `pick`, `claim`, `branch`, or webhook sync yet.

For planning-heavy local work, add one more command:

- `agentq doc init <ref>`

This scaffolds the markdown file named by `agentq_doc_path` without creating or mutating a remote issue.

## Pull Algorithm

`agentq sync pull`:

1. Fetch the filtered GitHub issue set with `gh issue list`.
2. Normalize each issue into a remote record:
   - `uid`
   - `title`
   - `url`
   - normalized remote status
   - `updated_at`
   - `fingerprint`
3. Export all local `+agentq` tasks from Taskwarrior.
4. Match by `agentq_uid`.
5. For a missing local task:
   - create a new pending task
   - set all remote UDAs
   - set `agentq_exec_state=queued`
6. For an existing local task:
   - overwrite remote-owned fields
   - preserve local execution fields
   - if remote is now `done` and local task is not complete, complete it locally and annotate `Closed upstream`
7. For a local task missing from the remote query:
   - leave it alone if already completed
   - otherwise annotate `Out of sync scope` and surface it in `doctor`

Remote-owned fields always win on pull.

## Push Algorithm

`agentq sync push` scans all `+agentq` tasks and looks for non-empty `agentq_push_flags`.

For each dirty task:

1. Parse `agentq_push_flags` as a set.
2. Apply GitHub operations in this order:
   - `start`
   - `block`
   - `pr`
   - `done`
3. If all operations succeed:
   - clear `agentq_push_flags`
   - clear `agentq_last_error`
   - set `agentq_last_pushed`
4. If any operation fails:
   - leave `agentq_push_flags` untouched
   - store the error message in `agentq_last_error`

This is the no-SQLite replacement for an outbox.

## Local Command Semantics

`agentq start <uid> --agent <id>`:

- set `start` if missing
- set `agentq_exec_state=active`
- set `agentq_agent_id`
- add `start` to `agentq_push_flags`

`agentq block <uid> --reason <text>`:

- set `agentq_exec_state=blocked`
- set `agentq_block_reason`
- add an annotation with the reason
- add `block` to `agentq_push_flags`

`agentq pr <uid> --url <url>`:

- set `agentq_pr_url`
- add `pr` to `agentq_push_flags`

`agentq done <uid>`:

- complete the local task in Taskwarrior
- set `agentq_exec_state=done`
- add `done` to `agentq_push_flags`

If you need stronger guarantees, this is where SQLite starts to become justified.

## Idempotency Rules

Without SQLite, keep the rules boring:

- `start` and `block` are label transitions and should be safe to retry
- `pr` should be idempotent by checking whether the exact PR URL is already present in recent comments when feasible
- `done` should treat an already-closed issue as success
- pull should be full-scan and deterministic

The fingerprint should cover remote-owned strategic fields only:

- title
- normalized remote status
- labels relevant to status
- assignee
- milestone
- URL

Do not include local execution fields in the fingerprint.

## Hooks

Hooks are optional for v0. Do not perform remote API calls inside hooks.

If you add one hook, make it a cheap local guard:

- `on-modify` can reject direct edits to `agentq_remote_*` and `agentq_fingerprint`

That protects against accidental local corruption without turning hooks into a sync engine.

## Doctor Checks

`agentq doctor` should report:

- tasks missing required UDAs
- dirty tasks with old `agentq_last_error`
- completed local tasks whose GitHub issues are still open
- open local tasks whose GitHub issues are closed
- duplicate `agentq_uid` values
- invalid `agentq_push_flags`

## Sample `gh` Calls

Pull:

```bash
gh issue list \
  --repo owner/repo \
  --limit 200 \
  --state all \
  --json number,title,url,state,updatedAt,labels,assignees,milestone
```

Push status labels:

```bash
gh issue edit 123 \
  --repo owner/repo \
  --add-label agent-active \
  --remove-label agent-ready \
  --remove-label agent-blocked
```

Push PR URL:

```bash
gh issue comment 123 \
  --repo owner/repo \
  --body "PR opened: https://github.com/owner/repo/pull/456"
```

Close:

```bash
gh issue close 123 \
  --repo owner/repo \
  --comment "Completed locally and pushed by AgentQ."
```

## When To Add SQLite

Add SQLite only when one of these becomes painful:

- you want webhook-driven sync
- you need durable retries beyond a dirty flag on the task
- you need multiple providers
- you need multiple machines or multiple agents claiming work
- you need more than one pending outbound note or event payload per task

Until then, Taskwarrior is enough.

## References

- Taskwarrior 3rd-party guidelines: https://taskwarrior.org/docs/3rd-party/
- Taskwarrior hooks docs: https://taskwarrior.org/docs/hooks/
- Taskwarrior hook author guide: https://taskwarrior.org/docs/hooks_guide/
- Taskwarrior UDA docs: https://taskwarrior.org/docs/udas/
- Taskwarrior task representation docs: https://taskwarrior.org/docs/task/
