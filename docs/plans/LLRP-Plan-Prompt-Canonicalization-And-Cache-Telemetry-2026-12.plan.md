---
id: LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12
title: Plan - Feature: Prompt Canonicalization and Per-Task Cache Telemetry
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12
devTicketKey: LLRP:LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12
agent: Codex
branch: feat/m31-2-canonical-cache-telemetry
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 8d08c0a7c8f432bbec01b792f8c4c197005e597176bac872f503352aefb33f42
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/100
---

# LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12

## Summary
Add `CanonicalizePrompt(text string) string` in `internal/cache/` to strip volatile ISO timestamps and UUIDs before L1/L2 hashing, and expose per-rule/task cache hit rates in `/api/dashboard` (`GetCacheStatsByRule`).

## Context
- `ROADMAP.md` M31.2 requires stripping volatile timestamps/UUIDs before L1/L2 hashing and exposing per-task hit rates in `/dashboard`.

## Acceptance criteria
- [x] AC1: `internal/cache/canonicalize.go` implements `CanonicalizePrompt(text string) string` replacing ISO-8601 timestamps and UUIDs with `<TIMESTAMP>` / `<UUID>`, wired into `LookupRequest.exactKey()` and `TrigramEmbedder.Embed`. verified: go test ./internal/cache ./internal/storage ./internal/proxy
- [x] AC2: `internal/storage/metrics_store.go` adds `GetCacheStatsByRule(ctx, sinceUTC)` returning per-rule request count, cache hits, and hit rate, exposed in `/api/dashboard` as `cache_stats_by_rule`. verified: go test ./internal/cache ./internal/storage ./internal/proxy
- [x] AC3: Unit tests verify canonicalization + per-rule cache hit stats, `go test ./internal/cache ./internal/storage ./internal/proxy` and `go build` pass, and `ROADMAP.md` M31.2 is checked off. verified: go test ./internal/cache ./internal/storage ./internal/proxy

## Steps
- [x] Create `internal/cache/canonicalize.go` + `canonicalize_test.go` and wire into `exactKey()` / `TrigramEmbedder.Embed`. verified: go test ./internal/cache ./internal/storage ./internal/proxy
- [x] Add `GetCacheStatsByRule` to `internal/storage/metrics_store.go` and expose in `internal/proxy/dashboard.go`. verified: go test ./internal/cache ./internal/storage ./internal/proxy
- [x] Run `go test ./internal/cache ./internal/storage ./internal/proxy` and `go build`. verified: go test ./internal/cache ./internal/storage ./internal/proxy
- [x] Check off M31.2 in `ROADMAP.md`. verified: go test ./internal/cache ./internal/storage ./internal/proxy

## Risks
- Over-aggressive regex matching normal numbers; restrict to standard ISO-8601 timestamps and 8-4-4-4-12 UUIDs.

## Out of scope
- Stripping arbitrary user-provided IDs without UUID format.

## Progress log

- 2026-12-18 11:29 UTC, Codex (review: pass): Pass: L2 CanonicalizePrompt, exact L1 preserved, GetCacheStatsByRule, and /api/dashboard exposure verified by go test ./internal/cache ./internal/storage ./internal/proxy. [reviewer: gpt-6.3-astra]
