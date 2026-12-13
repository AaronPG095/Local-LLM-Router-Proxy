---
title: Plan - Feature: Split Core Hotspots
ticket: local://LLRP:LLRP-Plan-Split-Core-Hotspots-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Split-Core-Hotspots-2026-12
agent: Gemini
---
# Split Core Hotspots

## Summary

Implement M18.1: split `internal/storage/sqlite.go` and `internal/proxy/cooldown.go` into focused files (`<350` lines each) with zero behavior change.

## Context

- `internal/storage/sqlite.go` is ~678 lines covering core DB/migrations, budget reservations, and metrics/shadow queries.
- `internal/proxy/cooldown.go` is ~518 lines covering attempt/token reservations, rate-limit/cooldown status, and per-model health/ranking.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `internal/storage/sqlite.go`, `budget_store.go`, and `metrics_store.go` are each `<350` lines.
- [ ] AC2: `internal/proxy/cooldown.go`, `cooldown_status.go`, and `model_health.go` are each `<350` lines.
- [ ] AC3: `go test ./...` and `go build` pass with zero behavior change, and `ROADMAP.md` M18.1 is checked off.

## Steps

- [ ] Split `internal/storage/sqlite.go` into `sqlite.go`, `budget_store.go`, and `metrics_store.go` (AC1)
- [ ] Split `internal/proxy/cooldown.go` into `cooldown.go`, `cooldown_status.go`, and `model_health.go` (AC2)
- [ ] Verify line counts (`<350`), run `go test ./...` and `go build`, and check off M18.1 in `ROADMAP.md` (AC3)

## Risks

- Accidental signature or import drift during file split; mitigated by `go test ./...` and `go build`.

## Out of scope

- Any behavior or API changes.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
