# AgentQ Repo Instructions

This repo uses AgentQ with Taskwarrior as the live local task backend today.

Use these rules:

- run AgentQ commands with `agentq --config ./agentq.toml ...` or the repo-specific config for the queue you are touching
- treat Taskwarrior as authoritative for local task state
- treat `.agentq/state.db` as shadow state only
- keep planning docs in `docs/plans/`
- keep task dossiers in `docs/tasks/`

Useful configs in this repo:

- `agentq.github.toml` for local planning
- `agentq.toml` for the GitHub-tracked queue
- `agentq.linear.toml` for the Linear-tracked queue

Create a local draft task with:

```bash
/opt/homebrew/opt/task/bin/task rc:.agentq-github-task/taskrc add +agentq "Plan the next feature"
```

Then initialize the planning doc with:

```bash
go run ./cmd/agentq --config agentq.github.toml doc init <ref>
```
