---
title: Plan - Feature: Auto Rollback Circuit Breaker
ticket: local://LLRP:LLRP-Plan-Auto-Rollback-Circuit-Breaker-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Auto-Rollback-Circuit-Breaker-2026-12
agent: Gemini
branch: feat/m19-2-auto-rollback-breaker
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: research-00611ef5
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 1d83d061ffda3dd268e24a9afb1efddb7b19e9201a78cba2d1cfacc6116bb3e5
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/60
---
# Auto Rollback Circuit Breaker

## Summary

Implement M19.2: add `EvaluateAdaptiveCircuitBreaker` in `internal/proxy/circuit_breaker.go` and wire it into `handleOpenAIChat` so rolling error/fallback breaches automatically flip `s.adaptiveRollback` to `true` and revert adaptive routing to static order.

## Context

- `internal/proxy/openai.go` already computes `samples`, `errorRate`, and `fallbackRate` and checks `s.adaptiveRollback.Load()`.
- `internal/proxy/adaptive.go` gates canary promotion per request; the circuit breaker latches `s.adaptiveRollback.Store(true)` when thresholds breach.

## Open questions

None

## Acceptance criteria

- [x] AC1: `EvaluateAdaptiveCircuitBreaker` returns `(true, "error_rate_breached")` or `(true, "fallback_rate_breached")` when `samples >= minSamples` and thresholds breach, and `(false, "")` otherwise. verified: TestEvaluateAdaptiveCircuitBreaker passed
- [x] AC2: `handleOpenAIChat` trips `s.adaptiveRollback.Store(true)` and sets `X-Router-Adaptive-Circuit-Breaker` on breach. verified: handleOpenAIChat trips s.adaptiveRollback and sets X-Router-Adaptive-Circuit-Breaker
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M19.2 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M19.2 checked

## Steps

- [x] Create `internal/proxy/circuit_breaker.go` with `EvaluateAdaptiveCircuitBreaker` (AC1)
- [x] Wire `EvaluateAdaptiveCircuitBreaker` into `internal/proxy/openai.go` (AC2)
- [x] Add `internal/proxy/circuit_breaker_test.go`, run `go test ./...` and `go build`, and check off M19.2 in `ROADMAP.md` (AC3)

## Risks

- False-positive trips on sparse traffic; mitigated by `minSamples` (default 20) guard.

## Out of scope

- Steward auto-apply (`bench -discover -apply` + `/admin/reload`, M19.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 13:33 UTC, Gemini (review: warn): EvaluateAdaptiveCircuitBreaker and openai.go latch/header wiring verified; handler-level test noted. [reviewer: research-00611ef5]
