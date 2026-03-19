# Scaffold Go module and CLI entrypoint

## Metadata
- Task ref: `6dbcd426`
- Task mode: `draft`
- Provider: `github`
- Project: `agentq`
- Doc type: `design`
- Doc status: `draft`

## Context

The Go rewrite needs a stable shell before any behavior is ported. That shell should be small, dependency-light, and able to coexist with the Python code until parity is proven.

## Goals

- Create a Go module and repo layout for the rewrite.
- Add a CLI entrypoint with subcommands that mirror the current AgentQ shape.
- Keep external dependencies minimal.
- Make it easy to add parity tests around subprocess behavior.

## Proposed Design

Scaffold a Go module with packages such as:

- `cmd/agentq`
- `internal/config`
- `internal/taskwarrior`
- `internal/planning`
- `internal/github`
- `internal/linear`

Prefer the Go standard library for:

- CLI parsing
- JSON
- file IO
- subprocess execution
- HTTP

The first scaffold should implement no-op or stub handlers for the current command families so the command surface is visible before functionality is filled in.

## Open Questions

- Do we want to keep everything in one Go module at the repo root, or place it under a transitional `go/` directory first?
- Is the standard library enough for subcommand ergonomics, or do we want a small CLI framework?
- Should the Go scaffold include an install/build target immediately?
