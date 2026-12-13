---
title: Plan - Feature: Per Client Virtual Keys And Budget Scopes
ticket: local://LLRP:LLRP-Plan-Per-Client-Virtual-Keys-And-Budget-Scopes-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Per-Client-Virtual-Keys-And-Budget-Scopes-2026-12
agent: Gemini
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

- [ ] AC1: `Config.ResolveVirtualKey` matches configured `virtual_keys` using constant-time comparison.
- [ ] AC2: `resolveClientScope` and `budgetGuardForClient` isolate client telemetry attribution and enforce per-client session/daily budget limits in `handleOpenAIChat`.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M18.3 is checked off.

## Steps

- [ ] Add `VirtualKeyConfig` and `ResolveVirtualKey` to `internal/config/config.go` (AC1)
- [ ] Create `internal/proxy/virtual_keys.go` and wire into `internal/proxy/openai.go` (AC2)
- [ ] Add `internal/proxy/virtual_keys_test.go`, run `go test ./...` and `go build`, and check off M18.3 in `ROADMAP.md` (AC3)

## Risks

- Timing side-channel on virtual key lookup; mitigated by `crypto/subtle.ConstantTimeCompare`.

## Out of scope

- Dynamic runtime virtual key minting/revocation API.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
