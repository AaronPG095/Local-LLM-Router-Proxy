---
id: LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12
title: Plan - Feature: Prompt Canonicalization and Per-Task Cache Telemetry
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12
devTicketKey: LLRP:LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12
agent: Codex
---

# LLRP-Plan-Prompt-Canonicalization-And-Cache-Telemetry-2026-12

## Summary
Add `CanonicalizePrompt(text string) string` in `internal/cache/` to strip volatile ISO timestamps and UUIDs before L1/L2 hashing, and expose per-rule/task cache hit rates in `/api/dashboard` (`GetCacheStatsByRule`).

## Context
- `ROADMAP.md` M31.2 requires stripping volatile timestamps/UUIDs before L1/L2 hashing and exposing per-task hit rates in `/dashboard`.

## Acceptance criteria
- [ ] AC1: `internal/cache/canonicalize.go` implements `CanonicalizePrompt(text string) string` replacing ISO-8601 timestamps and UUIDs with `<TIMESTAMP>` / `<UUID>`, wired into `LookupRequest.exactKey()` and `TrigramEmbedder.Embed`.
- [ ] AC2: `internal/storage/metrics_store.go` adds `GetCacheStatsByRule(ctx, sinceUTC)` returning per-rule request count, cache hits, and hit rate, exposed in `/api/dashboard` as `cache_stats_by_rule`.
- [ ] AC3: Unit tests verify canonicalization + per-rule cache hit stats, `go test ./internal/cache ./internal/storage ./internal/proxy` and `go build` pass, and `ROADMAP.md` M31.2 is checked off.

## Steps
- [ ] Create `internal/cache/canonicalize.go` + `canonicalize_test.go` and wire into `exactKey()` / `TrigramEmbedder.Embed`.
- [ ] Add `GetCacheStatsByRule` to `internal/storage/metrics_store.go` and expose in `internal/proxy/dashboard.go`.
- [ ] Run `go test ./internal/cache ./internal/storage ./internal/proxy` and `go build`.
- [ ] Check off M31.2 in `ROADMAP.md`.

## Risks
- Over-aggressive regex matching normal numbers; restrict to standard ISO-8601 timestamps and 8-4-4-4-12 UUIDs.

## Out of scope
- Stripping arbitrary user-provided IDs without UUID format.
