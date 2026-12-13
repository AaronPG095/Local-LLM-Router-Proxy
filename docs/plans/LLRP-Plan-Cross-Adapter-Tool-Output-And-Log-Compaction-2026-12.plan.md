---
title: Plan - Feature: Cross Adapter Tool Output And Log Compaction
ticket: local://LLRP:LLRP-Plan-Cross-Adapter-Tool-Output-And-Log-Compaction-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cross-Adapter-Tool-Output-And-Log-Compaction-2026-12
agent: Codex
branch: feat/m23-1-cross-adapter-compaction
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: be3b4930c4a7ea462c9486e7239a11410e7b3f95255c5688dd27030b4da5bc16
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/72
---
# Cross Adapter Tool Output And Log Compaction

## Summary

Implement M23.1: add `CompactLargeLogText`, `trimAnthropicToolOutputs`, and `trimResponsesToolOutputs` in `internal/proxy/compress_adapters.go`, and wire them into `anthropic.go` and `responses.go` (setting `X-Router-Trimmed-Chars`).

## Context

- `internal/proxy/compress.go` already implements `shouldCompress` and `trimOldOpenAIToolOutputs` for OpenAI Chat Completions.
- `anthropic.go` and `responses.go` do not yet trim old tool outputs or large logs.

## Open questions

None

## Acceptance criteria

- [x] AC1: `CompactLargeLogText`, `trimAnthropicToolOutputs`, and `trimResponsesToolOutputs` middle-truncate large logs and old tool outputs while preserving recent messages. verified: TestCompactLargeLogText, TestTrimAnthropicToolOutputs, TestTrimResponsesToolOutputs passed
- [x] AC2: `anthropic.go` and `responses.go` apply compaction when `shouldCompress` is true and set `X-Router-Trimmed-Chars` when `savedChars > 0`. verified: anthropic.go and responses.go wired with X-Router-Trimmed-Chars
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M23.1 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M23.1 checked

## Steps

- [x] Create `internal/proxy/compress_adapters.go` with `CompactLargeLogText`, `trimAnthropicToolOutputs`, and `trimResponsesToolOutputs` (AC1)
- [x] Wire compaction into `internal/proxy/anthropic.go` and `internal/proxy/responses.go` (AC2)
- [x] Add `internal/proxy/compress_adapters_test.go`, run `go test ./internal/proxy` + `go build`, and check off M23.1 in `ROADMAP.md` (AC3)

## Risks

- Trimming recent tool outputs needed for the active turn; mitigated by preserving the last `KeepRecentMessages`.

## Out of scope

- Automatic Anthropic `cache_control` injection (M23.2) and L2 semantic cache tuning (M23.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:31 UTC, Other (review: pass): Cross-adapter log and tool-output compaction, header signaling, and unit tests verified. [reviewer: llm-router-offload]
