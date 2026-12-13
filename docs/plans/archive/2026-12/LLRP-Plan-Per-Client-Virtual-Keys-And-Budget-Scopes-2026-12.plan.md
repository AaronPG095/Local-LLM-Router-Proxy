---
title: Plan - Feature: Per Client Virtual Keys And Budget Scopes
ticket: local://LLRP:LLRP-Plan-Per-Client-Virtual-Keys-And-Budget-Scopes-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Per-Client-Virtual-Keys-And-Budget-Scopes-2026-12
agent: Gemini
branch: feat/m18-3-virtual-keys
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: research-24318cec
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 588268b6722a5146cffcdf32a4c44ff7235cc36c6b002eeab505cadae57ca7d8
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/58
---
# Per Client Virtual Keys And Budget Scopes

## Summary

Implement M18.3: add `VirtualKeyConfig` and constant-time `ResolveVirtualKey` in `internal/config/config.go`, plus `resolveClientScope` and `budgetGuardForClient` in `internal/proxy/virtual_keys.go` wired into `handleOpenAIChat` for per-client telemetry attribution and independent session/daily budget limits.

## Context

- `internal/proxy/openai.go` currently reads `X-Router-Project` and `X-Router-Session` headers and evaluates `s.guard`.
- `internal/budget` already scopes usage by `(projectID, sessionID)` in SQLite.

## Open questions

None

## Acceptance criteria

- [x] AC1: `Config.ResolveVirtualKey` matches configured `virtual_keys` using constant-time comparison. verified: ResolveVirtualKey uses subtle.ConstantTimeCompare
- [x] AC2: `resolveClientScope` and `budgetGuardForClient` isolate client telemetry attribution and enforce per-client session/daily budget limits in `handleOpenAIChat`. verified: resolveClientScope + budgetGuardForClient wired in openai.go
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M18.3 is checked off. verified: go test ./... and go build passed; ROADMAP.md M18.3 checked

## Steps

- [x] Add `VirtualKeyConfig` and `ResolveVirtualKey` to `internal/config/config.go` (AC1)
- [x] Create `internal/proxy/virtual_keys.go` and wire into `internal/proxy/openai.go` (AC2)
- [x] Add `internal/proxy/virtual_keys_test.go`, run `go test ./...` and `go build`, and check off M18.3 in `ROADMAP.md` (AC3)

## Risks

- Timing side-channel on virtual key lookup; mitigated by `crypto/subtle.ConstantTimeCompare`.

## Out of scope

- Dynamic runtime virtual key minting/revocation API.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 12:35 UTC, Gemini (review: pass): Fixed upstream Authorization stripping for virtual keys and wired resolveClientScope into newDispatchBudget. [reviewer: research-24318cec]
