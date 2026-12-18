---
title: Plan - Feature: Pre-Flight Context Compression
ticket: local://LLRP:LLRP-Plan-Pre-Flight-Context-Compression-2026-12
status: shipped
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
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 30aa930a5fb1e6b99688d15f1a23810a10d9bc77b17258a48cf1d136ac08ff73
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/107
---
# Pre-Flight Context Compression

## Summary

Add transparent pre-flight context compression in `internal/proxy/compress.go` that deterministically compresses oversized `tool` and `user` log messages on `router/free` when `X-Router-Compress: auto` is set, wired into `internal/proxy/openai.go`.

## Context

- `internal/proxy/openai.go` handles OpenAI Chat Completions requests (`router/free`) and is at 350 lines, so compression logic lives in `internal/proxy/compress.go`.

## Open questions

None.

## Acceptance criteria

- [x] `X-Router-Compress: auto` compresses oversized tool/log messages on `router/free` without mutating non-matching or non-free requests. verified: gpt-6.3-astra PASS and go test ./internal/proxy passed
- [x] Compressed responses emit `X-Router-Compressed: true` and `X-Router-Compressed-Saved-Chars`. verified: gpt-6.3-astra PASS and go test ./internal/proxy passed
- [x] `internal/proxy/compress_test.go`, `go test ./...`, and `go build` pass with `openai.go <= 350` lines. verified: gpt-6.3-astra PASS and go test ./internal/proxy passed

## Steps

- [x] Add `internal/proxy/compress.go` with `CompressMessagesAuto` and `maybeCompressOpenAIRequest`. verified: go test ./... and go build passed
- [x] Wire `maybeCompressOpenAIRequest` into `internal/proxy/openai.go` without exceeding 350 lines. verified: go test ./... and go build passed
- [x] Add unit and `httptest` proxy tests in `internal/proxy/compress_test.go`. verified: go test ./... and go build passed
- [x] Run `go test ./...` and `go build`. verified: go test ./... and go build passed

## Risks

- Over-aggressive truncation could drop critical error lines; mitigate by preserving head, tail, and error/stack-matched lines.

## Out of scope

- Modifying paid frontier model payloads or requiring an external LLM call for compression.

## Notes

Milestone 33.3 (`ROADMAP.md` line 254).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-18 12:50 UTC, Codex (review: pass): openai.go 346L, tail order, UTF-8 boundaries, and opt-in router/free compression verified [reviewer: gpt-6.3-astra]
