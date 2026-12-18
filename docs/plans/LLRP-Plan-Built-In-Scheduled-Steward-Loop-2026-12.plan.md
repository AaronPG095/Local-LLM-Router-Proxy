---
id: LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12
title: Plan - Feature: Built-in Scheduled Steward Loop
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12
devTicketKey: LLRP:LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12
agent: Codex
---

# LLRP-Plan-Built-In-Scheduled-Steward-Loop-2026-12

## Summary
Add a background steward loop (`RunStewardLoop` in `internal/proxy/steward_loop.go`) that periodically (default 6h) summarizes `eval_runs` via `store.GetEvalSummary` and auto-demotes degraded models (`PassRate < 0.50` with `Runs >= 5`) via `s.tracker.MarkModelStale`.

## Context
- `ROADMAP.md` M32.1 requires an optional 6h background steward inside `llm-router` running `eval` + `ShadowJudge` summaries and auto-demoting degraded models.

## Acceptance criteria
- [ ] AC1: `internal/proxy/steward_loop.go` implements `EvaluateAndDemoteModels(ctx, store, tracker, minRuns, minPassRate)` and `StartStewardLoop(ctx, interval, store, tracker)`.
- [ ] AC2: Models with `Runs >= minRuns` (default 5) and `PassRate < minPassRate` (default 0.50) are marked stale via `tracker` (`MarkModelStale`).
- [ ] AC3: Unit tests in `internal/proxy/steward_loop_test.go` verify degraded model demotion and healthy model preservation, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M32.1 is checked off.

## Steps
- [ ] Inspect `internal/proxy/cooldown.go` (`MarkModelStale` / `IsModelStale`) and `internal/storage/eval_store.go`.
- [ ] Create `internal/proxy/steward_loop.go` and `internal/proxy/steward_loop_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M32.1 in `ROADMAP.md`.

## Risks
- Demoting models on 1-2 noisy samples; require `Runs >= minRuns` (default 5).

## Out of scope
- Deleting models from `router.config.yaml`.
