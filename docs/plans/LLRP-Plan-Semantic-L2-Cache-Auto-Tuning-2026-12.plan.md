---
title: Plan - Feature: Semantic L2 Cache Auto Tuning
ticket: local://LLRP:LLRP-Plan-Semantic-L2-Cache-Auto-Tuning-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Semantic-L2-Cache-Auto-Tuning-2026-12
agent: Codex
---
# Semantic L2 Cache Auto Tuning

## Summary

Implement M23.3: add `TaskL2Policy` in `internal/cache/tuning.go` for per-task (`classify`, `extract`, `summarize`) cosine threshold & TTL auto-tuning clamped to `[0.92, 0.99]`, wired into `internal/cache/cache.go`.

## Context

- `internal/cache/cache.go` currently uses a single global similarity threshold and TTL for all L2 semantic cache entries.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `TaskL2Policy` returns tuned `(threshold, ttlSeconds)` for `classify`, `extract`, `summarize` and falls back to clamped defaults otherwise.
- [ ] AC2: `internal/cache/cache.go` applies `TaskL2Policy` using `req.TaskSchema` during L2 lookup and store.
- [ ] AC3: `go test ./internal/cache` and `go build` pass, and `ROADMAP.md` M23.3 is checked off.

## Steps

- [ ] Create `internal/cache/tuning.go` with `TaskL2Policy` (AC1)
- [ ] Wire `TaskL2Policy` into `internal/cache/cache.go` (AC2)
- [ ] Add `internal/cache/tuning_test.go`, run `go test ./internal/cache` + `go build`, and check off M23.3 in `ROADMAP.md` (AC3)

## Risks

- False semantic hits if threshold is too low; mitigated by clamping all thresholds to `[0.92, 0.99]`.

## Out of scope

- Per-tenant dynamic online threshold adaptation.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
