---
title: Plan - Feature: Automatic Provider Prompt Cache Breakpoints
ticket: local://LLRP:LLRP-Plan-Automatic-Provider-Prompt-Cache-Breakpoints-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Automatic-Provider-Prompt-Cache-Breakpoints-2026-12
agent: Codex
branch: feat/m23-2-prompt-cache-breakpoints
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 9e60ba394bd16823d23e537a3b60976b07a04b0c9f975253cc870d36c20aea01
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/73
---
# Automatic Provider Prompt Cache Breakpoints

## Summary

Implement M23.2: add `injectAnthropicCacheControl` in `internal/proxy/prompt_cache_control.go` to automatically inject `cache_control: {"type": "ephemeral"}` on long Anthropic `system` prompts and `tools` schemas (`>=4096` chars), wired into `internal/proxy/anthropic.go`.

## Context

- `config.CompressionConfig` already has `AnthropicCacheControl bool`.
- `internal/proxy/anthropic.go` handles `/v1/messages` requests.

## Open questions

None

## Acceptance criteria

- [x] AC1: `injectAnthropicCacheControl` injects `cache_control: {"type": "ephemeral"}` on long `system` (string or block array) and `tools` arrays while leaving short or already-annotated payloads unchanged. verified: TestInjectAnthropicCacheControl passed
- [x] AC2: `anthropic.go` invokes `injectAnthropicCacheControl` when `st.cfg.Compression.AnthropicCacheControl` is true and sets `X-Router-Prompt-Cache-Control: injected`. verified: anthropic.go wired with X-Router-Prompt-Cache-Control: injected
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M23.2 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M23.2 checked

## Steps

- [x] Create `internal/proxy/prompt_cache_control.go` with `injectAnthropicCacheControl` (AC1)
- [x] Wire `injectAnthropicCacheControl` into `internal/proxy/anthropic.go` (AC2)
- [x] Add `internal/proxy/prompt_cache_control_test.go`, run `go test ./internal/proxy` + `go build`, and check off M23.2 in `ROADMAP.md` (AC3)

## Risks

- Mutating already-cached blocks; mitigated by skipping blocks/tools that already have `cache_control`.

## Out of scope

- Non-Anthropic provider cache-control headers.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:36 UTC, Other (review: pass): injectAnthropicCacheControl, anthropic.go wiring, and unit tests verified. [reviewer: llm-router-offload]
