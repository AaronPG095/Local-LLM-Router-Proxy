---
id: LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12
title: Plan - Feature: Quality-Weighted Thompson Sampling
status: in-progress
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12
devTicketKey: LLRP:LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12
agent: Codex
branch: feat/m32-3-quality-bandit
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
---

# LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12

## Summary
Add `ScoreWithQuality(passRate, headroomPct float64, latencyMs int64) float64` and `RankCandidatesWithQuality` in `internal/proxy/bandit.go` so candidate ranking optimizes `(quality * headroom) / latency`.

## Context
- `ROADMAP.md` M32.3 requires feeding `eval_runs` pass rate into `internal/proxy/bandit.go` so routing optimizes `(quality * headroom) / latency`.

## Acceptance criteria
- [ ] AC1: `internal/proxy/bandit.go` implements `ScoreQualityHeadroomLatency(passRate, headroomPct float64, latencyMs int64) float64` (`(passRate * headroom) / max(latencyMs, 1)`, defaulting `passRate=1.0` when `<0`, `headroom=100` when `<0`).
- [ ] AC2: `internal/proxy/bandit.go` implements `RankCandidatesWithQuality(candidates []router.RouteTarget, passRates map[string]float64, tracker *ProviderTracker) []router.RouteTarget`.
- [ ] AC3: Unit tests in `internal/proxy/bandit_test.go` verify higher pass-rate / lower-latency candidates rank first, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M32.3 is checked off.

## Steps
- [ ] Inspect `internal/proxy/bandit.go`.
- [ ] Add `ScoreQualityHeadroomLatency` and `RankCandidatesWithQuality` to `internal/proxy/bandit.go`.
- [ ] Add unit tests in `internal/proxy/bandit_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M32.3 in `ROADMAP.md`.

## Risks
- Zero latency division by zero; clamp `latencyMs` to `>= 1`.

## Out of scope
- Breaking existing `RankEligibleShadow` signature.
