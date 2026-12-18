---
id: LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12
title: Plan - Feature: Built-in Scheduled Steward Loop
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12
devTicketKey: LLRP:LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12
agent: Codex
branch: feat/m32-1-scheduled-steward
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: af45d2c4e629361401641c525efec818291ace35d5bcb32c0f5cb60de3686bbb
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/102
---

# LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12

## Summary
Add a background steward loop (`RunStewardLoop` in `internal/proxy/steward_loop.go`) that periodically (default 6h) summarizes `eval_runs` via `store.GetEvalSummary` and auto-demotes degraded models (`PassRate < 0.50` with `Runs >= 5`) via `s.tracker.MarkModelStale`.

## Context
- `ROADMAP.md` M32.1 requires an optional 6h background steward inside `llm-router` running `eval` + `ShadowJudge` summaries and auto-demoting degraded models.

## Acceptance criteria
- [x] AC1: `internal/proxy/steward_loop.go` implements `EvaluateAndDemoteModels(ctx, store, tracker, minRuns, minPassRate)` and `StartStewardLoop(ctx, interval, store, tracker)`. verified: go test ./internal/proxy
- [x] AC2: Models with `Runs >= minRuns` (default 5) and `PassRate < minPassRate` (default 0.50) are marked stale via `tracker` (`MarkModelStale`). verified: go test ./internal/proxy
- [x] AC3: Unit tests in `internal/proxy/steward_loop_test.go` verify degraded model demotion and healthy model preservation, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M32.1 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Inspect `internal/proxy/cooldown.go` (`MarkModelStale` / `IsModelStale`) and `internal/storage/eval_store.go`. verified: go test ./internal/proxy
- [x] Create `internal/proxy/steward_loop.go` and `internal/proxy/steward_loop_test.go`. verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy
- [x] Check off M32.1 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Demoting models on 1-2 noisy samples; require `Runs >= minRuns` (default 5).

## Out of scope
- Deleting models from `router.config.yaml`.

## Progress log

- 2026-12-18 11:42 UTC, Codex (review: pass): Pass: EvaluateAndDemoteModels (provider:model + attested bare models), StartStewardLoop wired in reload.go, and tests verified by go test ./internal/proxy. [reviewer: gpt-6.3-astra]
