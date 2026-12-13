---
title: Plan - Feature: Constrained UCB Bandit Ranker
ticket: local://LLRP:LLRP-Plan-Constrained-UCB-Bandit-Ranker-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Constrained-UCB-Bandit-Ranker-2026-12
agent: Gemini
branch: feat/m19-1-ucb-bandit-ranker
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: research-e54790bd
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: f59bed2b700f2b8ea8198dfd192cf2b6690b851a27bdff40f609d3785f0aff6f
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/59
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

- [x] AC1: `AdaptiveRoutingConfig.ExplorePct` is configurable via YAML. verified: ExplorePct added to AdaptiveRoutingConfig
- [x] AC2: `RankWithBandit` clamps `explore_pct` to `[0, 0.25]`, never injects ineligible candidates, and returns `"bandit_disabled"`, `"bandit_explore"`, or `"bandit_exploit"`. verified: TestRankWithBandit_Disabled + TestRankWithBandit_ExploitAndExplore passed
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M19.1 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M19.1 checked

## Steps

- [x] Add `ExplorePct` to `AdaptiveRoutingConfig` in `internal/config/free_cloud.go` (AC1)
- [x] Create `internal/proxy/bandit.go` with `RankWithBandit` (AC2)
- [x] Add `internal/proxy/bandit_test.go`, run `go test ./...` and `go build`, and check off M19.1 in `ROADMAP.md` (AC3)

## Risks

- Unbounded exploration hurting reliability; mitigated by hard `[0, 0.25]` cap on `explore_pct`.

## Out of scope

- Auto-rollback circuit breaker (M19.2) and Steward auto-apply (M19.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 13:02 UTC, Gemini (review: warn): ExplorePct and RankWithBandit clamping/UCB1/non-injection verified; edge-case test gaps noted. [reviewer: research-e54790bd]
