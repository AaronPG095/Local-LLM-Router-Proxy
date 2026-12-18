---
id: LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12
title: Plan - Feature: Quality-Weighted Thompson Sampling
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12
devTicketKey: LLRP:LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12
agent: Codex
branch: feat/m32-3-quality-bandit
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: f22f0676ae32475771e316f088d3d6300f198f44b2fc5c9154a20be975f19c1c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/104
---

# LLRP-Plan-Quality-Weighted-Thompson-Sampling-2026-12

## Summary
Add `ScoreWithQuality(passRate, headroomPct float64, latencyMs int64) float64` and `RankCandidatesWithQuality` in `internal/proxy/bandit.go` so candidate ranking optimizes `(quality * headroom) / latency`.

## Context
- `ROADMAP.md` M32.3 requires feeding `eval_runs` pass rate into `internal/proxy/bandit.go` so routing optimizes `(quality * headroom) / latency`.

## Acceptance criteria
- [x] AC1: `internal/proxy/bandit.go` implements `ScoreQualityHeadroomLatency(passRate, headroomPct float64, latencyMs int64) float64` (`(passRate * headroom) / max(latencyMs, 1)`, defaulting `passRate=1.0` when `<0`, `headroom=100` when `<0`). verified: gpt-6.3-astra PASS and go test ./... passed
- [x] AC2: `internal/proxy/bandit.go` implements `RankCandidatesWithQuality(candidates []router.RouteTarget, passRates map[string]float64, tracker *ProviderTracker) []router.RouteTarget`. verified: gpt-6.3-astra PASS and go test ./... passed
- [x] AC3: Unit tests in `internal/proxy/bandit_test.go` verify higher pass-rate / lower-latency candidates rank first, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M32.3 is checked off. verified: gpt-6.3-astra PASS and go test ./... passed

## Steps
- [x] Inspect `internal/proxy/bandit.go`. verified: go test ./... and go build passed
- [x] Add `ScoreQualityHeadroomLatency` and `RankCandidatesWithQuality` to `internal/proxy/bandit.go`. verified: go test ./... and go build passed
- [x] Add unit tests in `internal/proxy/bandit_test.go`. verified: go test ./... and go build passed
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./... and go build passed
- [x] Check off M32.3 in `ROADMAP.md`. verified: go test ./... and go build passed

## Risks
- Zero latency division by zero; clamp `latencyMs` to `>= 1`.

## Out of scope
- Breaking existing `RankEligibleShadow` signature.

## Progress log

- 2026-12-18 11:58 UTC, Codex (review: pass): All three findings resolved: openai.go 350L, read-only latency lookup, precomputed scores, eval_runs wired into live RankWithBandit [reviewer: gpt-6.3-astra]
