---
title: Plan - Feature: Steward Auto Apply
ticket: local://LLRP:LLRP-Plan-Steward-Auto-Apply-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Steward-Auto-Apply-2026-12
agent: Gemini
branch: feat/m19-3-steward-auto-apply
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: research-5e8e1df9
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 79e88d747c42df01d323e8653f3b996119b2bf2a85ce08bc572c27871f7f9e85
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/61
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

- [x] AC1: `TriggerAdminReload` and `RunStewardApply` reload the live proxy and verify `RunReplayGate`. verified: TriggerAdminReload and RunStewardApply tested in steward_apply_test.go
- [x] AC2: `bench -discover -apply` invokes `RunStewardApply` and exits non-zero on failure. verified: -apply and -proxy-url wired in bench/main.go
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M19.3 is checked off. verified: go test ./bench and go build passed; ROADMAP.md M19.3 checked

## Steps

- [x] Create `bench/steward_apply.go` with `TriggerAdminReload` and `RunStewardApply` (AC1)
- [x] Wire `-apply` and `-proxy-url` into `bench/main.go` (AC2)
- [x] Add `bench/steward_apply_test.go`, run `go test ./...` and `go build`, and check off M19.3 in `ROADMAP.md` (AC3)

## Risks

- Applying a broken config without verification; mitigated by `RunReplayGate` failing non-zero if any gate regresses.

## Out of scope

- Automatic git commit/push from `bench -discover -apply`.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 13:39 UTC, Gemini (review: pass): TriggerAdminReload, RunStewardApply, bench/main.go -apply wiring, and httptest coverage verified. [reviewer: research-5e8e1df9]
