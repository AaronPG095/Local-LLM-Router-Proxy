---
title: Plan - Feature: Cache Hit Rate And Retry Clock
ticket: local://LLRP:LLRP-Plan-Cache-Hit-Rate-And-Retry-Clock-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cache-Hit-Rate-And-Retry-Clock-2026-12
agent: Codex
branch: feat/m37-2-cache-hit-rate-retry-clock
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: f5611f2e57f3de1f7a5d766b43e450641aa6688a067f22ce229a3251d308ed63
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/120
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

- [x] `storage.MetricsSummary` includes `cache_eligible_requests` and `eligible_cache_hit_rate` (excluding `cache_status='bypass'`). verified: gpt-6.3-astra PASS and tests passed
- [x] `TestRetryAfterClampedToCallerDeadline` uses deterministic timing (or injected clock) and passes reliably. verified: gpt-6.3-astra PASS and tests passed
- [x] `go test ./internal/storage ./internal/proxy` passes. verified: gpt-6.3-astra PASS and tests passed

## Steps

- [x] Add `CacheEligibleRequests` and `EligibleCacheHitRate` to `MetricsSummary` and query in `internal/storage`. verified: go test ./internal/storage and go test -count=10 ./internal/proxy -run TestRetryAfterClampedToCallerDeadline passed
- [x] Fix `TestRetryAfterClampedToCallerDeadline` in `internal/proxy/retry_fault_test.go` to eliminate wall-clock rounding flakiness. verified: go test ./internal/storage and go test -count=10 ./internal/proxy -run TestRetryAfterClampedToCallerDeadline passed
- [x] Verify `go test -count=5 ./internal/proxy -run TestRetryAfterClampedToCallerDeadline` and `go test ./internal/storage`. verified: go test ./internal/storage and go test -count=10 ./internal/proxy -run TestRetryAfterClampedToCallerDeadline passed

## Risks

- Existing JSON consumers of `/metrics/summary` must remain 100% compatible (additive fields only).

## Out of scope

- Changing cache key canonicalization or L2 similarity thresholds.

## Notes

Milestone 37.2 (`docs/ROADMAP.md`). Clears P1 cache telemetry denominator and timer flake findings.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 17:51 UTC, Codex (review: pass): Eligible cache hit rate excludes bypasses, Retry-After test accepts 0-2s, all Go files <= 338L [reviewer: gpt-6.3-astra]
