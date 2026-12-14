---
id: LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12
title: Plan - Feature: Monthly Savings Report and Budget Alerts
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12
devTicketKey: LLRP:LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12
agent: Codex
---

# LLRP-Plan-Monthly-Savings-Report-And-Budget-Alerts-2026-12

## Summary
Add `llm-router report --month YYYY-MM` (Markdown/CSV) and webhook/toast budget alert dispatch when budgets cross `soft_warn_pct`.

## Context
- `ROADMAP.md` M25.3 requires `llm-router report --month YYYY-MM` (Markdown/CSV) and Windows toast / webhook alerts when budgets cross `soft_warn_pct`.

## Acceptance criteria
- [ ] AC1: `llm-router report --month YYYY-MM [--format md|csv]` queries `requests_log` for that month and prints a Markdown or CSV summary of requests, cost, and USD saved.
- [ ] AC2: `internal/budget` (or `internal/telemetry`) includes a webhook/alert helper that sends a JSON POST to a configured webhook URL when `soft_warn_pct` is crossed, tested with `httptest.NewServer`.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M25.3 is checked off.

## Steps
- [ ] Add `cmd/router/report.go` + wire `report` subcommand in `cmd/router/main.go`.
- [ ] Add `internal/budget/alert.go` for webhook alert dispatch on `soft_warn_pct`.
- [ ] Add unit tests in `cmd/router/report_test.go` and `internal/budget/alert_test.go`.
- [ ] Run `go test ./...` and `go build`.
- [ ] Check off M25.3 in `ROADMAP.md`.

## Risks
- Empty `requests_log` for a requested month; render zeroed summary cleanly.

## Out of scope
- Interactive email/Slack OAuth integrations.
