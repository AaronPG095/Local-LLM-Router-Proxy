---
title: Plan - Feature: Context-Aware-Routing-And-Stats-CLI
ticket: local://LLRP:LLRP-Plan-Context-Aware-Routing-And-Stats-CLI-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Context-Aware-Routing-And-Stats-CLI-2026-12
agent: Gemini
branch: feat/context-aware-routing-and-stats-cli
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 24fe3d90-d71b-45c8-8870-a9c77984cdbd
baseBranch: main
reviewFingerprint: 03d803817df18b6c02281d3ebe16031700aa568c5a710d42e332fb7bfd3bb4e5
---
# Context-Aware-Routing-And-Stats-CLI

## Summary

Implement Milestone 12 (M12.1 + M12.2): add context- and capability-aware Tier A/B ordering in `expandFreePoolCandidates` (`internal/proxy/free_pool.go`, `openai.go`), add `GetProviderStats` (`internal/storage/sqlite.go`) and `llm-router stats` CLI summary (`cmd/router/main.go`), and check off M12.1 & M12.2 in `ROADMAP.md`.

## Context

- `expandFreePoolCandidates` currently iterates `AttestedProviders` in static config order without considering `estimatedTokens` or `taskKind`.
- `storage.Store` already has `GetMetricsSummary`; adding `GetProviderStats` powers `llm-router stats`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `expandFreePoolCandidates` orders heavy Tier B models first when `estimatedTokens > 32000`, `requestedModel == "router/free"`, or `isBoundedCodingTask(taskKind)`, and Tier A models first for `router/free-fast` with short prompts; unit tests pass. verified: expandFreePoolCandidates orders heavy Tier B vs fast Tier A by context size and task; unit tests pass
- [x] AC2: `GetProviderStats` in `internal/storage/sqlite.go` and `llm-router stats` in `cmd/router/main.go` print overall and per-provider telemetry summaries from SQLite. verified: GetProviderStats and llm-router stats CLI print overall and per-provider SQLite telemetry summaries; TestGetProviderStats passes
- [x] AC3: `ROADMAP.md` M12.1 & M12.2 are checked off, and `go vet ./...` + `go test ./...` pass. verified: ROADMAP.md M12.1 and M12.2 checked off; go vet ./... and go test ./... pass

## Steps

- [x] Update `internal/proxy/free_pool.go`, `internal/proxy/openai.go`, and `internal/proxy/free_pool_test.go` for context/capability auto-routing (AC1)
- [x] Add `GetProviderStats` to `internal/storage/sqlite.go`, `stats` subcommand to `cmd/router/main.go`, and unit test in `internal/proxy/quota_test.go` (AC2)
- [x] Check off M12.1 & M12.2 in `ROADMAP.md` and run `go vet ./...` + `go test ./...` (AC3)

## Risks

- `requests_log` column name mismatch: mitigated by inspecting `CREATE TABLE requests_log` in `sqlite.go` before writing `GetProviderStats`.

## Out of scope

- Interactive TUI dashboard.

## Notes

User approval: "Go."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 22:47 UTC, Gemini (review: pass): Independent review passed: Tier A/B context & capability ordering, GetProviderStats, llm-router stats CLI, and tests verified. [reviewer: 24fe3d90-d71b-45c8-8870-a9c77984cdbd]
