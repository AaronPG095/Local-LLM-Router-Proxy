---
id: LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12
title: Plan - Feature: Task-Aware Auto-Offload Policy Engine
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12
devTicketKey: LLRP:LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12
agent: Codex
---

# LLRP-Plan-Task-Aware-Auto-Offload-Policy-2026-12

## Summary
Add `IsBoundedFreeTask(task string) bool` and `EnforceFreeOnlyPolicy(task string, target string, allowPaidOverride bool) string` in `internal/router/` so bounded tasks (`summarize`, `classify`, `extract`, `log_trim`, `commit_msg`, `pr_summary`) route strictly to `router/free` or local `ollama:*` with zero paid fallback unless explicitly overridden.

## Context
- `ROADMAP.md` M28.1 requires routing bounded tasks strictly to `router/free` or `ollama:gemma4:*` with zero paid fallback unless explicitly overridden.

## Acceptance criteria
- [ ] AC1: `internal/router/auto_offload.go` implements `IsBoundedFreeTask(task string) bool` and `EnforceFreeOnlyPolicy(task, target string, allowPaidOverride bool) string`.
- [ ] AC2: Bounded tasks force `router/free` (unless `target` is already `router/free` or `ollama:*`) when `allowPaidOverride == false`.
- [ ] AC3: Unit tests in `internal/router/auto_offload_test.go` verify bounded tasks, local `ollama:*` passthrough, and `allowPaidOverride=true`, `go test ./internal/router` and `go build` pass, and `ROADMAP.md` M28.1 is checked off.

## Steps
- [ ] Create `internal/router/auto_offload.go` and `internal/router/auto_offload_test.go`.
- [ ] Run `go test ./internal/router` and `go build`.
- [ ] Check off M28.1 in `ROADMAP.md`.

## Risks
- None; pure policy helper.

## Out of scope
- Changing `never_downgrade` behavior for non-bounded coding tasks.
