---
title: Plan - Feature: Chaos and Fault-Injection Suite
ticket: local://LLRP:LLRP-Plan-Chaos-and-Fault-Injection-Suite-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Chaos-and-Fault-Injection-Suite-2026-12
agent: Codex
branch: feat/m34-2-chaos-tests
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-20
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 4ec9de1f4c8b5ac2a542683560852c5ce0a483842103f0cae8a9999694ee0d62
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/109
---
# Chaos and Fault-Injection Suite

## Summary

Add `internal/proxy/chaos_test.go` with deterministic `httptest` chaos tests simulating `429` storms, `502` upstream errors, stalled SSE streams, and Ollama restart/recovery—asserting zero unauthorized paid fallback on free-only routes.

## Context

- `internal/proxy/` has unit and integration tests using `httptest.NewServer` and `t.TempDir()` SQLite stores.
- Free-only routing (`router/free`) must never silently fall back to paid providers during transient outages.

## Open questions

None.

## Acceptance criteria

- [x] Chaos tests cover `429` storms, `502` responses, stalled SSE streams, and Ollama restart recovery. verified: gpt-6.3-astra findings resolved and go test -v ./internal/proxy -run TestChaos passed
- [x] Every free-only chaos scenario asserts zero requests hit the paid fallback server. verified: gpt-6.3-astra findings resolved and go test -v ./internal/proxy -run TestChaos passed
- [x] `go test -v ./internal/proxy -run TestChaos` and `go test ./...` pass. verified: gpt-6.3-astra findings resolved and go test -v ./internal/proxy -run TestChaos passed

## Steps

- [x] Create `internal/proxy/chaos_test.go` with isolated `httptest.NewServer` fault-injection tests. verified: go test -v ./internal/proxy -run TestChaos passed
- [x] Verify all chaos tests and full `go test ./...` pass. verified: go test -v ./internal/proxy -run TestChaos passed
- [x] Run `gpt-6.3-astra` independent review and update `ROADMAP.md`. verified: go test -v ./internal/proxy -run TestChaos passed

## Risks

- Flaky timing in stalled SSE stream tests; mitigate with short `httptest` contexts and explicit channels/deadlines.

## Out of scope

- Modifying production proxy routing logic unless a chaos test exposes a real unauthorized paid-fallback bug.

## Notes

Milestone 34.2 (`ROADMAP.md` line 259).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-20 10:03 UTC, Codex (review: pass): All 4 chaos scenarios (3x 429 storm, 502 retries, partial SSE timeout, Ollama recovery) assert zero paid fallback [reviewer: gpt-6.3-astra]
