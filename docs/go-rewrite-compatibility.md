# Go Rewrite Compatibility Contract

This document defines the minimum behavior the Go rewrite must preserve from the current Python implementation.

The goal is portability, not a workflow redesign.

## Scope

The first Go release must preserve:

- the current `agentq` command families
- the current `agentq.toml` file shape
- the current Taskwarrior UDA names
- the current local draft planning workflow
- the current generated planning-doc and task-graph artifacts

The first Go release does not need to preserve:

- exact byte-for-byte CLI help text
- every transitional Python-only internal structure
- remote planner behavior beyond the explicitly ported commands

## Command Surface

The Go CLI must expose the same top-level command families:

- `list`
- `graph tasks`
- `doc init`
- `publish`
- `start`
- `block`
- `pr`
- `done`
- `doctor`
- `sync pull`
- `sync push`

Required shared behavior:

- `--config` defaults to `agentq.toml`
- command refs resolve by `agentq_uid`, `agentq_local_ref`, Taskwarrior UUID, then exported Taskwarrior ID
- local draft commands must work without remote IDs

## Config Contract

The Go loader must preserve these sections:

- `[planner]`
- `[github]`
- `[linear]`
- `[planning]`
- `[taskwarrior]`

Required config behavior:

- infer `planner.provider` as `linear` when only `[linear]` is configured
- infer `planner.provider` as `github` when `[github]` exists
- resolve Taskwarrior command paths relative to the config file directory
- resolve Taskwarrior `rc:` and `rc.data.location=` / `rc.hooks.location=` arguments relative to the config file directory

## Taskwarrior Contract

The Go rewrite must preserve these UDAs and semantics:

- `agentq_uid`
- `agentq_local_ref`
- `agentq_provider`
- `agentq_remote_key`
- `agentq_remote_url`
- `agentq_remote_status`
- `agentq_remote_updated`
- `agentq_fingerprint`
- `agentq_milestone`
- `agentq_doc_path`
- `agentq_doc_type`
- `agentq_doc_status`
- `agentq_mode`
- `agentq_exec_state`
- `agentq_agent_id`
- `agentq_branch`
- `agentq_pr_url`
- `agentq_block_reason`
- `agentq_push_flags`
- `agentq_last_pushed`
- `agentq_last_error`

Required draft-task behavior:

- new local drafts carry a stable `agentq_local_ref`
- completed local drafts do not collapse to `0` in AgentQ output
- missing `agentq_local_ref` values are backfilled on read for legacy local drafts

## Local Planning Contract

The first parity target is the local planning flow.

Required local commands and side effects:

- `list`
  - prints local AgentQ tasks in tabular form
- `start <ref> --agent <id>`
  - for drafts: sets local execution state without adding remote push flags
  - for tracked tasks: adds `start` to `agentq_push_flags`
- `block <ref> --reason <text>`
  - records blocker state and annotation
- `done <ref>`
  - completes the Taskwarrior task and preserves stable local refs
- `doc init <ref>`
  - writes the repo-relative markdown file from `agentq_doc_path`
- `graph tasks`
  - writes a markdown file with Mermaid plus a plain-text task legend

## Generated Artifact Contract

The Go rewrite must preserve the practical shape of these files:

- planning docs under `docs/plans/*.md`
- `docs/plans/task-dependency-graph.md`

For `doc init`, required sections:

- `# <title>`
- `## Metadata`
- `## Context`
- `## Goals`
- `## Proposed Design`
- `## Open Questions`

For `graph tasks`, required sections:

- `# Task Dependency Graph`
- Mermaid `flowchart TD`
- one node per visible task
- one edge per visible dependency
- plain-text task list with `ref`, `status`, `exec_state`, description, and dependency refs

## Remote Planner Contract

Remote parity is a second-phase requirement.

Required GitHub behaviors for parity:

- `publish` creates an issue from a local draft and preserves draft execution state for later push
- `sync pull` materializes remote items into Taskwarrior
- `sync push` transitions state and comments in the existing order:
  - `start`
  - `block`
  - `pr`
  - `done`

Linear parity can follow after GitHub parity if that shortens time to a portable release.

## Deferred Work

Allowed to defer from the first Go cut:

- native GitHub API replacement for `gh`
- full Linear parity
- webhook support
- SQLite or any new local database
- richer planning/LLM commands beyond the current local-first surface

## Acceptance

The Go rewrite is ready to become the default local binary when:

- `go build ./...` succeeds
- local planning commands preserve state transitions and generated artifacts
- parity smoke tests pass against an isolated Taskwarrior data directory
- rollback to the Python implementation remains possible during transition
