# Task Dependency Graph

Generated from local AgentQ tasks.

```mermaid
flowchart TD
  T1["1 Add planning impact command"]
  T2["2 Add planning doc lint command"]
  T3["3 Add planning questions command"]
  T4["4 Add doc enrich command"]
  T5["5 Add planning split command"]
  T_064ce55d["064ce55d Port remote planner sync and publish flow to Go"]
  T_0cb098fe["0cb098fe Write migration and cutover plan for Go rewrite"]
  T_7f810b55["7f810b55 Add Go parity smoke tests and packaging"]
  T_9cabf0e3["9cabf0e3 Plan Go rewrite preserving current workflow"]

  T1 --> T4
  T2 --> T5
  T4 --> T5
  T_064ce55d --> T_0cb098fe
  T_7f810b55 --> T_0cb098fe
  T_064ce55d --> T_7f810b55
```

## Tasks

- `1` `pending` `active` Add planning impact command (depends: -)
- `2` `pending` `queued` Add planning doc lint command (depends: -)
- `3` `pending` `queued` Add planning questions command (depends: -)
- `4` `pending` `queued` Add doc enrich command (depends: 1)
- `5` `pending` `queued` Add planning split command (depends: 2, 4)
- `064ce55d` `pending` `active` Port remote planner sync and publish flow to Go (depends: 0f978042, 3657a5e3, 6dbcd426)
- `0cb098fe` `pending` `queued` Write migration and cutover plan for Go rewrite (depends: 064ce55d, 7f810b55)
- `7f810b55` `pending` `queued` Add Go parity smoke tests and packaging (depends: 064ce55d, 0f978042)
- `9cabf0e3` `pending` `active` Plan Go rewrite preserving current workflow (depends: -)
