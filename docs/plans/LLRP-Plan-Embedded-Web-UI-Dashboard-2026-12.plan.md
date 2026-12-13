---
title: Plan - Feature: Embedded Web UI Dashboard
ticket: local://LLRP:LLRP-Plan-Embedded-Web-UI-Dashboard-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Embedded-Web-UI-Dashboard-2026-12
agent: Gemini
branch: feat/m17-2-embedded-dashboard
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: research-02543409
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 2238f0ea6dbc5550a6a43b614422425b08cf149b7c7c7950eb054b27d6062836
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/54
---
# Embedded Web UI Dashboard

## Summary

Implement M17.2: serve a zero-dependency `go:embed` web dashboard at `http://127.0.0.1:8787/dashboard` backed by `GET /api/dashboard` and `Store.GetRecentRequests`, providing a loopback-only interactive control plane (`$` saved, `% tokens at $0`, provider headroom bars, last 50 requests table, Adaptive Routing status, 5s polling with Pause/Refresh, and Reload Config / Purge Cache / Rollback to Static actions).

## Context

- `internal/storage/sqlite.go` already provides `GetMetricsSummary` and `GetShadowSummary`; `GetRecentRequests` will query `requests_log` ordered by `ts_utc DESC`.
- `internal/proxy/reload.go` already provides loopback-only `POST /admin/reload` and `POST /admin/adaptive/rollback`, and `proxy.go` provides `DELETE /cache`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `Store.GetRecentRequests(ctx, limit)` returns recent `RequestLog` rows ordered by `ts_utc DESC` with default 50 and cap 200. verified: TestGetRecentRequests passed
- [x] AC2: `GET /dashboard` and `GET /api/dashboard` enforce loopback-only `GET`, serving the embedded UI and live JSON telemetry + adaptive status. verified: TestDashboardAndDashboardAPI passed
- [x] AC3: `go test -v ./...` and `go build` pass, and `ROADMAP.md` M17.2 is checked off. verified: go test ./... and go build passed; ROADMAP.md M17.2 checked

## Steps

- [x] Add `GetRecentRequests` to `internal/storage/sqlite.go` and `TestGetRecentRequests` to `internal/storage/sqlite_test.go` (AC1)
- [x] Create `internal/proxy/dashboard/index.html` and `internal/proxy/dashboard.go`, and register `/dashboard` and `/api/dashboard` in `internal/proxy/proxy.go` (AC2)
- [x] Add `internal/proxy/dashboard_test.go`, run `go test -v ./...` and `go build`, and check off M17.2 in `ROADMAP.md` (AC3)

## Risks

- Exposing admin/telemetry data off-machine; mitigated by strict `isLoopbackRemoteAddr` check on both `/dashboard` and `/api/dashboard`.

## Out of scope

- Native OTel OTLP exporter (M17.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 11:38 UTC, Gemini (review: pass): Store.GetRecentRequests, loopback-only /dashboard and /api/dashboard, XSS escaping, and JSON key fixes verified. [reviewer: research-02543409]
