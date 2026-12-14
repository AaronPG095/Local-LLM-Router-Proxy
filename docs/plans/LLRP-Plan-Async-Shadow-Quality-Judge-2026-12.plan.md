---
title: Plan - Feature: Async Shadow Quality Judge
ticket: local://LLRP:LLRP-Plan-Async-Shadow-Quality-Judge-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Async-Shadow-Quality-Judge-2026-12
agent: Codex
branch: feat/m24-2-shadow-judge
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 9fe3d9dfadcd9ed17fe68e31a89167782e11fc7f1c41394fc8e0bb372c69b933
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/76
---
# Async Shadow Quality Judge

## Summary

Implement M24.2: add `ShadowJudge` (`internal/proxy/shadow_judge.go`) to asynchronously sample free-pool responses (default `5%`) against deterministic quality rubrics (non-empty content, JSON/tool-call schema validity) and record results into `eval_runs` via `Store.InsertEvalRun`.

## Context

- `internal/storage/eval_store.go` already provides `InsertEvalRun` and `GetEvalSummary`.
- `internal/proxy/schema_cascade.go` already provides `ValidateOpenAIStructuredResponse`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `ShadowJudge.SampleAndEvaluate` respects `sampleRate` (default `0.05`, clamped `[0, 1]`), scores responses deterministically, and records `EvalRun` asynchronously. verified: go test ./internal/proxy
- [x] AC2: `ShadowJudge.EvaluateSync` is deterministic and testable without sleeping. verified: go test ./internal/proxy
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M24.2 is checked off. verified: go test ./internal/proxy

## Steps

- [x] Create `internal/proxy/shadow_judge.go` with `ShadowJudge` (AC1, AC2) verified: go test ./internal/proxy
- [x] Add `internal/proxy/shadow_judge_test.go`, run `go test ./internal/proxy` + `go build`, and check off M24.2 in `ROADMAP.md` (AC3) verified: go test ./internal/proxy

## Risks

- Blocking request paths; mitigated by running `InsertEvalRun` in a background goroutine with a bounded timeout.

## Out of scope

- Paid LLM-as-a-judge upstream calls.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-14 09:48 UTC, Other (review: pass): Pass: ShadowJudge sampling, mutex protection, timeout goroutine, and eval_runs persistence verified by go test ./internal/proxy. [reviewer: llm-router-offload]
- 2026-12-14 09:48 UTC, Other (review: pass): Pass: ShadowJudge sampling, mutex protection, timeout goroutine, and eval_runs persistence verified by go test ./internal/proxy. [reviewer: llm-router-offload]
