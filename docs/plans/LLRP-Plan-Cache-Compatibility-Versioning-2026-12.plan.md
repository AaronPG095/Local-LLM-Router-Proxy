---
title: Plan - Feature: Cache Compatibility Versioning
ticket: local://LLRP:LLRP-Plan-Cache-Compatibility-Versioning-2026-12
status: planned
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cache-Compatibility-Versioning-2026-12
agent: Gemini
---
# Cache Compatibility Versioning

## Summary

Version cache keys in `internal/cache/` around namespace, response format (`is_stream`, `api_format`), and task schema (`task_kind`, schema version), preserving deterministic L1 SSE replay and strict tool-free L2 opt-in.

## Context

internal/cache/cache.go, internal/cache/canonical.go, internal/proxy/proxy.go, internal/storage/cache.go

## Open questions

None

## Acceptance criteria

- [ ] AC1: `LookupRequest` / `exactKey()` and L2 lookup/store include an explicit cache compatibility version (`CacheSchemaVersion`), `namespace`, `api_format`, `is_stream`, and `task_schema` so incompatible entries (different namespace, format, stream mode, or task schema) safely miss.
- [ ] AC2: Deterministic L1 SSE replay (`serveCacheHit`) produces equivalent framing to live SSE responses, and L2 semantic cache remains strictly opt-in and tool-free (`l2Allowed`).
- [ ] AC3: Tests in `internal/cache/` and `internal/proxy/` prove namespace isolation, safe misses for incompatible entries, tool-free L2 enforcement, and equivalent live vs. replayed SSE framing.
- [ ] AC4: `go test -v ./...` and `go build` pass.

## Steps

- [ ] Add `CacheSchemaVersion` and `TaskSchema` / compatibility fields to `internal/cache/cache.go`, `canonical.go`, and `internal/proxy/proxy.go` (`buildCacheLookupReq`). (AC1, AC2)
- [ ] Add compatibility, namespace-isolation, tool-free L2, and live-vs-replayed SSE framing tests in `internal/cache/cache_test.go` and `internal/proxy/`. (AC2, AC3)
- [ ] Check off M15.2 in `ROADMAP.md` and run `go test -v ./...` + `go build`. (AC4)

## Risks

Breaking existing L1/L2 cache tests that assert exact key determinism; mitigated by keeping deterministic key fields stable within the same version.

## Out of scope

Synthetic replay workloads and CI ratchet gates (M15.3).

## Notes

User approval: "Okay then please loop through milestone 15 using Codex"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
