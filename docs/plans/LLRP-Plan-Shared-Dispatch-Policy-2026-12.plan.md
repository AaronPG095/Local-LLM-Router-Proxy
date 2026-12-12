---
title: Plan - Feature: Shared Dispatch Policy
ticket: local://LLRP:LLRP-Plan-Shared-Dispatch-Policy-2026-12
status: planned
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Shared-Dispatch-Policy-2026-12
agent: Gemini
---
# Shared Dispatch Policy

## Summary

Route all 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) and the MCP path (`offload_llm`, including `router/long` / ultra-long context) through one shared candidate-eligibility layer (`resolveDispatchPlan`) while keeping protocol framing per adapter.

## Context

internal/proxy/proxy.go, internal/proxy/openai.go, internal/proxy/responses.go, internal/proxy/anthropic.go, internal/proxy/gemini.go, internal/mcp/server.go

## Open questions

None

## Acceptance criteria

- [ ] AC1: All 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) call a shared candidate-eligibility helper in `internal/proxy/` that enforces `local` privacy, `verified_only` / attested cloud opt-in, `never_downgrade`, `trial_expires_at`, and fallback ordering identically.
- [ ] AC2: `offload_llm` in `internal/mcp/server.go` supports `router/long` when `privacy: "non_sensitive"` and `prompt` exceeds ultra-long threshold (or explicit `long_context`), while keeping `local` on `router/local` and normal `non_sensitive` on `router/free` / `router/free-fast`.
- [ ] AC3: A shared fixture matrix test (`internal/proxy/dispatch_parity_test.go`) proves identical local privacy, cloud opt-in, `never_downgrade`, and fallback behavior across all 4 HTTP adapters, and `internal/mcp/server_test.go` covers `router/long` selection.
- [ ] AC4: `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router` (or temp path if locked) pass.

## Steps

- [ ] Extract shared candidate-eligibility helper (`resolveDispatchPlan`) in `internal/proxy/` and wire all 4 HTTP adapters (`openai.go`, `responses.go`, `anthropic.go`, `gemini.go`) through it. (AC1)
- [ ] Add `router/long` selection support to `internal/mcp/server.go` (`selectOffloadModel`) + unit tests in `internal/mcp/server_test.go`. (AC2)
- [ ] Add shared fixture matrix test `internal/proxy/dispatch_parity_test.go`, check off M15.1 in `ROADMAP.md`, and verify `go test -v ./...` and build. (AC3, AC4)

## Risks

Breaking adapter-specific streaming or translation headers; mitigated by keeping protocol framing inside each adapter and running the full existing test suite.

## Out of scope

Cache key versioning (M15.2) and synthetic replay bench gates (M15.3).

## Notes

User approval: "Okay then please loop through milestone 15 using Codex"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
