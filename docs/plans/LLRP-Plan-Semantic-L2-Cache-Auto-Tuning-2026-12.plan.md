---
title: Plan - Feature: Semantic L2 Cache Auto Tuning
ticket: local://LLRP:LLRP-Plan-Semantic-L2-Cache-Auto-Tuning-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Semantic-L2-Cache-Auto-Tuning-2026-12
agent: Codex
branch: feat/m23-3-l2-cache-tuning
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: c8804d5619be6a761377e6032d3c702927d94d176c2272fb6236e2c63a59be2c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/74
---
# Semantic L2 Cache Auto Tuning

## Summary

Implement M23.3: add `TaskL2Policy` in `internal/cache/tuning.go` for per-task (`classify`, `extract`, `summarize`) cosine threshold & TTL auto-tuning clamped to `[0.92, 0.99]`, wired into `internal/cache/cache.go`.

## Context

- `internal/cache/cache.go` currently uses a single global similarity threshold and TTL for all L2 semantic cache entries.

## Open questions

None

## Acceptance criteria

- [x] AC1: `TaskL2Policy` returns tuned `(threshold, ttlSeconds)` for `classify`, `extract`, `summarize` and falls back to clamped defaults otherwise. verified: TestTaskL2PolicyTaskOverrides + TestTaskL2PolicyFallbackAndThresholdClamping passed
- [x] AC2: `internal/cache/cache.go` applies `TaskL2Policy` using `req.TaskSchema` during L2 lookup and store. verified: TaskL2Policy wired into internal/cache/cache.go
- [x] AC3: `go test ./internal/cache` and `go build` pass, and `ROADMAP.md` M23.3 is checked off. verified: go test ./internal/cache and go build passed; ROADMAP.md M23.3 checked

## Steps

- [x] Create `internal/cache/tuning.go` with `TaskL2Policy` (AC1)
- [x] Wire `TaskL2Policy` into `internal/cache/cache.go` (AC2)
- [x] Add `internal/cache/tuning_test.go`, run `go test ./internal/cache` + `go build`, and check off M23.3 in `ROADMAP.md` (AC3)

## Risks

- False semantic hits if threshold is too low; mitigated by clamping all thresholds to `[0.92, 0.99]`.

## Out of scope

- Per-tenant dynamic online threshold adaptation.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:41 UTC, Other (review: pass): TaskL2Policy, cache.go wiring, and unit tests verified. [reviewer: llm-router-offload]
