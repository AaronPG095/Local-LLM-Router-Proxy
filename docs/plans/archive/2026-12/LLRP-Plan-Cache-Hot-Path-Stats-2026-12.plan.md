---
title: Plan - Feature: Cache Hot-Path Stats
ticket: local://LLRP:LLRP-Plan-Cache-Hot-Path-Stats-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cache-Hot-Path-Stats-2026-12
agent: Codex
branch: feat/m37-1-stats-cache
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 266036d6be5be1590f04a11ca011d75de51f243b4bb3a0c32cfff2b65899490b
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/119
---
# Cache Hot-Path Stats

## Summary

Add lightweight TTL-cached readers for hot-path shadow/provider/eval stats in `internal/proxy/stats_cache.go` (default 15s TTL) so expanded free-pool requests stop running 3+ historical SQLite aggregate queries before every upstream dispatch.

## Context

- `internal/proxy/openai.go:119-154` calls `GetShadowSummary`, `GetProviderStats`, and `GetEvalSummary` synchronously per free-pool request.

## Open questions

None.

## Acceptance criteria

- [x] `statsCache` caches `ShadowSummary`, `ProviderStats`, and `EvalPassRates` with a configurable TTL (default 15s) and thread-safe `sync.RWMutex`. verified: gpt-6.3-astra PASS and go test ./internal/proxy passed
- [x] `internal/proxy/openai.go` reads cached stats instead of hitting SQLite on every free-pool request (keeping `openai.go <= 350` lines). verified: gpt-6.3-astra PASS and go test ./internal/proxy passed
- [x] Unit test in `internal/proxy/stats_cache_test.go` verifies TTL cache hits and expiry refresh, and `go test ./internal/proxy` passes. verified: gpt-6.3-astra PASS and go test ./internal/proxy passed

## Steps

- [x] Add `internal/proxy/stats_cache.go` with TTL caching for shadow/provider/eval stats. verified: go test ./internal/proxy passed
- [x] Wire `statsCache` into `internal/proxy/proxy.go` and `internal/proxy/openai.go`. verified: go test ./internal/proxy passed
- [x] Add `internal/proxy/stats_cache_test.go`. verified: go test ./internal/proxy passed
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy passed

## Risks

- Cached stats lag by up to 15s, which is acceptable for bandit/shadow routing decisions and avoids DB contention.

## Out of scope

- Changing SQLite schema or historical query definitions.

## Notes

Milestone 37.1 (`docs/ROADMAP.md`). Clears P1 per-request DB overhead finding.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 17:45 UTC, Codex (review: pass): statsCache 15s routing + 5s metrics TTLs, safe locking, defensive copies, and 338L/328L caps verified [reviewer: gpt-6.3-astra]
