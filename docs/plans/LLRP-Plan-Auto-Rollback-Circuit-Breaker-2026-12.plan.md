---
title: Plan - Feature: Auto Rollback Circuit Breaker
ticket: local://LLRP:LLRP-Plan-Auto-Rollback-Circuit-Breaker-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Auto-Rollback-Circuit-Breaker-2026-12
agent: Gemini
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

- [ ] AC1: `EvaluateAdaptiveCircuitBreaker` returns `(true, "error_rate_breached")` or `(true, "fallback_rate_breached")` when `samples >= minSamples` and thresholds breach, and `(false, "")` otherwise.
- [ ] AC2: `handleOpenAIChat` trips `s.adaptiveRollback.Store(true)` and sets `X-Router-Adaptive-Circuit-Breaker` on breach.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M19.2 is checked off.

## Steps

- [ ] Create `internal/proxy/circuit_breaker.go` with `EvaluateAdaptiveCircuitBreaker` (AC1)
- [ ] Wire `EvaluateAdaptiveCircuitBreaker` into `internal/proxy/openai.go` (AC2)
- [ ] Add `internal/proxy/circuit_breaker_test.go`, run `go test ./...` and `go build`, and check off M19.2 in `ROADMAP.md` (AC3)

## Risks

- False-positive trips on sparse traffic; mitigated by `minSamples` (default 20) guard.

## Out of scope

- Steward auto-apply (`bench -discover -apply` + `/admin/reload`, M19.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
