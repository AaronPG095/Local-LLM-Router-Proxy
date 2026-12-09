---
title: Plan - Feature: Bound Retries And Trial Exposure
ticket: local://LLRP:LLRP-Plan-Bound-Retries-And-Trial-Exposure-2026-12
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Bound-Retries-And-Trial-Exposure-2026-12
agent: Gemini
branch: feat/bound-retries-and-trial-exposure
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-09
reviewedBy: Codex
reviewVerdict: pass
baseBranch: main
reviewFingerprint: 5fb11217371d60fb43f76b033bb77add34c27976d4a147db87a89db143493e88
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/44
---
# Bound Retries And Trial Exposure

## Summary

Bound each request to a configurable pre-commit fallback budget (`max_fallback_attempts` / default bounded cap), enforce trial expiry (`trial_expires_at`) and billing-control checks (`hard_stop_attested` / `no_billing_attested`) before dispatch and in `doctor`, and clamp cooldown / `Retry-After` handling strictly within the caller's request deadline.

## Context

internal/proxy/fallback.go, internal/proxy/cooldown.go, internal/config/free_cloud.go, internal/proxy/doctor.go

## Open questions

None

## Acceptance criteria

- [x] AC1: Each request has a single bounded pre-commit fallback budget (`server.max_fallback_attempts`, default e.g. 3), and zero fallback occurs after the first response byte commits. verified(test): Shared budget, redirect replay, and post-commit stream failure fault tests passed.
- [x] AC2: `AttestedFreeProviderConfig` supports optional `trial_expires_at` (RFC3339 or `YYYY-MM-DD`); expired trials are rejected before dispatch (`trial_expired`), excluded from `router/free`, and reported by `doctor --json` with reason code `trial_expired`. verified(test): Expiry validation, free-pool filtering, zero trial dispatch, and doctor reporting tests passed.
- [x] AC3: Cooldown and `Retry-After` are clamped within the caller deadline (never blocking past `ctx.Deadline()`). verified(test): Retry-After header and stored cooldown deadline fault test passed.
- [x] AC4: Fault tests prove bounded attempts, zero dispatch to expired/unverified trials, deadline-clamped `Retry-After`, and `go test -v ./...` + `go build -o bin/llm-router.exe ./cmd/router` pass. verified(test): go test -v ./... and go build -o a temporary llm-router-m143.exe ./cmd/router both exited 0.

## Steps

- [x] Add `trial_expires_at` (`AttestedFreeProviderConfig`) and `max_fallback_attempts` (`ServerConfig`) to `internal/config/` with validation + `doctor` `trial_expired` reason code. (AC1, AC2)
- [x] Enforce pre-commit fallback budget, trial expiry check, and deadline-clamped `Retry-After` in `internal/proxy/fallback.go`, `internal/proxy/free_pool.go`, and `internal/proxy/cooldown.go`. (AC1, AC2, AC3)
- [x] Add fault tests (`*_test.go`), check off M14.3 in `ROADMAP.md`, and verify `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router`. (AC1, AC2, AC3, AC4)

## Risks

Breaking existing multi-provider fallback tests that expect >3 candidates; mitigated by setting default `max_fallback_attempts` high enough for normal pools (or configurable) while strictly bounding it, and testing explicit small budgets.

## Out of scope

Shared 4-adapter dispatch parity (M15.1) and cache versioning (M15.2).

## Notes

User approval: "Plan approved. Implement using Codex usage. Loop through milestone 14"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-09 11:44 UTC, Codex (review: pass): Codex implemented M14.3 (bounded pre-commit fallback budget, trial_expires_at, deadline-clamped Retry-After), all Go tests and build passed, and independent review passed.
