# AgentQ

AgentQ is a local-first task manager for coding work.

Today, Taskwarrior is the live backend. AgentQ sits on top of it, keeps planning docs in the repo, and can sync with GitHub or Linear. The native SQLite store under `.agentq/` exists only as shadow state for the rewrite and is not the authoritative local store yet. The Go rewrite is far enough along to test and package, but the Python CLI remains the reference path.

Start with:

- [User Guide](/Users/francesco/repos/agentq/docs/user-guide.md)
- [Taskwarrior v0 Design](/Users/francesco/repos/agentq/docs/taskwarrior-v0.md)
- [Go Rewrite Compatibility](/Users/francesco/repos/agentq/docs/go-rewrite-compatibility.md)

## Current Status

- production workflow today: Taskwarrior-backed planning and execution
- authoritative local store today: Taskwarrior
- native backend today: shadow state only
- supported remote planners on the current path: GitHub and Linear
- repo-local planning artifacts: `docs/plans/` and `docs/tasks/`
- Go rewrite status: local planning flow, GitHub sync flow, native shadow state, parity smoke test, and packaging are implemented

## Use It Today

For a new repo, the intended setup is now:

```bash
agentq init --planner github --repo owner/repo
```

That scaffolds:

- `agentq.toml`
- `.agentq-task/taskrc`
- `.agentq-task/hooks/on-add.agentq.py`
- `.codex/agentq.md`
- `AGENTS.md`
- `docs/plans/`
- `docs/tasks/`

If you want the stable path, use the Python CLI on top of Taskwarrior:

```bash
python3 -m pip install -e .
PYTHONPATH=src python3 -m agentq --config agentq.github.toml list
```

If you want to evaluate the Go binary:

```bash
make test
make smoke
make build
./bin/agentq --config agentq.github.toml list
```

The Go CLI is good enough to exercise locally on top of the same Taskwarrior store, but Python is still the reference implementation during transition.

## Quick Start

1. Install the `agentq` binary on your `PATH`.
2. In a repo, run `agentq init --planner github --repo owner/repo`.
3. Create a local draft with the repo-local Taskwarrior rc:
   `/path/to/task rc:.agentq-task/taskrc add +agentq "Plan the next feature"`
4. Run `agentq --config ./agentq.toml list`.
5. Use the workflow in [docs/user-guide.md](/Users/francesco/repos/agentq/docs/user-guide.md).

Shell aliases are not used by subprocesses. Configure `[taskwarrior].command` with the real Taskwarrior path.

## Go Rewrite

The Go rewrite currently covers:

- local planning commands: `list`, `graph tasks`, `doc init`, `start`, `block`, `pr`, `done`, `doctor`
- GitHub remote commands: `publish`, `sync pull`, `sync push`
- native shadow-state commands: `native init`, `native plan add`, `native task add`, `native doc init`, `native git capture`, `native import taskwarrior`
- packaging entrypoints: `make build`, `make dist`

Linear remote parity is still pending in Go.

The Go rewrite does not change the live backend yet. It still operates against Taskwarrior for real work.

## Verification

Useful verification commands:

```bash
go test ./...
make smoke
make build
```

`make smoke` runs the Python and Go CLIs against the same isolated Taskwarrior data directory and compares `list`, `graph tasks`, and `doc init`.
