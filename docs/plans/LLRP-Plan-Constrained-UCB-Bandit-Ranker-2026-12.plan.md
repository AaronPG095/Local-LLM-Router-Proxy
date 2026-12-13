---
title: Plan - Feature: Constrained UCB Bandit Ranker
ticket: local://LLRP:LLRP-Plan-Constrained-UCB-Bandit-Ranker-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Constrained-UCB-Bandit-Ranker-2026-12
agent: Gemini
---
# Constrained UCB Bandit Ranker

## Summary

Implement M19.1: add `explore_pct` to `AdaptiveRoutingConfig` and a constrained UCB1 bandit ranker (`RankWithBandit`) in `internal/proxy/bandit.go` with bounded exploration (`[0, 0.25]`) over eligible free-pool candidates.

## Context

- `internal/config/free_cloud.go` defines `AdaptiveRoutingConfig`.
- `internal/proxy/adaptive.go` handles adaptive canary promotion.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `AdaptiveRoutingConfig.ExplorePct` is configurable via YAML.
- [ ] AC2: `RankWithBandit` clamps `explore_pct` to `[0, 0.25]`, never injects ineligible candidates, and returns `"bandit_disabled"`, `"bandit_explore"`, or `"bandit_exploit"`.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M19.1 is checked off.

## Steps

- [ ] Add `ExplorePct` to `AdaptiveRoutingConfig` in `internal/config/free_cloud.go` (AC1)
- [ ] Create `internal/proxy/bandit.go` with `RankWithBandit` (AC2)
- [ ] Add `internal/proxy/bandit_test.go`, run `go test ./...` and `go build`, and check off M19.1 in `ROADMAP.md` (AC3)

## Risks

- Unbounded exploration hurting reliability; mitigated by hard `[0, 0.25]` cap on `explore_pct`.

## Out of scope

- Auto-rollback circuit breaker (M19.2) and Steward auto-apply (M19.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
