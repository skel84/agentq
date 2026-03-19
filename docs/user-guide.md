# User Guide

This guide is for using AgentQ as it exists today.

The stable model is:

- Taskwarrior is the live task backend
- planning docs live in `docs/plans/`
- task dossiers live in `docs/tasks/`
- Python is the reference CLI
- Go is the transition target and is already usable for local evaluation

The important boundary is:

- Taskwarrior is authoritative today
- `.agentq/state.db` is shadow state for the rewrite
- native docs under `docs/tasks/` are projections from that shadow state, not the live task backend

## Choose A Config

For a new repo, start with:

```bash
agentq init --planner github --repo owner/repo
```

That creates the repo-local pieces AgentQ needs today:

- `agentq.toml`
- `.agentq-task/taskrc`
- `.agentq-task/hooks/on-add.agentq.py`
- `.codex/agentq.md`
- `AGENTS.md`
- `docs/plans/`
- `docs/tasks/`

This repo already has working configs:

- [agentq.github.toml](/Users/francesco/repos/agentq/agentq.github.toml): local planning flow for this repo
- [agentq.toml](/Users/francesco/repos/agentq/agentq.toml): GitHub-tracked queue
- [agentq.linear.toml](/Users/francesco/repos/agentq/agentq.linear.toml): Linear-tracked queue

If you are working in this repo, start with `agentq.github.toml`.

## Daily Workflow

### 1. Inspect the queue

Python:

```bash
PYTHONPATH=src python3 -m agentq --config agentq.github.toml list
```

Go:

```bash
go run ./cmd/agentq --config agentq.github.toml list
```

### 2. Create a local draft task

Use Taskwarrior directly with the repo-local rc:

```bash
/opt/homebrew/opt/task/bin/task rc:.agentq-github-task/taskrc add +agentq "Plan local draft workflow"
```

In a freshly bootstrapped repo, the equivalent command is:

```bash
/path/to/task rc:.agentq-task/taskrc add +agentq "Plan local draft workflow"
```

The local hook fills:

- `agentq_mode=draft`
- `agentq_provider=github`
- `agentq_exec_state=queued`
- a stable `agentq_local_ref`
- default planning doc metadata

`agentq init` also writes `.codex/agentq.md` and an `AGENTS.md` reference so coding agents can discover the repo-local AgentQ workflow without extra setup.

### 3. Create the planning doc

Python:

```bash
PYTHONPATH=src python3 -m agentq --config agentq.github.toml doc init 1
```

Go:

```bash
go run ./cmd/agentq --config agentq.github.toml doc init 1
```

That writes the markdown file from the task's configured `agentq_doc_path`.

### 4. Work the task locally

Start:

```bash
go run ./cmd/agentq --config agentq.github.toml start 1 --agent francesco
```

Block:

```bash
go run ./cmd/agentq --config agentq.github.toml block 1 --reason "waiting on API decision"
```

Attach a PR:

```bash
go run ./cmd/agentq --config agentq.github.toml pr 1 --url https://github.com/skel84/agentq/pull/123
```

Complete:

```bash
go run ./cmd/agentq --config agentq.github.toml done 1
```

For local drafts, these state changes remain local until you explicitly publish.

### 5. Render the dependency graph

Python:

```bash
PYTHONPATH=src python3 -m agentq --config agentq.github.toml graph tasks
```

Go:

```bash
go run ./cmd/agentq --config agentq.github.toml graph tasks
```

This writes [task-dependency-graph.md](/Users/francesco/repos/agentq/docs/plans/task-dependency-graph.md).

## Remote Planner Workflow

### GitHub

Pull:

```bash
go run ./cmd/agentq --config agentq.toml sync pull
```

Push:

```bash
go run ./cmd/agentq --config agentq.toml sync push
```

Publish a local draft:

```bash
go run ./cmd/agentq --config agentq.github.toml publish 1
```

### Linear

Set `LINEAR_API_KEY` in the environment, then:

```bash
go run ./cmd/agentq --config agentq.linear.toml list
PYTHONPATH=src python3 -m agentq --config agentq.linear.toml sync pull
```

Linear support exists on the Python path. Go does not yet have Linear remote parity.

## Native Shadow State

The native backend is not the live system yet. It is a shadow model for the rewrite.

Initialize it:

```bash
go run ./cmd/agentq --config agentq.github.toml native init
```

Import the current Taskwarrior queue:

```bash
go run ./cmd/agentq --config agentq.github.toml native import taskwarrior
```

That populates `.agentq/state.db` and refreshes `docs/tasks/` as native task dossiers. It does not replace Taskwarrior as the live backend.

Capture git metadata for a native task:

```bash
go run ./cmd/agentq --config agentq.github.toml native git capture T-8a4139f6
```

## Build And Test

Run the Go test suite:

```bash
go test ./...
```

Run parity smoke tests:

```bash
make smoke
```

Build a local binary:

```bash
make build
```

Build cross-platform release artifacts:

```bash
make dist
```

## What Is Stable

Treat these as stable enough to use:

- Taskwarrior-backed planning and execution
- repo-local planning docs
- dependency graph generation
- Go local planning commands
- Go parity smoke tests and packaging

Treat these as still in transition:

- Go as the default operator binary
- native shadow state as anything more than a projection
- Linear support in Go
