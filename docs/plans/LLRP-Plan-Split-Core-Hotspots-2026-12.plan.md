---
title: Plan - Feature: Split Core Hotspots
ticket: local://LLRP:LLRP-Plan-Split-Core-Hotspots-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Split-Core-Hotspots-2026-12
agent: Gemini
branch: feat/m18-1-split-core-hotspots
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: research-bb8539ea
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 8229a2248a501fc2c34c432f3f33a7e894597d7a76c6c0dca83030e932b519c9
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/56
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

- [x] AC1: `internal/storage/sqlite.go`, `budget_store.go`, and `metrics_store.go` are each `<350` lines. verified: sqlite.go (276L), budget_store.go (157L), metrics_store.go (262L)
- [x] AC2: `internal/proxy/cooldown.go`, `cooldown_status.go`, and `model_health.go` are each `<350` lines. verified: cooldown.go (238L), cooldown_status.go (208L), model_health.go (137L)
- [x] AC3: `go test ./...` and `go build` pass with zero behavior change, and `ROADMAP.md` M18.1 is checked off. verified: go test ./... and go build passed; ROADMAP.md M18.1 checked

## Steps

- [x] Split `internal/storage/sqlite.go` into `sqlite.go`, `budget_store.go`, and `metrics_store.go` (AC1)
- [x] Split `internal/proxy/cooldown.go` into `cooldown.go`, `cooldown_status.go`, and `model_health.go` (AC2)
- [x] Verify line counts (`<350`), run `go test ./...` and `go build`, and check off M18.1 in `ROADMAP.md` (AC3)

## Risks

- Accidental signature or import drift during file split; mitigated by `go test ./...` and `go build`.

## Out of scope

- Any behavior or API changes.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 12:18 UTC, Gemini (review: pass): All 6 split files <350 lines with zero behavior change. [reviewer: research-bb8539ea]
