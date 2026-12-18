---
id: LLRP-Plan-Live-Request-Trace-Drawer-2026-12
title: Plan - Feature: Live Request Trace Drawer and Paid-Leak Drilldown
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Live-Request-Trace-Drawer-2026-12
devTicketKey: LLRP:LLRP-Plan-Live-Request-Trace-Drawer-2026-12
agent: Codex
branch: feat/m30-3-trace-drawer
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: e4794f4f572afcd03054a1ea8dba8f396a4e49d3e79700f084167788cc3ab69a
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/98
---

# LLRP-Plan-Live-Request-Trace-Drawer-2026-12

## Summary
Add a clickable Request Trace Drawer & Paid-Leak Drilldown in `/dashboard` showing cache status, latency breakdown (`TTFBMs`, `TotalMs`, `ProxyOverheadMs`), cost/savings, and a one-click free-only YAML rule snippet generator.

## Context
- `ROADMAP.md` M30.3 requires a clickable request inspector in `/dashboard` showing cache miss reason, latency breakdown, and one-click free-only rule generator.

## Acceptance criteria
- [x] AC1: `/dashboard` renders clickable rows in Recent Requests that open a Request Trace Drawer displaying request ID, model/provider, cache status, latency breakdown, cost/savings, and a generated free-only YAML rule snippet. verified: go test ./internal/proxy
- [x] AC2: `internal/proxy/dashboard_test.go` verifies `/dashboard` includes the trace drawer (`Request Trace Drawer` / `trace-drawer`) and `/api/dashboard` returns `recent_requests` with latency/cache/cost fields. verified: go test ./internal/proxy
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M30.3 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Add Request Trace Drawer + Paid-Leak Drilldown UI & JS to `internal/proxy/dashboard_html.go`. verified: go test ./internal/proxy
- [x] Add/update unit test in `internal/proxy/dashboard_test.go`. verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy
- [x] Check off M30.3 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- XSS in rendered request fields; use `textContent` (never `innerHTML` with untrusted request fields) in the trace drawer.

## Out of scope
- Storing full prompt/response bodies in `requests_log`.

## Progress log

- 2026-12-18 10:26 UTC, Codex (review: pass): Pass: Request Trace Drawer (textContent XSS-safe, showTrace/close/copy handlers wired) and dashboard_test.go verified by go test ./internal/proxy. [reviewer: gpt-6.3-astra]
