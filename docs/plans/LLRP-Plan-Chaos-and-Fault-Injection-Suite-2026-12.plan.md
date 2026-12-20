---
title: Plan - Feature: Chaos and Fault-Injection Suite
ticket: local://LLRP:LLRP-Plan-Chaos-and-Fault-Injection-Suite-2026-12
status: in-progress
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

- [ ] Chaos tests cover `429` storms, `502` responses, stalled SSE streams, and Ollama restart recovery.
- [ ] Every free-only chaos scenario asserts zero requests hit the paid fallback server.
- [ ] `go test -v ./internal/proxy -run TestChaos` and `go test ./...` pass.

## Steps

- [ ] Create `internal/proxy/chaos_test.go` with isolated `httptest.NewServer` fault-injection tests.
- [ ] Verify all chaos tests and full `go test ./...` pass.
- [ ] Run `gpt-6.3-astra` independent review and update `ROADMAP.md`.

## Risks

- Flaky timing in stalled SSE stream tests; mitigate with short `httptest` contexts and explicit channels/deadlines.

## Out of scope

- Modifying production proxy routing logic unless a chaos test exposes a real unauthorized paid-fallback bug.

## Notes

Milestone 34.2 (`ROADMAP.md` line 259).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
