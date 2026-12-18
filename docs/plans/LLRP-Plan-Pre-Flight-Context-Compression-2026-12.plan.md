---
title: Plan - Feature: Pre-Flight Context Compression
ticket: local://LLRP:LLRP-Plan-Pre-Flight-Context-Compression-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Pre-Flight-Context-Compression-2026-12
agent: Codex
branch: feat/m33-3-context-compress
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
---
# Pre-Flight Context Compression

## Summary

Add transparent pre-flight context compression in `internal/proxy/compress.go` that deterministically compresses oversized `tool` and `user` log messages on `router/free` when `X-Router-Compress: auto` is set, wired into `internal/proxy/openai.go`.

## Context

- `internal/proxy/openai.go` handles OpenAI Chat Completions requests (`router/free`) and is at 350 lines, so compression logic lives in `internal/proxy/compress.go`.

## Open questions

None.

## Acceptance criteria

- [ ] `X-Router-Compress: auto` compresses oversized tool/log messages on `router/free` without mutating non-matching or non-free requests.
- [ ] Compressed responses emit `X-Router-Compressed: true` and `X-Router-Compressed-Saved-Chars`.
- [ ] `internal/proxy/compress_test.go`, `go test ./...`, and `go build` pass with `openai.go <= 350` lines.

## Steps

- [ ] Add `internal/proxy/compress.go` with `CompressMessagesAuto` and `maybeCompressOpenAIRequest`.
- [ ] Wire `maybeCompressOpenAIRequest` into `internal/proxy/openai.go` without exceeding 350 lines.
- [ ] Add unit and `httptest` proxy tests in `internal/proxy/compress_test.go`.
- [ ] Run `go test ./...` and `go build`.

## Risks

- Over-aggressive truncation could drop critical error lines; mitigate by preserving head, tail, and error/stack-matched lines.

## Out of scope

- Modifying paid frontier model payloads or requiring an external LLM call for compression.

## Notes

Milestone 33.3 (`ROADMAP.md` line 254).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
