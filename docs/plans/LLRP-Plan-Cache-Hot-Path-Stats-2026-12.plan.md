---
title: Plan - Feature: Cache Hot-Path Stats
ticket: local://LLRP:LLRP-Plan-Cache-Hot-Path-Stats-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cache-Hot-Path-Stats-2026-12
agent: Codex
---
# Cache Hot-Path Stats

## Summary

Add lightweight TTL-cached readers for hot-path shadow/provider/eval stats in `internal/proxy/stats_cache.go` (default 15s TTL) so expanded free-pool requests stop running 3+ historical SQLite aggregate queries before every upstream dispatch.

## Context

- `internal/proxy/openai.go:119-154` calls `GetShadowSummary`, `GetProviderStats`, and `GetEvalSummary` synchronously per free-pool request.

## Open questions

None.

## Acceptance criteria

- [ ] `statsCache` caches `ShadowSummary`, `ProviderStats`, and `EvalPassRates` with a configurable TTL (default 15s) and thread-safe `sync.RWMutex`.
- [ ] `internal/proxy/openai.go` reads cached stats instead of hitting SQLite on every free-pool request (keeping `openai.go <= 350` lines).
- [ ] Unit test in `internal/proxy/stats_cache_test.go` verifies TTL cache hits and expiry refresh, and `go test ./internal/proxy` passes.

## Steps

- [ ] Add `internal/proxy/stats_cache.go` with TTL caching for shadow/provider/eval stats.
- [ ] Wire `statsCache` into `internal/proxy/proxy.go` and `internal/proxy/openai.go`.
- [ ] Add `internal/proxy/stats_cache_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.

## Risks

- Cached stats lag by up to 15s, which is acceptable for bandit/shadow routing decisions and avoids DB contention.

## Out of scope

- Changing SQLite schema or historical query definitions.

## Notes

Milestone 37.1 (`docs/ROADMAP.md`). Clears P1 per-request DB overhead finding.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
