---
id: LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12
title: Plan - Feature: Live ShadowJudge and Budget Alert Hooks
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12
devTicketKey: LLRP:LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12
agent: Codex
---

# LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12

## Summary
Wire `ShadowJudge` into `proxy.Server` so 5% of live free-pool non-streaming responses are sampled asynchronously, and wire `SendWebhookAlert` into `budget.Guard` when `soft_warn_pct` is crossed.

## Context
- `ROADMAP.md` M29.2 requires triggering `ShadowJudge.SampleAndEvaluate` on 5% of live free-pool responses and `SendWebhookAlert` on `budget.Guard` `soft_warn_pct`.

## Acceptance criteria
- [ ] AC1: `proxy.Server` holds `shadowJudge *ShadowJudge` (initialized in `NewServer` with `0.05` sample rate) and invokes `SampleAndEvaluate` on non-streaming free-pool responses.
- [ ] AC2: `budget.Guard` supports `AlertWebhookURL` (or `BudgetsConfig.AlertWebhookURL`) and asynchronously calls `SendWebhookAlert` when `soft_warn_pct` is crossed.
- [ ] AC3: Unit tests in `internal/proxy/` and `internal/budget/` verify both hooks, `go test ./...` and `go build` pass, and `ROADMAP.md` M29.2 is checked off.

## Steps
- [ ] Inspect `internal/proxy/proxy.go`, `internal/proxy/openai.go`, `internal/budget/guard.go`, and `internal/config/config.go`.
- [ ] Wire `ShadowJudge` into `proxy.Server` and `SendWebhookAlert` into `budget.Guard`.
- [ ] Add unit tests in `internal/proxy/` and `internal/budget/`.
- [ ] Run `go test ./internal/proxy ./internal/budget` and `go build`.
- [ ] Check off M29.2 in `ROADMAP.md`.

## Risks
- Non-blocking webhook dispatch; run `SendWebhookAlert` in a goroutine with short timeout so `budget.Guard.Check` stays fast.

## Out of scope
- Windows desktop toast UI notifications.
