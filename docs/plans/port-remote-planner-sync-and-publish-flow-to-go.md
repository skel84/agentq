# Port remote planner sync and publish flow to Go

## Metadata
- Task ref: `064ce55d`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

Remote sync is more operationally sensitive than local planning. It should be ported second, after the Go CLI already proves it can manage the local draft workflow safely.

## Goals

- Port `publish`, `sync pull`, and `sync push` to Go.
- Preserve the strategic-vs-local ownership split.
- Reduce runtime dependencies where portability gains justify it.
- Keep GitHub and Linear ports staged, not simultaneous if that slows delivery.

## Proposed Design

Recommended order:

1. GitHub publish and pull
2. GitHub push transitions/comments
3. Linear pull/push parity

For GitHub, decide explicitly whether the Go port should:

- keep using `gh` initially for behavior parity, or
- move directly to native GitHub API calls for better portability

Either way, the first target is behavioral parity, not feature expansion.

## Open Questions

- Is native GitHub API support a requirement for the first Go release?
- Should Linear ship in the first Go cutover or follow after GitHub parity is done?
- What is the acceptable mismatch window between Python and Go remote behavior during migration?
