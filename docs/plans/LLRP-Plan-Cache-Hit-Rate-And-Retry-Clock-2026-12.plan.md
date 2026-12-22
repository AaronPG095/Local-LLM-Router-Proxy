---
title: Plan - Feature: Cache Hit Rate And Retry Clock
ticket: local://LLRP:LLRP-Plan-Cache-Hit-Rate-And-Retry-Clock-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cache-Hit-Rate-And-Retry-Clock-2026-12
agent: Codex
---
# Cache Hit Rate And Retry Clock

## Summary

Expose `cache_eligible_requests` and `eligible_cache_hit_rate` alongside existing fields in `storage.MetricsSummary` (`/metrics/summary`) so bypassed requests no longer understate cache hit rate, and make `TestRetryAfterClampedToCallerDeadline` deterministic using an injected/tolerant clock assertion.

## Context

- Live telemetry showed `cache_hit_rate: 1.1%` because bypassed requests (free-cloud, extract, etc.) share the denominator.
- `internal/proxy/retry_fault_test.go:136` flakes under CPU load when `Retry-After` rounds up to `"2"` seconds.

## Open questions

None.

## Acceptance criteria

- [ ] `storage.MetricsSummary` includes `cache_eligible_requests` and `eligible_cache_hit_rate` (excluding `cache_status='bypass'`).
- [ ] `TestRetryAfterClampedToCallerDeadline` uses deterministic timing (or injected clock) and passes reliably.
- [ ] `go test ./internal/storage ./internal/proxy` passes.

## Steps

- [ ] Add `CacheEligibleRequests` and `EligibleCacheHitRate` to `MetricsSummary` and query in `internal/storage`.
- [ ] Fix `TestRetryAfterClampedToCallerDeadline` in `internal/proxy/retry_fault_test.go` to eliminate wall-clock rounding flakiness.
- [ ] Verify `go test -count=5 ./internal/proxy -run TestRetryAfterClampedToCallerDeadline` and `go test ./internal/storage`.

## Risks

- Existing JSON consumers of `/metrics/summary` must remain 100% compatible (additive fields only).

## Out of scope

- Changing cache key canonicalization or L2 similarity thresholds.

## Notes

Milestone 37.2 (`docs/ROADMAP.md`). Clears P1 cache telemetry denominator and timer flake findings.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
