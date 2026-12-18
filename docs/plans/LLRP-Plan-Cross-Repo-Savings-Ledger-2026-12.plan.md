---
title: Plan - Feature: Cross-Repo Savings Ledger
ticket: local://LLRP:LLRP-Plan-Cross-Repo-Savings-Ledger-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cross-Repo-Savings-Ledger-2026-12
agent: Codex
branch: feat/m34-1-weekly-report
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
---
# Cross-Repo Savings Ledger

## Summary

Implement `llm-router report --weekly` (`RunWeeklyReport` in `cmd/router/report.go` + `--weekly` flag in `cmd/router/main.go`) using `store.GetProjectStats` to aggregate 7-day savings per repo/project in Markdown, CSV, or JSON format.

## Context

- `internal/storage/metrics_store.go` already provides `GetProjectStats(ctx, sinceUTC)` for per-project request, token, free-pool, and saved USD metrics.
- `cmd/router/report.go` currently implements monthly `RunReport`.

## Open questions

None.

## Acceptance criteria

- [ ] `llm-router report --weekly` aggregates 7-day savings per repo/project via `GetProjectStats`.
- [ ] Supports `md` (Markdown digest + per-project table), `csv`, and `json` output formats.
- [ ] `cmd/router/report_test.go`, `go test ./...`, and `go build` pass.

## Steps

- [ ] Add `RunWeeklyReport` to `cmd/router/report.go`.
- [ ] Wire `--weekly` flag into `runReport` in `cmd/router/main.go`.
- [ ] Add `TestRunWeeklyReport` in `cmd/router/report_test.go`.
- [ ] Run `go test ./...` and `go build`.

## Risks

- Empty telemetry windows should render a valid zero-row summary rather than failing.

## Out of scope

- Changing SQLite schema or `GetProjectStats` query structure.

## Notes

Milestone 34.1 (`ROADMAP.md` line 258).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
