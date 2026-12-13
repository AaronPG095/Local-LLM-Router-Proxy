---
title: Plan - Feature: Cross Adapter Tool Output And Log Compaction
ticket: local://LLRP:LLRP-Plan-Cross-Adapter-Tool-Output-And-Log-Compaction-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cross-Adapter-Tool-Output-And-Log-Compaction-2026-12
agent: Codex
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

- [ ] AC1: `CompactLargeLogText`, `trimAnthropicToolOutputs`, and `trimResponsesToolOutputs` middle-truncate large logs and old tool outputs while preserving recent messages.
- [ ] AC2: `anthropic.go` and `responses.go` apply compaction when `shouldCompress` is true and set `X-Router-Trimmed-Chars` when `savedChars > 0`.
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M23.1 is checked off.

## Steps

- [ ] Create `internal/proxy/compress_adapters.go` with `CompactLargeLogText`, `trimAnthropicToolOutputs`, and `trimResponsesToolOutputs` (AC1)
- [ ] Wire compaction into `internal/proxy/anthropic.go` and `internal/proxy/responses.go` (AC2)
- [ ] Add `internal/proxy/compress_adapters_test.go`, run `go test ./internal/proxy` + `go build`, and check off M23.1 in `ROADMAP.md` (AC3)

## Risks

- Trimming recent tool outputs needed for the active turn; mitigated by preserving the last `KeepRecentMessages`.

## Out of scope

- Automatic Anthropic `cache_control` injection (M23.2) and L2 semantic cache tuning (M23.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
