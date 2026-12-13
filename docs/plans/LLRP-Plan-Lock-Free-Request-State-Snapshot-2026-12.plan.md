---
title: Plan - Feature: Lock Free Request State Snapshot
ticket: local://LLRP:LLRP-Plan-Lock-Free-Request-State-Snapshot-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Lock-Free-Request-State-Snapshot-2026-12
agent: Codex
---
# Lock Free Request State Snapshot

## Summary

Implement M21.1: add `Server.snapshot()` returning a consistent `serverState` (`cfg`, `engine`, `cache`, `geminiFree`, `guard`) under `s.mu.RLock()`, and use it across all 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) and `proxy.go` handlers so config hot-reload is race-free.

## Context

- `internal/proxy/reload.go` swaps `s.cfg`, `s.engine`, `s.cache`, `s.geminiFree`, and `s.guard` under `s.mu.Lock()`.
- Request handlers currently read those fields directly.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `Server.snapshot()` returns `(cfg, engine, cache, geminiFree, guard)` under `s.mu.RLock()`.
- [ ] AC2: `handleMetricsSummary`, `handleCache`, `handleOpenAIChat`, `handleOpenAIResponses`, `handleAnthropicMessages`, and `handleGemini` use `st := s.snapshot()`.
- [ ] AC3: Concurrent reload + request test, `go test ./internal/proxy`, and `go build` pass, and `ROADMAP.md` M21.1 is checked off.

## Steps

- [ ] Add `serverState` and `Server.snapshot()` to `internal/proxy/reload.go` (AC1)
- [ ] Wire `st := s.snapshot()` across `proxy.go`, `openai.go`, `responses.go`, `anthropic.go`, and `gemini.go` (AC2)
- [ ] Add concurrent reload + request test in `internal/proxy/reload_test.go`, verify `go test ./internal/proxy` + `go build`, and check off M21.1 in `ROADMAP.md` (AC3)

## Risks

- Missing a direct `s.cfg` / `s.engine` read in one of the adapters; mitigated by grepping for `s\.(cfg|engine|cache|geminiFree|guard)` after edits.

## Out of scope

- Cross-adapter virtual keys (M21.2) and prefix affinity (M21.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
