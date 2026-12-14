---
title: Plan - Feature: Automated Golden Task Eval CLI
ticket: local://LLRP:LLRP-Plan-Automated-Golden-Task-Eval-CLI-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Automated-Golden-Task-Eval-CLI-2026-12
agent: Codex
---
# Automated Golden Task Eval CLI

## Summary

Implement M24.1: add `eval_runs` SQLite persistence (`internal/storage/eval_store.go`) and `llm-router eval` (`cmd/router/eval.go` + `cmd/router/main.go`) to score golden coding/extraction/summarization rubrics against the proxy and record pass rate + latency in SQLite.

## Context

- `cmd/router/main.go` dispatches subcommands (`doctor`, `stats`, `wire`).
- `internal/storage/sqlite.go` manages SQLite migrations.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `internal/storage/eval_store.go` persists and summarizes `eval_runs` in SQLite.
- [ ] AC2: `llm-router eval` runs golden tasks against `--url` (default `http://127.0.0.1:8787`), scores deterministic rubrics, writes to SQLite, and prints a Markdown summary.
- [ ] AC3: `go test ./internal/storage ./cmd/router` and `go build` pass, and `ROADMAP.md` M24.1 is checked off.

## Steps

- [ ] Add `eval_runs` migration and `InsertEvalRun`/`GetEvalSummary` in `internal/storage/eval_store.go` (AC1)
- [ ] Implement `cmd/router/eval.go` and dispatch `eval` in `cmd/router/main.go` (AC2)
- [ ] Add `cmd/router/eval_test.go`, run `go test ./internal/storage ./cmd/router` + `go build`, and check off M24.1 in `ROADMAP.md` (AC3)

## Risks

- Live network calls in unit tests; mitigated by using `httptest.NewServer` and `t.TempDir()` SQLite DBs in `eval_test.go`.

## Out of scope

- Async shadow quality judge (M24.2) and Dashboard leaderboard UI (M24.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
