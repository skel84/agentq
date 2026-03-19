# AgentQ

Small local CLI for working a GitHub or Linear issue queue through Taskwarrior.

Current scope:

- GitHub and Linear
- Taskwarrior-only local state
- explicit `sync pull` and `sync push`
- no SQLite yet

The Python implementation in `src/agentq` remains the reference path. The Go rewrite in `cmd/agentq` now covers the local planning flow plus GitHub `publish` / `sync pull` / `sync push`, while Linear remote parity is still pending.

See [docs/taskwarrior-v0.md](/Users/francesco/repos/agentq/docs/taskwarrior-v0.md) for the design.

## Quick Start

1. Copy [taskwarrior/agentq.taskrc.sample](/Users/francesco/repos/agentq/taskwarrior/agentq.taskrc.sample) into your Taskwarrior config.
2. Copy [agentq.toml.sample](/Users/francesco/repos/agentq/agentq.toml.sample) to `agentq.toml` and set your repo.
3. Run `python3 -m pip install -e .`
4. Run `agentq sync pull`

For the Go rewrite:

```bash
go run ./cmd/agentq --config agentq.github.toml list
```

To exercise the Go rewrite and build a portable binary:

```bash
make test
make smoke
make build
make dist
```

To scaffold the native backend layout without changing the live Taskwarrior workflow:

```bash
go run ./cmd/agentq --config agentq.github.toml native init
```

That creates a repo-local `.agentq/state.db` plus supporting directories. The current planning workflow still uses Taskwarrior as the live backend.

To seed native shadow state and generate native docs:

```bash
go run ./cmd/agentq --config agentq.github.toml native plan add native-backend-v2 --title "Native Backend V2"
go run ./cmd/agentq --config agentq.github.toml native task add T-001 --title "Define task doc format" --plan native-backend-v2
go run ./cmd/agentq --config agentq.github.toml native doc init plan native-backend-v2
go run ./cmd/agentq --config agentq.github.toml native doc init task T-001
go run ./cmd/agentq --config agentq.github.toml native git capture T-001
go run ./cmd/agentq --config agentq.github.toml native import taskwarrior
```

Shell aliases are not used by subprocesses. Point `[taskwarrior].command` at the real Taskwarrior binary.

For Linear, set `LINEAR_API_KEY` in your environment and switch `[planner].provider` to `linear`.

`agentq_milestone` is stored as a UDA. For GitHub it holds the issue milestone title. For Linear it holds the cycle name when present, otherwise the project name.

For local planning drafts, use [agentq.github.toml](/Users/francesco/repos/agentq/agentq.github.toml) and the dedicated Taskwarrior rc in [.agentq-github-task/taskrc](/Users/francesco/repos/agentq/.agentq-github-task/taskrc). Any `task add +agentq ...` run through that rc will be enriched by a local `on-add` hook with `agentq_mode=draft`, the configured provider, the default local project, an optional default milestone, and planning doc UDAs:

- `agentq_local_ref`
- `agentq_doc_path`
- `agentq_doc_type`
- `agentq_doc_status`

Example:

```bash
/opt/homebrew/opt/task/bin/task \
  rc:.agentq-github-task/taskrc \
  add +agentq "Plan local draft workflow"
```

With the default planning config in [agentq.github.toml](/Users/francesco/repos/agentq/agentq.github.toml), that task will also get a default doc path like `docs/plans/plan-local-draft-workflow.md`.

AgentQ also keeps a stable local ref for draft tasks so they do not collapse to `0` after completion.

To scaffold the markdown file for that task:

```bash
PYTHONPATH=src python3 -m agentq --config agentq.github.toml doc init 1
```

If you want every local planning task to start with a milestone, set `planning.default_milestone` in [agentq.github.toml](/Users/francesco/repos/agentq/agentq.github.toml). If you want to override doc metadata or milestone per task, pass `agentq_doc_path:<path>`, `agentq_doc_type:<type>`, `agentq_doc_status:<status>`, or `agentq_milestone:<value>` to `task add`.

To render the current local task dependency graph as Markdown plus Mermaid:

```bash
PYTHONPATH=src python3 -m agentq --config agentq.github.toml graph tasks
```

That writes [docs/plans/task-dependency-graph.md](/Users/francesco/repos/agentq/docs/plans/task-dependency-graph.md) by default.

## Commands

- `agentq sync pull`
- `agentq list`
- `agentq graph tasks`
- `agentq doc init <ref>`
- `agentq start <ref> --agent <id>`
- `agentq block <ref> --reason <text>`
- `agentq pr <ref> --url <url>`
- `agentq done <ref>`
- `agentq sync push`
- `agentq doctor`

Current Go parity:

- local planning commands: `list`, `graph tasks`, `doc init`, `start`, `block`, `pr`, `done`, `doctor`
- GitHub remote commands: `publish`, `sync pull`, `sync push`
- native bootstrap: `native init`
- native shadow-state commands: `native plan add`, `native task add`, `native doc init`, `native git capture`, `native import taskwarrior`
- packaging entrypoints: `make build`, `make dist`
- Linear remote commands are not implemented yet in Go

## Verification Note

The included tests use a fake local task store for unit coverage. The parity smoke test in `internal/parity` runs Python and Go against the same isolated Taskwarrior data directory and compares `list`, `graph tasks`, and `doc init`. In this workspace, live smoke tests use Homebrew's Taskwarrior binary at `/opt/homebrew/opt/task/bin/task`, because `task` itself is occupied by the Go task runner.
