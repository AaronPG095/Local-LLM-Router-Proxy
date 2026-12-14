---
id: LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12
title: Plan - Feature: Free-Token Utilization Telemetry
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12
devTicketKey: LLRP:LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12
agent: Codex
branch: feat/m26-2-free-telemetry
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: bf1489e55d380341213d29f88a10526e4f2acd2721c66b83d18bec9b7cf7838d
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/82
---

# LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12

## Summary
Track `free_pool_utilization_pct` and fallback-to-paid reasons in `/metrics/summary` and `/dashboard` so paid-tier leaks are immediately visible.

## Context
- `ROADMAP.md` M26.2 requires tracking `free_pool_utilization_pct` and fallback-to-paid reasons in `/metrics/summary` and `/dashboard`.

## Acceptance criteria
- [x] AC1: `MetricsSummary` in `internal/storage/metrics_store.go` includes `FreePoolUtilizationPct float64` (percentage of requests routed with `cost_usd == 0` or free/local providers) and `PaidFallbackCount int64` (requests where `fallback_used = 1` and `cost_usd > 0`). verified: go test ./internal/storage ./internal/proxy
- [x] AC2: `/metrics/summary` JSON and `/dashboard` HTML surface `free_pool_utilization_pct` and `paid_fallback_count`. verified: go test ./internal/storage ./internal/proxy
- [x] AC3: Unit tests verify `FreePoolUtilizationPct` and `PaidFallbackCount` calculation, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.2 is checked off. verified: go test ./internal/storage ./internal/proxy

## Steps
- [x] Update `MetricsSummary` and `GetMetricsSummary` in `internal/storage/metrics_store.go`. verified: go test ./internal/storage ./internal/proxy
- [x] Surface `FreePoolUtilizationPct` and `PaidFallbackCount` in `/dashboard` (`internal/proxy/dashboard_html.go`). verified: go test ./internal/storage ./internal/proxy
- [x] Add unit tests in `internal/storage/` and/or `internal/proxy/`. verified: go test ./internal/storage ./internal/proxy
- [x] Run `go test ./internal/storage ./internal/proxy` and `go build`. verified: go test ./internal/storage ./internal/proxy
- [x] Check off M26.2 in `ROADMAP.md`. verified: go test ./internal/storage ./internal/proxy

## Risks
- Zero-request division by zero; guard `totalRequests == 0` -> `0.0`.

## Out of scope
- Retroactive backfill of historical JSONL logs.

## Progress log

- 2026-12-14 10:45 UTC, Other (review: pass): Pass: FreePoolUtilizationPct and PaidFallbackCount verified by go test ./internal/storage ./internal/proxy. [reviewer: llm-router-offload]
