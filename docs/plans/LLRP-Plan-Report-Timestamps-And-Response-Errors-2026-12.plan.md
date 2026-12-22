---
title: Plan - Feature: Report Timestamps And Response Errors
ticket: local://LLRP:LLRP-Plan-Report-Timestamps-And-Response-Errors-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Report-Timestamps-And-Response-Errors-2026-12
agent: Codex
branch: feat/m35-2-report-timestamps-response-errors
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
---
# Report Timestamps And Response Errors

## Summary

Fix two findings from the `2026-12-22` `repo-health` audit: (1) standardize monthly and weekly `report` queries in `cmd/router/report.go` to Unix milliseconds (matching `requests_log.ts_utc`) with upper bounds, and (2) buffer/read non-streaming upstream responses in `internal/proxy/openai.go` before committing HTTP status `200`.

## Context

- `internal/proxy/openai.go:323` writes `ts_utc` as Unix milliseconds; `cmd/router/report.go:30-60` queries Unix seconds.
- `internal/proxy/openai.go:274,290-302` calls `w.WriteHeader(resp.StatusCode)` before `io.ReadAll(resp.Body)`.

## Open questions

None.

## Acceptance criteria

- [ ] `RunReport` and `RunWeeklyReport` query `requests_log.ts_utc` using Unix milliseconds (`UnixMilli()`) with inclusive lower and upper bounds.
- [ ] `cmd/router/report_test.go` fixtures use Unix milliseconds and verify exclusion of out-of-window and future-dated records.
- [ ] Non-streaming upstream body read errors in `internal/proxy/openai.go` return HTTP `502` instead of committing `200`, and `go test ./cmd/router ./internal/proxy` passes.

## Steps

- [ ] Update `RunReport` and `RunWeeklyReport` in `cmd/router/report.go` (and `GetProjectStats` upper bound in `internal/storage/project_stats.go` if needed).
- [ ] Update `cmd/router/report_test.go` fixtures to Unix milliseconds with future-dated exclusion test.
- [ ] Buffer non-streaming upstream body before `w.WriteHeader` in `internal/proxy/openai.go`.
- [ ] Run `go test ./cmd/router ./internal/proxy ./internal/storage`.

## Risks

- Very large non-streaming bodies should remain bounded or streamed safely if needed; keep `internal/proxy/openai.go <= 350` lines.

## Out of scope

- Changing `requests_log.ts_utc` column units in SQLite.

## Notes

Milestone 35.2 (`docs/ROADMAP.md`). Addresses P0 timestamp mismatch and P1 non-streaming response-commit bug.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
