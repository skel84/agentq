# Task Dependency Graph

Generated from local AgentQ tasks.

```mermaid
flowchart TD
  T1["1 Add planning impact command"]
  T2["2 Add planning doc lint command"]
  T3["3 Add planning questions command"]
  T4["4 Add doc enrich command"]
  T5["5 Add planning split command"]
  T_05fca1cf["05fca1cf Plan shadow mode and Taskwarrior import for native AgentQ"]
  T_0cb098fe["0cb098fe Write migration and cutover plan for Go rewrite"]
  T_1890589d["1890589d Define task and plan doc formats for native AgentQ"]
  T_67ba809a["67ba809a Define native backend schema and repo layout"]
  T_7f810b55["7f810b55 Add Go parity smoke tests and packaging"]
  T_8a4139f6["8a4139f6 Design git metadata model for native AgentQ"]
  T_9cabf0e3["9cabf0e3 Plan Go rewrite preserving current workflow"]

  T1 --> T4
  T2 --> T5
  T4 --> T5
  T_1890589d --> T_05fca1cf
  T_67ba809a --> T_05fca1cf
  T_8a4139f6 --> T_05fca1cf
  T_7f810b55 --> T_0cb098fe
  T_67ba809a --> T_1890589d
  T_67ba809a --> T_8a4139f6
```

## Tasks

- `1` `pending` `active` Add planning impact command (depends: -)
- `2` `pending` `queued` Add planning doc lint command (depends: -)
- `3` `pending` `queued` Add planning questions command (depends: -)
- `4` `pending` `queued` Add doc enrich command (depends: 1)
- `5` `pending` `queued` Add planning split command (depends: 2, 4)
- `05fca1cf` `pending` `queued` Plan shadow mode and Taskwarrior import for native AgentQ (depends: 1890589d, 67ba809a, 8a4139f6)
- `0cb098fe` `pending` `queued` Write migration and cutover plan for Go rewrite (depends: 064ce55d, 7f810b55)
- `1890589d` `pending` `queued` Define task and plan doc formats for native AgentQ (depends: 67ba809a)
- `67ba809a` `pending` `active` Define native backend schema and repo layout (depends: -)
- `7f810b55` `pending` `active` Add Go parity smoke tests and packaging (depends: 064ce55d, 0f978042)
- `8a4139f6` `pending` `queued` Design git metadata model for native AgentQ (depends: 67ba809a)
- `9cabf0e3` `pending` `active` Plan Go rewrite preserving current workflow (depends: -)
