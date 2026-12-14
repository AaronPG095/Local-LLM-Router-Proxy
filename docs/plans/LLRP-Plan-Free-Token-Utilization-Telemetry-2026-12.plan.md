---
id: LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12
title: Plan - Feature: Free-Token Utilization Telemetry
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12
devTicketKey: LLRP:LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12
agent: Codex
---

# LLRP-Plan-Free-Token-Utilization-Telemetry-2026-12

## Summary
Track `free_pool_utilization_pct` and fallback-to-paid reasons in `/metrics/summary` and `/dashboard` so paid-tier leaks are immediately visible.

## Context
- `ROADMAP.md` M26.2 requires tracking `free_pool_utilization_pct` and fallback-to-paid reasons in `/metrics/summary` and `/dashboard`.

## Acceptance criteria
- [ ] AC1: `MetricsSummary` in `internal/storage/metrics_store.go` includes `FreePoolUtilizationPct float64` (percentage of requests routed with `cost_usd == 0` or free/local providers) and `PaidFallbackCount int64` (requests where `fallback_used = 1` and `cost_usd > 0`).
- [ ] AC2: `/metrics/summary` JSON and `/dashboard` HTML surface `free_pool_utilization_pct` and `paid_fallback_count`.
- [ ] AC3: Unit tests verify `FreePoolUtilizationPct` and `PaidFallbackCount` calculation, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.2 is checked off.

## Steps
- [ ] Update `MetricsSummary` and `GetMetricsSummary` in `internal/storage/metrics_store.go`.
- [ ] Surface `FreePoolUtilizationPct` and `PaidFallbackCount` in `/dashboard` (`internal/proxy/dashboard_html.go`).
- [ ] Add unit tests in `internal/storage/` and/or `internal/proxy/`.
- [ ] Run `go test ./internal/storage ./internal/proxy` and `go build`.
- [ ] Check off M26.2 in `ROADMAP.md`.

## Risks
- Zero-request division by zero; guard `totalRequests == 0` -> `0.0`.

## Out of scope
- Retroactive backfill of historical JSONL logs.
