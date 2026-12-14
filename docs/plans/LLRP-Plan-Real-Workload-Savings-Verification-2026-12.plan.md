---
id: LLRP-Plan-Real-Workload-Savings-Verification-2026-12
title: Plan - Feature: Real-Workload Savings Verification
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Real-Workload-Savings-Verification-2026-12
devTicketKey: LLRP:LLRP-Plan-Real-Workload-Savings-Verification-2026-12
agent: Codex
---

# LLRP-Plan-Real-Workload-Savings-Verification-2026-12

## Summary
Add a real-workload savings verification suite (`bench/savings_verify_test.go`) that replays representative bounded + coding workloads against a `storage.Store`, measuring free-cloud vs. local vs. paid tokens, delegation coverage (`>=80%`), and zero unauthorized paid fallback.

## Context
- `ROADMAP.md` M28.4 requires replaying representative development workflows to measure actual free-cloud vs. local vs. paid tokens, delegation coverage, and zero unauthorized paid fallback.

## Acceptance criteria
- [ ] AC1: `bench/savings_verify_test.go` replays representative workloads (`summarize`, `classify`, `extract`, `commit_msg`, `draft_tests`, `implement_feature`) into `storage.Store` and asserts `FreePoolUtilizationPct >= 80.0` and `PaidFallbackCount == 0`.
- [ ] AC2: `go test ./bench` and `go build` pass.
- [ ] AC3: `ROADMAP.md` M28.4 is checked off.

## Steps
- [ ] Create `bench/savings_verify_test.go`.
- [ ] Run `go test ./bench` and `go build`.
- [ ] Check off M28.4 in `ROADMAP.md`.

## Risks
- None; deterministic SQLite + in-memory replay test.

## Out of scope
- Live paid API calls during unit tests.
