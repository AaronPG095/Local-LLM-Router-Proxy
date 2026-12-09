---
title: Plan - Feature: Reserve Before Dispatch
ticket: local://LLRP:LLRP-Plan-Reserve-Before-Dispatch-2026-12
status: planned
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Reserve-Before-Dispatch-2026-12
agent: Gemini
---
# Reserve Before Dispatch

## Summary

Reserve estimated input + bounded output tokens per upstream attempt before dispatch against both in-memory provider TPM/TPD headroom (`ProviderTracker`) and SQLite session/project hard caps (`budget_reservations` table), settling each attempt atomically by attempt ID on completion, cancellation, missing usage, or proxy restart.

## Context

internal/proxy/cooldown.go, internal/proxy/fallback.go, internal/budget/guard.go, internal/storage/sqlite.go

## Open questions

None

## Acceptance criteria

- [ ] AC1: `ProviderTracker` reserves estimated tokens before dispatch and settles (adjusts/releases) the reservation by attempt ID when actual usage is known or the attempt fails/cancels.
- [ ] AC2: `storage.Store` + `budget.Guard` support transactional `Reserve(ctx, attemptID, projectID, sessionID, estTokens, estCost, neverDowngrade)` and `Settle(ctx, attemptID, actualTokens, actualCost)` in SQLite (`budget_reservations` table), releasing stale/unsettled reservations on restart or TTL expiry.
- [ ] AC3: Concurrent requests cannot overshoot `max_tpm`, `max_tpd`, or session/project hard caps; cancellation, missing usage, and restart each have explicit passing tests.
- [ ] AC4: `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router` pass.

## Steps

- [ ] Add `budget_reservations` migration + transactional `ReserveBudget` / `SettleBudget` / `ExpireStaleReservations` in `internal/storage/sqlite.go` and `internal/budget/guard.go`. (AC2, AC3)
- [ ] Add token reservation + settlement by attempt ID to `ProviderTracker` (`internal/proxy/cooldown.go`) and wire pre-dispatch reservation + settlement into `internal/proxy/fallback.go` and handlers. (AC1, AC3)
- [ ] Add concurrency, cancellation, missing-usage, and restart tests (`*_test.go`), check off M14.2 in `ROADMAP.md`, and verify `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router`. (AC1, AC2, AC3, AC4)

## Risks

Leaking reservations on panic/cancel or deadlocking SQLite under concurrency; mitigated by `defer` settlement on attempt ID, short single-statement transactions, and TTL cleanup on startup.

## Out of scope

Pre-commit retry budget / trial expiry enforcement (M14.3).

## Notes

User approval: "Plan approved. Implement using Codex usage. Loop through milestone 14"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
