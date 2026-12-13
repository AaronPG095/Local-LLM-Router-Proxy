---
title: Plan - Feature: Steward Auto Apply
ticket: local://LLRP:LLRP-Plan-Steward-Auto-Apply-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Steward-Auto-Apply-2026-12
agent: Gemini
---
# Steward Auto Apply

## Summary

Implement M19.3: add `TriggerAdminReload` and `RunStewardApply` in `bench/steward_apply.go` and wire `-apply` + `-proxy-url` into `bench/main.go` so `bench -discover -apply` triggers `POST /admin/reload` and verifies `-replay-gate`.

## Context

- `bench/main.go` already supports `-discover` and `-replay-gate`.
- `POST /admin/reload` was added in M17.1.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `TriggerAdminReload` and `RunStewardApply` reload the live proxy and verify `RunReplayGate`.
- [ ] AC2: `bench -discover -apply` invokes `RunStewardApply` and exits non-zero on failure.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M19.3 is checked off.

## Steps

- [ ] Create `bench/steward_apply.go` with `TriggerAdminReload` and `RunStewardApply` (AC1)
- [ ] Wire `-apply` and `-proxy-url` into `bench/main.go` (AC2)
- [ ] Add `bench/steward_apply_test.go`, run `go test ./...` and `go build`, and check off M19.3 in `ROADMAP.md` (AC3)

## Risks

- Applying a broken config without verification; mitigated by `RunReplayGate` failing non-zero if any gate regresses.

## Out of scope

- Automatic git commit/push from `bench -discover -apply`.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
