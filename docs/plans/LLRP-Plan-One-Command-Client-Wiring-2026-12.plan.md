---
title: Plan - Feature: One Command Client Wiring
ticket: local://LLRP:LLRP-Plan-One-Command-Client-Wiring-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-One-Command-Client-Wiring-2026-12
agent: Gemini
branch: feat/m20-1-client-wiring
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: research-f29c8c16
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 643278503d3ee046f920fd3ca24f4e810cf9d027baf9d0c06f47c77a7f6e61ab
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/63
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

- [x] AC1: `runWireWithStore` supports `status`, `claude-code [--url]`, `openai [--url]`, and `unwire`, and returns an error on unknown subcommands. verified: TestRunWireWithStore passed
- [x] AC2: `cmd/router/main.go` dispatches `wire` to `runWire`. verified: wire subcommand dispatched in cmd/router/main.go
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M20.1 is checked off. verified: go test ./cmd/router and go build passed; ROADMAP.md M20.1 checked

## Steps

- [x] Create `cmd/router/wire.go` and wire `wire` subcommand in `cmd/router/main.go` (AC1, AC2)
- [x] Add `cmd/router/wire_test.go`, run `go test ./...` and `go build`, and check off M20.1 in `ROADMAP.md` (AC3)

## Risks

- Tests mutating real host environment variables; mitigated by injecting an in-memory `wireEnvStore` in `wire_test.go`.

## Out of scope

- Modifying third-party IDE JSON config files directly.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 13:58 UTC, Gemini (review: pass): runWireWithStore, hostEnvStore, main.go dispatch, and mockWireEnvStore tests verified. [reviewer: research-f29c8c16]
