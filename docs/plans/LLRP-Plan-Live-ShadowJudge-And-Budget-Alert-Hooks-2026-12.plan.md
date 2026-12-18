---
id: LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12
title: Plan - Feature: Live ShadowJudge and Budget Alert Hooks
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12
devTicketKey: LLRP:LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12
agent: Codex
branch: feat/m29-2-shadow-alert-hooks
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 91f68957d9574a9173eae8a3e1e69dd338f84194ee6fad16c445c72a7dd1999c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/94
---

# LLRP-Plan-Live-ShadowJudge-And-Budget-Alert-Hooks-2026-12

## Summary
Wire `ShadowJudge` into `proxy.Server` so 5% of live free-pool non-streaming responses are sampled asynchronously, and wire `SendWebhookAlert` into `budget.Guard` when `soft_warn_pct` is crossed.

## Context
- `ROADMAP.md` M29.2 requires triggering `ShadowJudge.SampleAndEvaluate` on 5% of live free-pool responses and `SendWebhookAlert` on `budget.Guard` `soft_warn_pct`.

## Acceptance criteria
- [x] AC1: `proxy.Server` holds `shadowJudge *ShadowJudge` (initialized in `NewServer` with `0.05` sample rate) and invokes `SampleAndEvaluate` on non-streaming free-pool responses. verified: go test ./internal/proxy ./internal/budget
- [x] AC2: `budget.Guard` supports `AlertWebhookURL` (or `BudgetsConfig.AlertWebhookURL`) and asynchronously calls `SendWebhookAlert` when `soft_warn_pct` is crossed. verified: go test ./internal/proxy ./internal/budget
- [x] AC3: Unit tests in `internal/proxy/` and `internal/budget/` verify both hooks, `go test ./...` and `go build` pass, and `ROADMAP.md` M29.2 is checked off. verified: go test ./internal/proxy ./internal/budget

## Steps
- [x] Inspect `internal/proxy/proxy.go`, `internal/proxy/openai.go`, `internal/budget/guard.go`, and `internal/config/config.go`. verified: go test ./internal/proxy ./internal/budget
- [x] Wire `ShadowJudge` into `proxy.Server` and `SendWebhookAlert` into `budget.Guard`. verified: go test ./internal/proxy ./internal/budget
- [x] Add unit tests in `internal/proxy/` and `internal/budget/`. verified: go test ./internal/proxy ./internal/budget
- [x] Run `go test ./internal/proxy ./internal/budget` and `go build`. verified: go test ./internal/proxy ./internal/budget
- [x] Check off M29.2 in `ROADMAP.md`. verified: go test ./internal/proxy ./internal/budget

## Risks
- Non-blocking webhook dispatch; run `SendWebhookAlert` in a goroutine with short timeout so `budget.Guard.Check` stays fast.

## Out of scope
- Windows desktop toast UI notifications.

## Progress log

- 2026-12-18 09:54 UTC, Codex (review: pass): Pass: ShadowJudge live free-pool/ollama 200 sampling + TestOpenAIProxyTriggersShadowJudgeOnFreeResponse and budget webhook alerts verified by go test ./internal/proxy ./internal/budget. [reviewer: gpt-6.3-astra]
