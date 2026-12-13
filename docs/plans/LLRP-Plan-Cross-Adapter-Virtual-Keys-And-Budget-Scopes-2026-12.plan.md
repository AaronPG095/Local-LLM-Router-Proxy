---
title: Plan - Feature: Cross Adapter Virtual Keys And Budget Scopes
ticket: local://LLRP:LLRP-Plan-Cross-Adapter-Virtual-Keys-And-Budget-Scopes-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cross-Adapter-Virtual-Keys-And-Budget-Scopes-2026-12
agent: Codex
branch: feat/m21-2-cross-adapter-virtual-keys
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 701d7df970ee52f49e1d47fdb4feb1649aa72d89d5516f4807b249f19733539f
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/67
---
# Cross Adapter Virtual Keys And Budget Scopes

## Summary

Implement M21.2: extend `resolveClientScope`, `budgetGuardForClient`, and upstream virtual-key header stripping to `anthropic.go`, `responses.go`, and `gemini.go`, with cross-adapter tests.

## Context

- `internal/proxy/virtual_keys.go` and `openai.go` already implement `resolveClientScope` and `budgetGuardForClient`.
- `anthropic.go`, `responses.go`, and `gemini.go` still use `extractScopes(r)` and `st.guard`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `anthropic.go`, `responses.go`, and `gemini.go` use `resolveClientScope(r)` and `budgetGuardForClient(vk)` and strip `X-Router-Key` / virtual-key auth headers before upstream dispatch. verified: resolveClientScope, budgetGuardForClient, and upstream key stripping wired in anthropic.go, responses.go, gemini.go
- [x] AC2: `internal/proxy/virtual_keys_test.go` verifies virtual-key budget isolation on `/v1/messages` and `/v1/responses`. verified: TestVirtualKeyScopeBudgetIsolationThroughMessagesAndResponses passed
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M21.2 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M21.2 checked

## Steps

- [x] Wire `resolveClientScope`, `budgetGuardForClient`, and upstream key stripping in `anthropic.go`, `responses.go`, and `gemini.go` (AC1)
- [x] Add cross-adapter virtual-key tests in `internal/proxy/virtual_keys_test.go` (AC2)
- [x] Run `go test ./internal/proxy` and `go build`, and check off M21.2 in `ROADMAP.md` (AC3)

## Risks

- Leaking virtual key in `x-api-key` or `Authorization` upstream; mitigated by stripping when `vk != nil`.

## Out of scope

- Cross-adapter prefix-cache affinity (M21.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:03 UTC, Other (review: pass): Cross-adapter virtual keys, budget isolation, and zero header leakage verified. [reviewer: llm-router-offload]
