---
title: Plan - Feature: Cross Adapter Virtual Keys And Budget Scopes
ticket: local://LLRP:LLRP-Plan-Cross-Adapter-Virtual-Keys-And-Budget-Scopes-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cross-Adapter-Virtual-Keys-And-Budget-Scopes-2026-12
agent: Codex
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

- [ ] AC1: `anthropic.go`, `responses.go`, and `gemini.go` use `resolveClientScope(r)` and `budgetGuardForClient(vk)` and strip `X-Router-Key` / virtual-key auth headers before upstream dispatch.
- [ ] AC2: `internal/proxy/virtual_keys_test.go` verifies virtual-key budget isolation on `/v1/messages` and `/v1/responses`.
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M21.2 is checked off.

## Steps

- [ ] Wire `resolveClientScope`, `budgetGuardForClient`, and upstream key stripping in `anthropic.go`, `responses.go`, and `gemini.go` (AC1)
- [ ] Add cross-adapter virtual-key tests in `internal/proxy/virtual_keys_test.go` (AC2)
- [ ] Run `go test ./internal/proxy` and `go build`, and check off M21.2 in `ROADMAP.md` (AC3)

## Risks

- Leaking virtual key in `x-api-key` or `Authorization` upstream; mitigated by stripping when `vk != nil`.

## Out of scope

- Cross-adapter prefix-cache affinity (M21.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
