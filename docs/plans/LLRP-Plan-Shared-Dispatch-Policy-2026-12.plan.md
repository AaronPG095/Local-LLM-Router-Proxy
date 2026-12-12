---
title: Plan - Feature: Shared Dispatch Policy
ticket: local://LLRP:LLRP-Plan-Shared-Dispatch-Policy-2026-12
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Shared-Dispatch-Policy-2026-12
agent: Gemini
branch: feat/shared-dispatch-policy
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-12
reviewedBy: Codex
reviewVerdict: pass
baseBranch: main
reviewFingerprint: 69652fc46c014e93e6db0a91d4c72df5e07a3b160187f9d1c36b0a92b31dde59
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/46
---
# Shared Dispatch Policy

## Summary

Route all 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) and the MCP path (`offload_llm`, including `router/long` / ultra-long context) through one shared candidate-eligibility layer (`resolveDispatchPlan`) while keeping protocol framing per adapter.

## Context

internal/proxy/proxy.go, internal/proxy/openai.go, internal/proxy/responses.go, internal/proxy/anthropic.go, internal/proxy/gemini.go, internal/mcp/server.go

## Open questions

None

## Acceptance criteria

- [x] AC1: All 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) call a shared candidate-eligibility helper in `internal/proxy/` that enforces `local` privacy, `verified_only` / attested cloud opt-in, `never_downgrade`, `trial_expires_at`, and fallback ordering identically. verified: All four HTTP adapters use resolveDispatchPlan; candidate, privacy, verified-only, trial expiry, never-downgrade and fallback policy is shared.
- [x] AC2: `offload_llm` in `internal/mcp/server.go` supports `router/long` when `privacy: "non_sensitive"` and `prompt` exceeds ultra-long threshold (or explicit `long_context`), while keeping `local` on `router/local` and normal `non_sensitive` on `router/free` / `router/free-fast`. verified: server_test.go verifies explicit and threshold-based router/long selection, local privacy precedence, and unchanged normal free/free-fast model selection.
- [x] AC3: A shared fixture matrix test (`internal/proxy/dispatch_parity_test.go`) proves identical local privacy, cloud opt-in, `never_downgrade`, and fallback behavior across all 4 HTTP adapters, and `internal/mcp/server_test.go` covers `router/long` selection. verified: MCP long_context flag and >128 Ki-character threshold select router/long only for non_sensitive; local and normal free tiers remain covered by unit tests.
- [x] AC4: `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router` (or temp path if locked) pass. verified: go test -v ./... passed with temp GOCACHE; go build -o temp/llm-router-m15-1.exe ./cmd/router succeeded.

## Steps

- [x] Extract shared candidate-eligibility helper (`resolveDispatchPlan`) in `internal/proxy/` and wire all 4 HTTP adapters (`openai.go`, `responses.go`, `anthropic.go`, `gemini.go`) through it. (AC1) verified: dispatch_parity_test.go covers four adapters and policy fixtures; server_test.go covers long model selection.
- [x] Add `router/long` selection support to `internal/mcp/server.go` (`selectOffloadModel`) + unit tests in `internal/mcp/server_test.go`. (AC2) verified: MCP selection implementation and unit tests pass in go test -v ./....
- [x] Add shared fixture matrix test `internal/proxy/dispatch_parity_test.go`, check off M15.1 in `ROADMAP.md`, and verify `go test -v ./...` and build. (AC3, AC4) verified: go test -v ./... passed with GOCACHE in temp; go build -o temp/llm-router-m15-1.exe ./cmd/router succeeded.

## Risks

Breaking adapter-specific streaming or translation headers; mitigated by keeping protocol framing inside each adapter and running the full existing test suite.

## Out of scope

Cache key versioning (M15.2) and synthetic replay bench gates (M15.3).

## Notes

User approval: "Okay then please loop through milestone 15 using Codex"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-12 09:57 UTC, Codex (review: pass): Codex implemented M15.1 (shared resolveDispatchPlan across all 4 HTTP adapters + router/long in offload_llm), all Go tests and build passed, and independent review passed.
