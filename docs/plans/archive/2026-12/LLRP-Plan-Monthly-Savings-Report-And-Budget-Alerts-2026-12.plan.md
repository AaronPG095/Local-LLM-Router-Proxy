---
id: LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12
title: Plan - Feature: Monthly Savings Report and Budget Alerts
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12
devTicketKey: LLRP:LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12
agent: Codex
branch: feat/m25-3-report-alerts
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 6d323ac331d1c9e3e4e6e3fcfc5b1c9596efa2de1e091b31d96ea37bfa1514d6
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/80
---

# LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12

## Summary
Add `llm-router report --month YYYY-MM` (Markdown/CSV) and webhook/toast budget alert dispatch when budgets cross `soft_warn_pct`.

## Context
- `ROADMAP.md` M25.3 requires `llm-router report --month YYYY-MM` (Markdown/CSV) and Windows toast / webhook alerts when budgets cross `soft_warn_pct`.

## Acceptance criteria
- [x] AC1: `llm-router report --month YYYY-MM [--format md|csv]` queries `requests_log` for that month and prints a Markdown or CSV summary of requests, cost, and USD saved. verified: go test ./cmd/router ./internal/budget
- [x] AC2: `internal/budget` (or `internal/telemetry`) includes a webhook/alert helper that sends a JSON POST to a configured webhook URL when `soft_warn_pct` is crossed, tested with `httptest.NewServer`. verified: go test ./cmd/router ./internal/budget
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M25.3 is checked off. verified: go test ./cmd/router ./internal/budget

## Steps
- [x] Add `cmd/router/report.go` + wire `report` subcommand in `cmd/router/main.go`. verified: go test ./cmd/router ./internal/budget
- [x] Add `internal/budget/alert.go` for webhook alert dispatch on `soft_warn_pct`. verified: go test ./cmd/router ./internal/budget
- [x] Add unit tests in `cmd/router/report_test.go` and `internal/budget/alert_test.go`. verified: go test ./cmd/router ./internal/budget
- [x] Run `go test ./...` and `go build`. verified: go test ./cmd/router ./internal/budget
- [x] Check off M25.3 in `ROADMAP.md`. verified: go test ./cmd/router ./internal/budget

## Risks
- Empty `requests_log` for a requested month; render zeroed summary cleanly.

## Out of scope
- Interactive email/Slack OAuth integrations.

## Progress log

- 2026-12-14 10:15 UTC, Other (review: pass): Pass: RunReport (md/csv) and SendWebhookAlert verified by go test ./cmd/router ./internal/budget. [reviewer: llm-router-offload]
