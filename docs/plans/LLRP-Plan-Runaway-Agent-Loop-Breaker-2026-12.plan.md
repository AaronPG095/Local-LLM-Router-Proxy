---
title: Plan - Feature: Runaway Agent Loop Breaker
ticket: local://LLRP:LLRP-Plan-Runaway-Agent-Loop-Breaker-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Runaway-Agent-Loop-Breaker-2026-12
agent: Codex
---
# Runaway Agent Loop Breaker

## Summary

Implement M22.3: add `LoopBreaker` in `internal/proxy/loop_breaker.go` and wire it into `Server` + `handleOpenAIChat` to detect repeated identical prompt hashes within a session window and short-circuit with HTTP 429 (`X-Router-Loop-Blocked: true`).

## Context

- `internal/proxy/openai.go` resolves `sessionID` via `s.resolveClientScope(r)`.
- Storing only SHA-256 hashes avoids retaining raw prompt text.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `LoopBreaker.CheckAndRecord` allows up to `maxRepeats` within `window`, blocks on `maxRepeats+1`, and resets after `window` expiry.
- [ ] AC2: `handleOpenAIChat` wires `s.loopBreaker` for named sessions and returns `429` with `X-Router-Loop-Blocked: true` when tripped.
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M22.3 is checked off.

## Steps

- [ ] Create `internal/proxy/loop_breaker.go` with `LoopBreaker` (AC1)
- [ ] Wire `loopBreaker` into `internal/proxy/proxy.go` and `internal/proxy/openai.go` (AC2)
- [ ] Add `internal/proxy/loop_breaker_test.go`, run `go test ./internal/proxy` + `go build`, and check off M22.3 in `ROADMAP.md` (AC3)

## Risks

- Breaking default-session tests; mitigated by skipping loop-breaker enforcement when `sessionID == "" || sessionID == "default"`.

## Out of scope

- Persisting loop-breaker state across proxy restarts.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
