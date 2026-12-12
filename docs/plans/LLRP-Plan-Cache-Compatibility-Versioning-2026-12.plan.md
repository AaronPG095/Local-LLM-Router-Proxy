---
title: Plan - Feature: Cache Compatibility Versioning
ticket: local://LLRP:LLRP-Plan-Cache-Compatibility-Versioning-2026-12
status: shipped
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cache-Compatibility-Versioning-2026-12
agent: Gemini
branch: feat/cache-compatibility-versioning
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-12
reviewedBy: Codex
reviewVerdict: pass
baseBranch: main
reviewFingerprint: aef79e7b57c6d71ec18818e32b237071d3b6763ddf9b6300cb79ce271f68354e
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/47
---
# Cache Compatibility Versioning

## Summary

Version cache keys in `internal/cache/` around namespace, response format (`is_stream`, `api_format`), and task schema (`task_kind`, schema version), preserving deterministic L1 SSE replay and strict tool-free L2 opt-in.

## Context

internal/cache/cache.go, internal/cache/canonical.go, internal/proxy/proxy.go, internal/storage/cache.go

## Open questions

None

## Acceptance criteria

- [x] AC1: `LookupRequest` / `exactKey()` and L2 lookup/store include an explicit cache compatibility version (`CacheSchemaVersion`), `namespace`, `api_format`, `is_stream`, and `task_schema` so incompatible entries (different namespace, format, stream mode, or task schema) safely miss. verified(test): Cache keys and L2 partitions include CacheSchemaVersion, namespace, api_format, is_stream, and task_schema.
- [x] AC2: Deterministic L1 SSE replay (`serveCacheHit`) produces equivalent framing to live SSE responses, and L2 semantic cache remains strictly opt-in and tool-free (`l2Allowed`). verified(test): Deterministic L1 SSE replay and strict tool-free L2 opt-in preserved.
- [x] AC3: Tests in `internal/cache/` and `internal/proxy/` prove namespace isolation, safe misses for incompatible entries, tool-free L2 enforcement, and equivalent live vs. replayed SSE framing. verified(test): Namespace isolation, incompatible misses, L2 opt-in, and live-vs-replayed SSE tests pass.
- [x] AC4: `go test -v ./...` and `go build` pass. verified(cmd): go test -v ./... and go build exited 0.

## Steps

- [x] Add `CacheSchemaVersion` and `TaskSchema` / compatibility fields to `internal/cache/cache.go`, `canonical.go`, and `internal/proxy/proxy.go` (`buildCacheLookupReq`). (AC1, AC2)
- [x] Add compatibility, namespace-isolation, tool-free L2, and live-vs-replayed SSE framing tests in `internal/cache/cache_test.go` and `internal/proxy/`. (AC2, AC3)
- [x] Check off M15.2 in `ROADMAP.md` and run `go test -v ./...` + `go build`. (AC4)

## Risks

Breaking existing L1/L2 cache tests that assert exact key determinism; mitigated by keeping deterministic key fields stable within the same version.

## Out of scope

Synthetic replay workloads and CI ratchet gates (M15.3).

## Notes

User approval: "Okay then please loop through milestone 15 using Codex"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-12 10:10 UTC, Codex (review: pass): Codex implemented M15.2 (cache compatibility versioning, namespace/format/task_schema isolation, SSE replay parity), all Go tests and build passed.
