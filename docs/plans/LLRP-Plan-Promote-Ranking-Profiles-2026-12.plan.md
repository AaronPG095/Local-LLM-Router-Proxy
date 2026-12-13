---
title: Plan - Feature: Promote Ranking Profiles
ticket: local://LLRP:LLRP-Plan-Promote-Ranking-Profiles-2026-12
status: shipped
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Promote-Ranking-Profiles-2026-12
agent: Gemini
branch: feat/promote-ranking-profiles
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 7b22c337-92df-4cad-99b4-bfcfb2254ea6
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 5ad33851e9af8759531bdbef0bf50569f3cb57613b188d84477deb912467e7d1
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/51
---
# Promote Ranking Profiles

## Summary

Publish versioned, reversible adaptive ranking profiles (`profile_version`, `promoted_tasks`, `rollback_to_static`) and expose active profile, sample counts, diff rate, and rollback status through `llm-router stats`.

## Context

internal/config/free_cloud.go, internal/proxy/adaptive.go, cmd/router/main.go, ROADMAP.md

## Open questions

None

## Acceptance criteria

- [x] AC1: `AdaptiveRoutingConfig` supports `profile_version` (string), `promoted_tasks` (`[]string`), and `rollback_to_static` (bool), and `ApplyAdaptiveCanary` honors `rollback_to_static` (`rolled_back`) and `promoted_tasks` (`promoted`). verified(test): AdaptiveRoutingConfig supports profile_version, promoted_tasks, rollback_to_static; ApplyAdaptiveCanary honors them.
- [x] AC2: `llm-router stats` prints an **Adaptive Routing** section showing active `profile_version`, promoted/canary tasks, rollback status, shadow sample counts, diff rate, and predicted latency delta from `store.GetShadowSummary`. verified(cmd): llm-router stats prints Adaptive Routing section with profile, promoted/canary tasks, rollback, and shadow samples.
- [x] AC3: `internal/proxy/adaptive_test.go` verifies second-task promotion (`summarize`) and `rollback_to_static` restoring static order. verified(test): TestAdaptiveSecondTaskPromotionAndRollback verifies second-task promotion and rollback_to_static.
- [x] AC4: `go test -v ./...`, `go build -o bin/llm-router.exe ./cmd/router`, and live `.\bin\llm-router.exe stats` pass. verified(cmd): go test ./..., go build -o bin/llm-router.exe ./cmd/router, and live stats exited 0.

## Steps

- [x] Add `profile_version`, `promoted_tasks`, and `rollback_to_static` to `AdaptiveRoutingConfig` (`internal/config/free_cloud.go`) and update `ApplyAdaptiveCanary` (`internal/proxy/adaptive.go`). (AC1)
- [x] Extend `runStats` in `cmd/router/main.go` with the **Adaptive Routing** section using `store.GetShadowSummary`. (AC2)
- [x] Add promotion & rollback tests in `internal/proxy/adaptive_test.go`, check off M16.3 in `ROADMAP.md`, rebuild `bin/llm-router.exe`, and verify `go test -v ./...` + `stats`. (AC3, AC4)

## Risks

Stale profile state on rollback; mitigated by `rollback_to_static` taking precedence over both `canary_tasks` and `promoted_tasks` in `ApplyAdaptiveCanary`.

## Out of scope

Automated online weight tuning (post-M16).

## Notes

User approval: "Please loop through milestone 16. Here, not using Codex usage, use the LLM router proxy including anti-gravity usage."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 11:04 UTC, Gemini (review: pass): Independent review passed: rollback_to_static takes precedence, llm-router stats prints Adaptive Routing cleanly, and all Go tests pass. [reviewer: 7b22c337-92df-4cad-99b4-bfcfb2254ea6]
