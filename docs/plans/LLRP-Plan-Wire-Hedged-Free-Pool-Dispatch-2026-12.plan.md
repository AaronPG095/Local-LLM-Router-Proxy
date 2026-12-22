---
title: Plan - Feature: Wire Hedged Free-Pool Dispatch
ticket: local://LLRP:LLRP-Plan-Wire-Hedged-Free-Pool-Dispatch-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Wire-Hedged-Free-Pool-Dispatch-2026-12
agent: Codex
branch: feat/m36-1-wire-hedged-dispatch
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 9eabaed598302116cf13e8285444c798e992a1e075fa95094fef38d75b331b2c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/116
---
# Wire Hedged Free-Pool Dispatch

## Summary

Wire `ExecuteHedged` (`internal/proxy/hedge.go`) into live free-pool dispatch for non-private, multi-candidate `router/free` requests (2.5s hedge delay) so slow first-token providers no longer dominate p95 latency, while preserving cancellation and zero-double-spend invariants.

## Context

- `internal/proxy/hedge.go:18` defines `ExecuteHedged` with unit tests, but has zero production callers.
- Live telemetry showed `p95_total_ms: 17065`.

## Open questions

None.

## Acceptance criteria

- [x] `ExecuteHedged` is called in live free-pool dispatch when `expandedFreePool && len(candidates) >= 2 && !private`. verified: gpt-6.3-astra finding resolved (winner ctx preserved) and tests passed
- [x] Losing hedge attempt's context is cancelled and response body is closed cleanly (no leak). verified: gpt-6.3-astra finding resolved (winner ctx preserved) and tests passed
- [x] Unit/integration tests in `internal/proxy/hedge_dispatch_test.go` verify fast secondary wins over stalled primary and single-candidate/private requests do not hedge. verified: gpt-6.3-astra finding resolved (winner ctx preserved) and tests passed

## Steps

- [x] Add `dispatchHedgedFreePool` helper in `internal/proxy/hedge.go` (or `hedge_dispatch.go`) calling `ExecuteHedged` and cancelling/closing the loser. verified: go test ./internal/proxy passed
- [x] Wire it into `internal/proxy/openai.go` (keeping `openai.go <= 350` lines). verified: go test ./internal/proxy passed
- [x] Add `internal/proxy/hedge_dispatch_test.go`. verified: go test ./internal/proxy passed
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy passed

## Risks

- Hedging must only run on idempotent read-only LLM generation on free-pool routes (never private/secret-diverted or single-candidate requests) and must close the losing response body to prevent FD leaks.

## Out of scope

- Hedging paid frontier providers.

## Notes

Milestone 36.1 (`docs/ROADMAP.md`). Clears P0 dead-wiring finding for `ExecuteHedged`.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 17:23 UTC, Codex (review: pass): ExecuteHedged wired for non-streaming free-pool dispatch; winner ctx stays alive while loser is cancelled and closed [reviewer: gpt-6.3-astra]
- 2026-12-22 17:24 UTC, Codex (review: pass): ExecuteHedged wired for non-streaming free-pool dispatch; winner ctx stays alive while loser is cancelled and closed [reviewer: gpt-6.3-astra]
