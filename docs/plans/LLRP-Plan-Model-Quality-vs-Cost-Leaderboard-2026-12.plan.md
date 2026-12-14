---
id: LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12
title: Plan - Feature: Model Quality vs Cost Leaderboard
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12
devTicketKey: LLRP:LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12
agent: Codex
---

# LLRP-Plan-Model-Quality-vs-Cost-Leaderboard-2026-12

## Summary
Add a Model Quality vs. Cost leaderboard to `/dashboard` comparing pass rate, latency, and USD saved per model/provider.

## Context
- `GetEvalSummary` in `internal/storage/eval_store.go` already aggregates `eval_runs` by model (`Runs`, `Passed`, `PassRate`, `AvgLatencyMs`).
- `ROADMAP.md` M24.3 requires a `/dashboard` view comparing pass rate, p95/avg latency, and `$` saved per model/provider.

## Acceptance criteria
- [ ] AC1: `/dashboard` renders a "Model Quality vs. Cost Leaderboard" section showing model, eval runs, pass rate, latency, and USD saved.
- [ ] AC2: Dashboard handler tests verify the leaderboard section renders with eval and savings data.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M24.3 is checked off.

## Steps
- [ ] Inspect `internal/proxy/dashboard.go` and `internal/storage/eval_store.go` to wire `GetEvalSummary` into the dashboard data model.
- [ ] Add the leaderboard table to the `/dashboard` HTML template.
- [ ] Add/update unit tests in `internal/proxy/` verifying `/dashboard` renders the leaderboard.
- [ ] Run `go test ./...` and `go build`.
- [ ] Check off M24.3 in `ROADMAP.md`.

## Risks
- Empty `eval_runs` table on fresh installs; handle gracefully with an empty-state row.

## Out of scope
- Live remote LLM calls from the dashboard handler.
