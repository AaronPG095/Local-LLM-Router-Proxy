---
title: Plan - Feature: Passive-Health-Ranking
ticket: local://LLRP:LLRP-Plan-Passive-Health-Ranking-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Passive-Health-Ranking-2026-12
agent: Gemini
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

- [ ] AC1: `ProviderTracker` exposes `RecordModelSuccess`, `RecordModelFailure`, and `RankModels` (demoting cooling-down and recently failing models while preserving configured order on ties).
- [ ] AC2: `internal/proxy/free_cloud.go` and `internal/proxy/attested_free.go` rank candidates via `RankModels` and record successes/failures.
- [ ] AC3: `internal/proxy/cooldown_test.go` tests healthy order, `429`/`500` demotion, and recovery; `ROADMAP.md` M8.2 is checked off; `go vet ./...` and `go test ./...` pass.

## Steps

- [ ] Add `RecordModelSuccess`, `RecordModelFailure`, and `RankModels` to `internal/proxy/cooldown.go` (AC1)
- [ ] Wire `RankModels`, `RecordModelSuccess`, and `RecordModelFailure` into `internal/proxy/free_cloud.go` and `internal/proxy/attested_free.go` (AC2)
- [ ] Add unit tests in `internal/proxy/cooldown_test.go` and check off M8.2 in `ROADMAP.md` (AC3)

## Risks

- Flapping model order: mitigated by decaying failure scores after 5 minutes and resetting consecutive failures on success.

## Out of scope

- Active background canary probing.

## Notes

User approval: "Confirmed. Implement milestone 8."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
