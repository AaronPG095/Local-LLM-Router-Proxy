---
title: Plan - Feature: Passive-Health-Ranking
ticket: local://LLRP:LLRP-Plan-Passive-Health-Ranking-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Passive-Health-Ranking-2026-12
agent: Gemini
branch: feat/passive-health-ranking
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: eed589b0-14bd-46df-bb79-f09ef39b8a0d
baseBranch: main
reviewFingerprint: 10e9df63f5ce57e9faffde98944fcf375d537a26940d6b93a38dae6f30e31851
---
# Passive-Health-Ranking

## Summary

Add passive health-weighted free-model re-ranking to `ProviderTracker` (`internal/proxy/cooldown.go`) and wire it into `free_cloud.go` and `attested_free.go` so rate-limited or failing free models are automatically deprioritized without extra canary calls.

## Context

- `ProviderTracker` currently tracks provider-level cooldowns and RPM/RPD counters.
- `free_cloud.go` and `attested_free.go` iterate candidate models in static config order, which can repeatedly hit a `429`-ing first candidate.

## Open questions

None

## Acceptance criteria

- [x] AC1: `ProviderTracker` exposes `RecordModelSuccess`, `RecordModelFailure`, and `RankModels` (demoting cooling-down and recently failing models while preserving configured order on ties). verified: ProviderTracker exposes RecordModelSuccess, RecordModelFailure, and RankModels in internal/proxy/cooldown.go
- [x] AC2: `internal/proxy/free_cloud.go` and `internal/proxy/attested_free.go` rank candidates via `RankModels` and record successes/failures. verified: internal/proxy/free_cloud.go and attested_free.go rank candidates via RankModels and record successes/failures
- [x] AC3: `internal/proxy/cooldown_test.go` tests healthy order, `429`/`500` demotion, and recovery; `ROADMAP.md` M8.2 is checked off; `go vet ./...` and `go test ./...` pass. verified: internal/proxy/cooldown_test.go, ROADMAP.md M8.2, go vet ./..., and go test ./... pass

## Steps

- [x] Add `RecordModelSuccess`, `RecordModelFailure`, and `RankModels` to `internal/proxy/cooldown.go` (AC1)
- [x] Wire `RankModels`, `RecordModelSuccess`, and `RecordModelFailure` into `internal/proxy/free_cloud.go` and `internal/proxy/attested_free.go` (AC2)
- [x] Add unit tests in `internal/proxy/cooldown_test.go` and check off M8.2 in `ROADMAP.md` (AC3)

## Risks

- Flapping model order: mitigated by decaying failure scores after 5 minutes and resetting consecutive failures on success.

## Out of scope

- Active background canary probing.

## Notes

User approval: "Confirmed. Implement milestone 8."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 19:13 UTC, Gemini (review: pass): Independent review passed: thread-safe RankModels, 5m decay, stable tiebreaking, and tests verified. [reviewer: eed589b0-14bd-46df-bb79-f09ef39b8a0d]
