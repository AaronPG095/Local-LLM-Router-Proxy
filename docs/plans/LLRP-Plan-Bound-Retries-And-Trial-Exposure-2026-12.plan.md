---
title: Plan - Feature: Bound Retries And Trial Exposure
ticket: local://LLRP:LLRP-Plan-Bound-Retries-And-Trial-Exposure-2026-12
status: planned
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Bound-Retries-And-Trial-Exposure-2026-12
agent: Gemini
---
# Bound Retries And Trial Exposure

## Summary

Bound each request to a configurable pre-commit fallback budget (`max_fallback_attempts` / default bounded cap), enforce trial expiry (`trial_expires_at`) and billing-control checks (`hard_stop_attested` / `no_billing_attested`) before dispatch and in `doctor`, and clamp cooldown / `Retry-After` handling strictly within the caller's request deadline.

## Context

internal/proxy/fallback.go, internal/proxy/cooldown.go, internal/config/free_cloud.go, internal/proxy/doctor.go

## Open questions

None

## Acceptance criteria

- [ ] AC1: Each request has a single bounded pre-commit fallback budget (`server.max_fallback_attempts`, default e.g. 3), and zero fallback occurs after the first response byte commits.
- [ ] AC2: `AttestedFreeProviderConfig` supports optional `trial_expires_at` (RFC3339 or `YYYY-MM-DD`); expired trials are rejected before dispatch (`trial_expired`), excluded from `router/free`, and reported by `doctor --json` with reason code `trial_expired`.
- [ ] AC3: Cooldown and `Retry-After` are clamped within the caller deadline (never blocking past `ctx.Deadline()`).
- [ ] AC4: Fault tests prove bounded attempts, zero dispatch to expired/unverified trials, deadline-clamped `Retry-After`, and `go test -v ./...` + `go build -o bin/llm-router.exe ./cmd/router` pass.

## Steps

- [ ] Add `trial_expires_at` (`AttestedFreeProviderConfig`) and `max_fallback_attempts` (`ServerConfig`) to `internal/config/` with validation + `doctor` `trial_expired` reason code. (AC1, AC2)
- [ ] Enforce pre-commit fallback budget, trial expiry check, and deadline-clamped `Retry-After` in `internal/proxy/fallback.go`, `internal/proxy/free_pool.go`, and `internal/proxy/cooldown.go`. (AC1, AC2, AC3)
- [ ] Add fault tests (`*_test.go`), check off M14.3 in `ROADMAP.md`, and verify `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router`. (AC1, AC2, AC3, AC4)

## Risks

Breaking existing multi-provider fallback tests that expect >3 candidates; mitigated by setting default `max_fallback_attempts` high enough for normal pools (or configurable) while strictly bounding it, and testing explicit small budgets.

## Out of scope

Shared 4-adapter dispatch parity (M15.1) and cache versioning (M15.2).

## Notes

User approval: "Plan approved. Implement using Codex usage. Loop through milestone 14"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
