---
title: Plan - Feature: Cross-Repo Savings Ledger
ticket: local://LLRP:LLRP-Plan-Cross-Repo-Savings-Ledger-2026-12
status: shipped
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
reviewedBy: Codex
reviewVerdict: warn
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 2ddc2f16131a799fda5033a8f02cccbaa27a990901e5661f1a41c99c9f76f1be
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/108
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

- [x] `llm-router report --weekly` aggregates 7-day savings per repo/project via `GetProjectStats`. verified: gpt-6.3-astra WARN (empty JSON array fixed) and go test ./... passed
- [x] Supports `md` (Markdown digest + per-project table), `csv`, and `json` output formats. verified: gpt-6.3-astra WARN (empty JSON array fixed) and go test ./... passed
- [x] `cmd/router/report_test.go`, `go test ./...`, and `go build` pass. verified: gpt-6.3-astra WARN (empty JSON array fixed) and go test ./... passed

## Steps

- [x] Add `RunWeeklyReport` to `cmd/router/report.go`. verified: go test ./... and go build passed
- [x] Wire `--weekly` flag into `runReport` in `cmd/router/main.go`. verified: go test ./... and go build passed
- [x] Add `TestRunWeeklyReport` in `cmd/router/report_test.go`. verified: go test ./... and go build passed
- [x] Run `go test ./...` and `go build`. verified: go test ./... and go build passed

## Risks

- Empty telemetry windows should render a valid zero-row summary rather than failing.

## Out of scope

- Changing SQLite schema or `GetProjectStats` query structure.

## Notes

Milestone 34.1 (`ROADMAP.md` line 258).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-20 09:56 UTC, Codex (review: warn): All formats, aggregation, sorting, and 350L limit verified; empty JSON projects array fixed [reviewer: gpt-6.3-astra]
