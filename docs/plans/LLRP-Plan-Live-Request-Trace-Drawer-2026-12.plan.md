---
id: LLRP-Plan-Live-Request-Trace-Drawer-2026-12
title: Plan - Feature: Live Request Trace Drawer and Paid-Leak Drilldown
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Live-Request-Trace-Drawer-2026-12
devTicketKey: LLRP:LLRP-Plan-Live-Request-Trace-Drawer-2026-12
agent: Codex
---

# LLRP-Plan-Live-Request-Trace-Drawer-2026-12

## Summary
Add a clickable Request Trace Drawer & Paid-Leak Drilldown in `/dashboard` showing cache status, latency breakdown (`TTFBMs`, `TotalMs`, `ProxyOverheadMs`), cost/savings, and a one-click free-only YAML rule snippet generator.

## Context
- `ROADMAP.md` M30.3 requires a clickable request inspector in `/dashboard` showing cache miss reason, latency breakdown, and one-click free-only rule generator.

## Acceptance criteria
- [ ] AC1: `/dashboard` renders clickable rows in Recent Requests that open a Request Trace Drawer displaying request ID, model/provider, cache status, latency breakdown, cost/savings, and a generated free-only YAML rule snippet.
- [ ] AC2: `internal/proxy/dashboard_test.go` verifies `/dashboard` includes the trace drawer (`Request Trace Drawer` / `trace-drawer`) and `/api/dashboard` returns `recent_requests` with latency/cache/cost fields.
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M30.3 is checked off.

## Steps
- [ ] Add Request Trace Drawer + Paid-Leak Drilldown UI & JS to `internal/proxy/dashboard_html.go`.
- [ ] Add/update unit test in `internal/proxy/dashboard_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M30.3 in `ROADMAP.md`.

## Risks
- XSS in rendered request fields; use `textContent` (never `innerHTML` with untrusted request fields) in the trace drawer.

## Out of scope
- Storing full prompt/response bodies in `requests_log`.
