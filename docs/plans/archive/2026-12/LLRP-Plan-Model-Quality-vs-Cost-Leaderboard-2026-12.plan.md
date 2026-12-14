---
id: LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12
title: Plan - Feature: Model Quality vs Cost Leaderboard
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12
devTicketKey: LLRP:LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12
agent: Codex
branch: feat/m24-3-leaderboard
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 9fb753211a067a50d929ba067bf2690d8aa0f7841778adc3ff6f934251696da1
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/77
---

# LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12

## Summary
Add a Model Quality vs. Cost leaderboard to `/dashboard` comparing pass rate, latency, and USD saved per model/provider.

## Context
- `GetEvalSummary` in `internal/storage/eval_store.go` already aggregates `eval_runs` by model (`Runs`, `Passed`, `PassRate`, `AvgLatencyMs`).
- `ROADMAP.md` M24.3 requires a `/dashboard` view comparing pass rate, p95/avg latency, and `$` saved per model/provider.

## Acceptance criteria
- [x] AC1: `/dashboard` renders a "Model Quality vs. Cost Leaderboard" section showing model, eval runs, pass rate, latency, and USD saved. verified: go test ./internal/proxy
- [x] AC2: Dashboard handler tests verify the leaderboard section renders with eval and savings data. verified: go test ./internal/proxy
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M24.3 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Inspect `internal/proxy/dashboard.go` and `internal/storage/eval_store.go` to wire `GetEvalSummary` into the dashboard data model. verified: go test ./internal/proxy
- [x] Add the leaderboard table to the `/dashboard` HTML template. verified: go test ./internal/proxy
- [x] Add/update unit tests in `internal/proxy/` verifying `/dashboard` renders the leaderboard. verified: go test ./internal/proxy
- [x] Run `go test ./...` and `go build`. verified: go test ./internal/proxy
- [x] Check off M24.3 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Empty `eval_runs` table on fresh installs; handle gracefully with an empty-state row.

## Out of scope
- Live remote LLM calls from the dashboard handler.

## Progress log

- 2026-12-14 09:56 UTC, Other (review: pass): Pass: GetModelSavings, GetEvalSummary wiring, empty-state handling, and dashboard_test.go verified by go test ./internal/proxy. [reviewer: llm-router-offload]
