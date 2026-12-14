---
id: LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12
title: Plan - Feature: Automatic Context-Trimming Middleware
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12
devTicketKey: LLRP:LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12
agent: Codex
branch: feat/m26-3-context-trim
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 4c4d954ed6fcc0a8277e511032d88c4c42f256fe8f53a55ad53cd6a0f405dfe0
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/83
---

# LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12

## Summary
Add automatic context-trimming middleware/helper that compresses oversized `log_trim` / diff / test-output payloads on `router/free` before they reach Frontier/Codex.

## Context
- `ROADMAP.md` M26.3 requires compressing oversized `log_trim` / diff / test-output payloads on `router/free` before they reach Frontier/Codex.

## Acceptance criteria
- [x] AC1: `internal/proxy/context_trim.go` provides `TrimOversizedContext(text string, maxChars int) (trimmed string, wasTrimmed bool)` that preserves head + tail of oversized logs/diffs/test outputs with a clear `[... trimmed N chars ...]` marker. verified: go test ./internal/proxy ./internal/mcp
- [x] AC2: `internal/mcp/tools.go` applies `TrimOversizedContext` (or `offload_llm` `log_trim` task) when input exceeds a safe threshold (e.g., 24,000 chars) so free-tier models don't hit context limits. verified: go test ./internal/proxy ./internal/mcp
- [x] AC3: Unit tests verify head+tail preservation and threshold behavior, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.3 is checked off. verified: go test ./internal/proxy ./internal/mcp

## Steps
- [x] Create `internal/proxy/context_trim.go` and `internal/proxy/context_trim_test.go`. verified: go test ./internal/proxy ./internal/mcp
- [x] Wire `TrimOversizedContext` into `internal/mcp/tools.go` for `log_trim` / oversized inputs. verified: go test ./internal/proxy ./internal/mcp
- [x] Run `go test ./internal/proxy ./internal/mcp` and `go build`. verified: go test ./internal/proxy ./internal/mcp
- [x] Check off M26.3 in `ROADMAP.md`. verified: go test ./internal/proxy ./internal/mcp

## Risks
- Cutting mid-UTF8 rune; slice on rune boundaries or valid UTF-8.

## Out of scope
- External tokenizer dependencies.

## Progress log

- 2026-12-14 10:49 UTC, Other (review: pass): Pass: TrimOversizedContext and callOffloadLLM integration verified by go test ./internal/proxy ./internal/mcp. [reviewer: llm-router-offload]
