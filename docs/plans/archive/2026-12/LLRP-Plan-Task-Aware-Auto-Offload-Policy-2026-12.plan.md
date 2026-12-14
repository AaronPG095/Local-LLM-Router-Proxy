---
id: LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12
title: Plan - Feature: Task-Aware Auto-Offload Policy Engine
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12
devTicketKey: LLRP:LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12
agent: Codex
branch: feat/m28-1-auto-offload-policy
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: bcbb2953e1454f981fc9fa9b5255a2837629e185bf9d71c77d13479d3d138d0f
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/89
---

# LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12

## Summary
Add `IsBoundedFreeTask(task string) bool` and `EnforceFreeOnlyPolicy(task string, target string, allowPaidOverride bool) string` in `internal/router/` so bounded tasks (`summarize`, `classify`, `extract`, `log_trim`, `commit_msg`, `pr_summary`) route strictly to `router/free` or local `ollama:*` with zero paid fallback unless explicitly overridden.

## Context
- `ROADMAP.md` M28.1 requires routing bounded tasks strictly to `router/free` or `ollama:gemma4:*` with zero paid fallback unless explicitly overridden.

## Acceptance criteria
- [x] AC1: `internal/router/auto_offload.go` implements `IsBoundedFreeTask(task string) bool` and `EnforceFreeOnlyPolicy(task, target string, allowPaidOverride bool) string`. verified: go test ./internal/router
- [x] AC2: Bounded tasks force `router/free` (unless `target` is already `router/free` or `ollama:*`) when `allowPaidOverride == false`. verified: go test ./internal/router
- [x] AC3: Unit tests in `internal/router/auto_offload_test.go` verify bounded tasks, local `ollama:*` passthrough, and `allowPaidOverride=true`, `go test ./internal/router` and `go build` pass, and `ROADMAP.md` M28.1 is checked off. verified: go test ./internal/router

## Steps
- [x] Create `internal/router/auto_offload.go` and `internal/router/auto_offload_test.go`. verified: go test ./internal/router
- [x] Run `go test ./internal/router` and `go build`. verified: go test ./internal/router
- [x] Check off M28.1 in `ROADMAP.md`. verified: go test ./internal/router

## Risks
- None; pure policy helper.

## Out of scope
- Changing `never_downgrade` behavior for non-bounded coding tasks.

## Progress log

- 2026-12-14 11:16 UTC, Other (review: pass): Pass: IsBoundedFreeTask and EnforceFreeOnlyPolicy verified by go test ./internal/router. [reviewer: llm-router-offload]
