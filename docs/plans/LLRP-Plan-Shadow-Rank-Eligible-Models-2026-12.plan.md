---
title: Plan - Feature: Shadow Rank Eligible Models
ticket: local://LLRP:LLRP-Plan-Shadow-Rank-Eligible-Models-2026-12
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Shadow-Rank-Eligible-Models-2026-12
agent: Gemini
branch: feat/shadow-rank-eligible-models
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: eeae1401-b172-4ca9-9347-51ea5783bfde
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 0360f1da69c385cd3d732da97f6b90c80c4b532e81437b19d5e14a8c64f719ff
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/49
---
# Shadow Rank Eligible Models

## Summary

Add shadow ranking (`internal/proxy/shadow_rank.go`) that scores eligible free-pool candidates by task quality tier, context fit, quota headroom, and observed latency, and logs proposed routes to a local SQLite table (`shadow_routes`) without sending duplicate upstream requests or storing prompt text.

## Context

internal/proxy/free_pool.go, internal/proxy/cooldown.go, internal/storage/sqlite.go, internal/proxy/openai.go

## Open questions

None

## Acceptance criteria

- [x] AC1: `RankEligibleShadow` scores eligible candidates using task quality tier, context fit (`estimatedTokens`), provider quota headroom (`day_headroom_pct`), and observed latency/health without mutating the active static dispatch order or sending any duplicate upstream requests. verified(test): RankEligibleShadow scores eligible candidates by tier, context, headroom, and EWMA latency without mutating dispatch.
- [x] AC2: `storage.Store` persists shadow-route observations (`shadow_routes` table: `ts_utc`, `task_kind`, `requested_model`, `estimated_tokens`, `static_provider`, `static_model`, `shadow_provider`, `shadow_model`, `differs`, `reason`, `predicted_latency_delta_ms`) with zero prompt content stored, plus `GetShadowSummary(ctx, sinceUTC)`. verified(test): shadow_routes table + InsertShadowRoute + GetShadowSummary persist metadata with zero prompt content.
- [x] AC3: Automated tests in `internal/proxy/shadow_rank_test.go` and `internal/storage/sqlite_test.go` prove shadow ranking scores correctly, logs diffs without duplicate upstream calls, and never stores prompt content. verified(test): TestRankEligibleShadowScoresHeadroomAndLatency and TestShadowRouteLogsWithoutDuplicateUpstreamOrPromptText pass.
- [x] AC4: `go test -v ./...` and `go build` pass. verified(cmd): go test ./... and go build exited 0.

## Steps

- [x] Add `shadow_routes` table migration, `InsertShadowRoute`, and `GetShadowSummary` in `internal/storage/sqlite.go`. (AC2)
- [x] Implement `RankEligibleShadow` and non-intrusive shadow recording in `internal/proxy/shadow_rank.go` and wire into `internal/proxy/openai.go` on expanded free-pool routes. (AC1, AC2)
- [x] Add unit & integration tests (`internal/proxy/shadow_rank_test.go`, `internal/storage/sqlite_test.go`), check off M16.1 in `ROADMAP.md`, and verify `go test -v ./...` and build. (AC3, AC4)

## Risks

Adding overhead or leaking prompt text into shadow logs; mitigated by in-memory O(N) scoring over already-resolved candidates and storing only metadata fields (no prompt/message text).

## Out of scope

Activating adaptive ranking for live traffic (M16.2) and versioned ranking profile promotion/rollback in `stats` (M16.3).

## Notes

User approval: "Please loop through milestone 16. Here, not using Codex usage, use the LLM router proxy including anti-gravity usage."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 10:48 UTC, Gemini (review: pass): Independent review passed: shadow ranking is purely in-memory, makes zero duplicate upstream calls, stores zero prompt text, and all Go tests pass. [reviewer: eeae1401-b172-4ca9-9347-51ea5783bfde]
