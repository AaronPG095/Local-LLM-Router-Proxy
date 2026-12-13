---
title: Plan - Feature: Dashboard V2
ticket: local://LLRP:LLRP-Plan-Dashboard-V2-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Dashboard-V2-2026-12
agent: Gemini
branch: feat/m20-3-dashboard-v2
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 377abe3a5ce08ad825726cb4b68cf2831cd738c9c3d6b96ba1f7ac34b25815c3
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/65
---
# Dashboard V2

## Summary

Implement M20.3: add `GetProjectStats` in `internal/storage/metrics_store.go`, expose `BanditExplore`, `BanditExploit`, `PrivacyDiverts`, and `project_stats` in `/api/dashboard` (`internal/proxy/dashboard.go`), and render them in `internal/proxy/dashboard_html.go`.

## Context

- `internal/proxy/proxy.go` already tracks `banditExploreCount`, `banditExploitCount`, and `privacyDivertCount`.
- `internal/storage/metrics_store.go` already queries `requests_log`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `Store.GetProjectStats(ctx, sinceUTC)` aggregates per-project requests, tokens, estimated cost, and saved cost. verified: TestGetProjectStats passed
- [x] AC2: `/api/dashboard` and `/dashboard` display bandit explore/exploit, privacy diverts, and per-project spend. verified: TestDashboardAndDashboardAPI verified project_stats and adaptive counters
- [x] AC3: `go test ./internal/storage ./internal/proxy` and `go build` pass, and `ROADMAP.md` M20.3 is checked off. verified: go test ./internal/storage ./internal/proxy and go build passed; ROADMAP.md M20.3 checked

## Steps

- [x] Add `ProjectStats` and `GetProjectStats` to `internal/storage/metrics_store.go` and `TestGetProjectStats` to `internal/storage/sqlite_test.go` (AC1)
- [x] Update `internal/proxy/dashboard.go` and `internal/proxy/dashboard_html.go` for Dashboard v2 (AC2)
- [x] Extend `internal/proxy/dashboard_test.go`, run `go test ./internal/storage ./internal/proxy` and `go build`, and check off M20.3 in `ROADMAP.md` (AC3)

## Risks

- UI JSON key mismatch; mitigated by asserting exact JSON fields in `TestDashboardAndDashboardAPI`.

## Out of scope

- Historical time-series charts.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 20:39 UTC, Other (review: pass): GetProjectStats, Dashboard v2 UI/API fields, and test coverage verified. [reviewer: llm-router-offload]
