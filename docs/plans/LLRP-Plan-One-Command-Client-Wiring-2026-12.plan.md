---
title: Plan - Feature: One Command Client Wiring
ticket: local://LLRP:LLRP-Plan-One-Command-Client-Wiring-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-One-Command-Client-Wiring-2026-12
agent: Gemini
---
# One Command Client Wiring

## Summary

Implement M20.1: add `llm-router wire claude-code|openai|status|unwire` (`cmd/router/wire.go` + `cmd/router/main.go`) to configure or revert `ANTHROPIC_BASE_URL` and `OPENAI_BASE_URL` so external coding tools route through `127.0.0.1:8787` automatically.

## Context

- `cmd/router/main.go` dispatches subcommands (`doctor`, `stats`).
- `wireEnvStore` abstraction allows unit testing without mutating real Windows User environment variables.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `runWireWithStore` supports `status`, `claude-code [--url]`, `openai [--url]`, and `unwire`, and returns an error on unknown subcommands.
- [ ] AC2: `cmd/router/main.go` dispatches `wire` to `runWire`.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M20.1 is checked off.

## Steps

- [ ] Create `cmd/router/wire.go` and wire `wire` subcommand in `cmd/router/main.go` (AC1, AC2)
- [ ] Add `cmd/router/wire_test.go`, run `go test ./...` and `go build`, and check off M20.1 in `ROADMAP.md` (AC3)

## Risks

- Tests mutating real host environment variables; mitigated by injecting an in-memory `wireEnvStore` in `wire_test.go`.

## Out of scope

- Modifying third-party IDE JSON config files directly.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
