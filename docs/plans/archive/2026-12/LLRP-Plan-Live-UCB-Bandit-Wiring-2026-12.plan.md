---
title: Plan - Feature: Live UCB Bandit Wiring
ticket: local://LLRP:LLRP-Plan-Live-UCB-Bandit-Wiring-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Live-UCB-Bandit-Wiring-2026-12
agent: Gemini
branch: feat/m20-2-live-bandit-wiring
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 06b214107a44b12ac33fafeaebd8c7be096022f083339f888e7fb87959b98924
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/64
---
# Live UCB Bandit Wiring

## Summary

Implement M20.2: wire `RankWithBandit` (M19.1) into `handleOpenAIChat` using live `ProviderStats` + `ModelAvgLatencyMs` (`buildBanditArmStats`), track `banditExploreCount` / `banditExploitCount` / `privacyDivertCount` on `Server`, and add `TestBuildBanditArmStats`.

## Context

- `internal/proxy/bandit.go` provides `RankWithBandit`.
- `internal/proxy/openai.go` already queries `GetProviderStats` and `s.tracker`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `buildBanditArmStats` maps `ProviderStats` and `ModelAvgLatencyMs` into `BanditArmStats`. verified: TestBuildBanditArmStats passed
- [x] AC2: `handleOpenAIChat` invokes `RankWithBandit` when adaptive routing and `ExplorePct > 0` are active, setting `X-Router-Bandit-Reason` and updating atomic counters. verified: RankWithBandit wired in openai.go with X-Router-Bandit-Reason and atomic counters
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M20.2 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M20.2 checked

## Steps

- [x] Add atomic counters to `internal/proxy/proxy.go` and `buildBanditArmStats` to `internal/proxy/bandit.go` (AC1)
- [x] Wire `RankWithBandit` into `internal/proxy/openai.go` (AC2)
- [x] Add `TestBuildBanditArmStats` to `internal/proxy/bandit_test.go`, run `go test ./internal/proxy` and `go build`, and check off M20.2 in `ROADMAP.md` (AC3)

## Risks

- Bandit running when `RollbackToStatic` is true; mitigated by gating on `adaptiveCfg.Enabled && !adaptiveCfg.RollbackToStatic && adaptiveCfg.ExplorePct > 0`.

## Out of scope

- Dashboard v2 UI exposure of the counters (M20.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 20:35 UTC, Other (review: pass): UCB bandit wiring, safety guards, atomic counters, and tests verified. [reviewer: llm-router-offload]
