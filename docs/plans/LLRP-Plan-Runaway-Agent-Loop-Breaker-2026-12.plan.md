---
title: Plan - Feature: Runaway Agent Loop Breaker
ticket: local://LLRP:LLRP-Plan-Runaway-Agent-Loop-Breaker-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Runaway-Agent-Loop-Breaker-2026-12
agent: Codex
branch: feat/m22-3-loop-breaker
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 0415f6e5a5e721ad2a1c890d5628fc9547b0054117d5c9a017c855d3a822ad33
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/71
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

- [x] AC1: `LoopBreaker.CheckAndRecord` allows up to `maxRepeats` within `window`, blocks on `maxRepeats+1`, and resets after `window` expiry. verified: LoopBreaker unit tests passed
- [x] AC2: `handleOpenAIChat` wires `s.loopBreaker` for named sessions and returns `429` with `X-Router-Loop-Blocked: true` when tripped. verified: loopBreaker wired in proxy.go and openai.go returning 429 + X-Router-Loop-Blocked
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M22.3 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M22.3 checked

## Steps

- [x] Create `internal/proxy/loop_breaker.go` with `LoopBreaker` (AC1)
- [x] Wire `loopBreaker` into `internal/proxy/proxy.go` and `internal/proxy/openai.go` (AC2)
- [x] Add `internal/proxy/loop_breaker_test.go`, run `go test ./internal/proxy` + `go build`, and check off M22.3 in `ROADMAP.md` (AC3)

## Risks

- Breaking default-session tests; mitigated by skipping loop-breaker enforcement when `sessionID == "" || sessionID == "default"`.

## Out of scope

- Persisting loop-breaker state across proxy restarts.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:25 UTC, Other (review: pass): LoopBreaker, proxy/openai wiring, 429 X-Router-Loop-Blocked, and unit tests verified. [reviewer: llm-router-offload]
