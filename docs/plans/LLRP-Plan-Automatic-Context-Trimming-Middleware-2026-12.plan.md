---
id: LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12
title: Plan - Feature: Automatic Context-Trimming Middleware
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12
devTicketKey: LLRP:LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12
agent: Codex
---

# LLRP-Plan-Automatic-Context-Trimming-Middleware-2026-12

## Summary
Add automatic context-trimming middleware/helper that compresses oversized `log_trim` / diff / test-output payloads on `router/free` before they reach Frontier/Codex.

## Context
- `ROADMAP.md` M26.3 requires compressing oversized `log_trim` / diff / test-output payloads on `router/free` before they reach Frontier/Codex.

## Acceptance criteria
- [ ] AC1: `internal/proxy/context_trim.go` provides `TrimOversizedContext(text string, maxChars int) (trimmed string, wasTrimmed bool)` that preserves head + tail of oversized logs/diffs/test outputs with a clear `[... trimmed N chars ...]` marker.
- [ ] AC2: `internal/mcp/tools.go` applies `TrimOversizedContext` (or `offload_llm` `log_trim` task) when input exceeds a safe threshold (e.g., 24,000 chars) so free-tier models don't hit context limits.
- [ ] AC3: Unit tests verify head+tail preservation and threshold behavior, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.3 is checked off.

## Steps
- [ ] Create `internal/proxy/context_trim.go` and `internal/proxy/context_trim_test.go`.
- [ ] Wire `TrimOversizedContext` into `internal/mcp/tools.go` for `log_trim` / oversized inputs.
- [ ] Run `go test ./internal/proxy ./internal/mcp` and `go build`.
- [ ] Check off M26.3 in `ROADMAP.md`.

## Risks
- Cutting mid-UTF8 rune; slice on rune boundaries or valid UTF-8.

## Out of scope
- External tokenizer dependencies.
