---
title: Plan - Feature: Reserve Before Dispatch
ticket: local://LLRP:LLRP-Plan-Reserve-Before-Dispatch-2026-12
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Reserve-Before-Dispatch-2026-12
agent: Gemini
branch: feat/reserve-before-dispatch
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-09
reviewedBy: Codex
reviewVerdict: pass
baseBranch: main
reviewFingerprint: 7a890ddb4baa2c3cd03662a37232ce4333d750b1d05c160b67c93025f62d4bb5
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/43
---
# Reserve Before Dispatch

## Summary

Reserve estimated input + bounded output tokens per upstream attempt before dispatch against both in-memory provider TPM/TPD headroom (`ProviderTracker`) and SQLite session/project hard caps (`budget_reservations` table), settling each attempt atomically by attempt ID on completion, cancellation, missing usage, or proxy restart.

## Context

internal/proxy/cooldown.go, internal/proxy/fallback.go, internal/budget/guard.go, internal/storage/sqlite.go

## Open questions

None

## Acceptance criteria

- [x] AC1: `ProviderTracker` reserves estimated tokens before dispatch and settles (adjusts/releases) the reservation by attempt ID when actual usage is known or the attempt fails/cancels. verified(test): Provider quota concurrency, HTTP cancellation, missing usage, and Anthropic retry and actual settlement tests passed.
- [x] AC2: `storage.Store` + `budget.Guard` support transactional `Reserve(ctx, attemptID, projectID, sessionID, estTokens, estCost, neverDowngrade)` and `Settle(ctx, attemptID, actualTokens, actualCost)` in SQLite (`budget_reservations` table), releasing stale/unsettled reservations on restart or TTL expiry. verified(test): SQLite tests passed for concurrent admission across connections, idempotent settlement, restart cleanup, and expiry while open.
- [x] AC3: Concurrent requests cannot overshoot `max_tpm`, `max_tpd`, or session/project hard caps; cancellation, missing usage, and restart each have explicit passing tests. verified(test): Concurrent estimates respect TPM, TPD, session and project limits. Cancellation, missing usage and restart tests passed.
- [x] AC4: `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router` pass. verified(cmd): go test -v ./... passed in the worktree. go build -o bin/llm-router.exe ./cmd/router passed in a source-identical verification copy because running router processes lock the worktree executable.

## Steps

- [x] Add `budget_reservations` migration + transactional `ReserveBudget` / `SettleBudget` / `ExpireStaleReservations` in `internal/storage/sqlite.go` and `internal/budget/guard.go`. (AC2, AC3)
- [x] Add token reservation + settlement by attempt ID to `ProviderTracker` (`internal/proxy/cooldown.go`) and wire pre-dispatch reservation + settlement into `internal/proxy/fallback.go` and handlers. (AC1, AC3)
- [x] Add concurrency, cancellation, missing-usage, and restart tests (`*_test.go`), check off M14.2 in `ROADMAP.md`, and verify `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router`. (AC1, AC2, AC3, AC4)

## Risks

Leaking reservations on panic/cancel or deadlocking SQLite under concurrency; mitigated by `defer` settlement on attempt ID, short single-statement transactions, and TTL cleanup on startup.

## Out of scope

Pre-commit retry budget / trial expiry enforcement (M14.3).

## Notes

User approval: "Plan approved. Implement using Codex usage. Loop through milestone 14"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-09 11:30 UTC, Codex (review: pass): Codex implemented M14.2 (SQLite + ProviderTracker token reservations & settlement), all Go tests and build passed, and independent review passed.
