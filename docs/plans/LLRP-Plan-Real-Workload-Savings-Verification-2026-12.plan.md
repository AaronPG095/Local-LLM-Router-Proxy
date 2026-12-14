---
id: LLRP-Plan-Real-Workload-Savings-Verification-2026-12
title: Plan - Feature: Real-Workload Savings Verification
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Real-Workload-Savings-Verification-2026-12
devTicketKey: LLRP:LLRP-Plan-Real-Workload-Savings-Verification-2026-12
agent: Codex
branch: feat/m28-4-savings-verification
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 87f4a4139a68ab9d175a0615561cad6f4f9f91e8deab40c9472111874869efdb
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/92
---

# LLRP-Plan-Real-Workload-Savings-Verification-2026-12

## Summary
Add a real-workload savings verification suite (`bench/savings_verify_test.go`) that replays representative bounded + coding workloads against a `storage.Store`, measuring free-cloud vs. local vs. paid tokens, delegation coverage (`>=80%`), and zero unauthorized paid fallback.

## Context
- `ROADMAP.md` M28.4 requires replaying representative development workflows to measure actual free-cloud vs. local vs. paid tokens, delegation coverage, and zero unauthorized paid fallback.

## Acceptance criteria
- [x] AC1: `bench/savings_verify_test.go` replays representative workloads (`summarize`, `classify`, `extract`, `commit_msg`, `draft_tests`, `implement_feature`) into `storage.Store` and asserts `FreePoolUtilizationPct >= 80.0` and `PaidFallbackCount == 0`. verified: go test ./bench
- [x] AC2: `go test ./bench` and `go build` pass. verified: go test ./bench
- [x] AC3: `ROADMAP.md` M28.4 is checked off. verified: go test ./bench

## Steps
- [x] Create `bench/savings_verify_test.go`. verified: go test ./bench
- [x] Run `go test ./bench` and `go build`. verified: go test ./bench
- [x] Check off M28.4 in `ROADMAP.md`. verified: go test ./bench

## Risks
- None; deterministic SQLite + in-memory replay test.

## Out of scope
- Live paid API calls during unit tests.

## Progress log

- 2026-12-14 11:28 UTC, Other (review: pass): Pass: TestRealWorkloadSavingsVerification verified by go test ./bench. [reviewer: llm-router-offload]
