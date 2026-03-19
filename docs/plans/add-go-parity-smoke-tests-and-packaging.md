# Add Go parity smoke tests and packaging

## Metadata
- Task ref: `7f810b55`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

A rewrite is only worth it if the new binary is easy to ship and easy to trust. That means parity tests and packaging need to be planned as first-class work, not cleanup at the end.

## Goals

- Add repeatable parity tests between Python and Go behavior.
- Add smoke tests against real Taskwarrior state in an isolated data dir.
- Produce portable binaries with a simple release story.
- Make regressions obvious before cutover.

## Proposed Design

Test layers:

- unit tests around config, rendering, and task parsing
- golden tests for generated docs and task graph markdown
- smoke tests that run both Python and Go against a temporary Taskwarrior data directory

Packaging:

- `go build` for local development
- cross-compilation for supported targets
- optional release automation once the command surface settles

The first parity suite should cover the local planning flow before remote sync is included.

## Open Questions

- Do we want one command that runs Python and Go parity checks side by side?
- Which target platforms matter first for portability: macOS and Linux, or Windows too?
- Should release automation wait until remote sync parity is done?
