---
title: Plan - Feature: Replay Gate Workloads
ticket: local://LLRP:LLRP-Plan-Replay-Gate-Workloads-2026-12
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Replay-Gate-Workloads-2026-12
agent: Gemini
branch: feat/replay-gate-workloads
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-12
reviewedBy: Codex
reviewVerdict: pass
baseBranch: main
reviewFingerprint: bec9f6210c65d601dc6050c0890f1710a8d565f0fd9db3da10a889d19cc51ef7
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/48
---
# Replay Gate Workloads

## Summary

Extend `bench` with versioned synthetic workloads (`classify`, `extract`, `summarize`, bounded coding) against an in-process mock proxy/upstream harness, capturing pass rate, fallback frequency, and p95 TTFB as a deterministic CI ratchet gate.

## Context

bench/main.go, bench/discover.go, .github/workflows/ci.yml, ROADMAP.md

## Open questions

None

## Acceptance criteria

- [x] AC1: `bench` exposes a deterministic `-replay-gate` mode (and `RunReplayGate` helper) with versioned synthetic workloads covering `classify`, `extract`, `summarize`, and bounded coding (`draft_tests`/`boilerplate`). verified(test): bench -replay-gate runs v1 synthetic workloads (classify, extract, summarize, draft_tests, boilerplate) in-process.
- [x] AC2: `RunReplayGate` measures and asserts pass rate (`>= 100%` on deterministic contract cases), fallback frequency, and p95 TTFB against recorded baseline thresholds, failing non-zero on regression. verified(test): RunReplayGate asserts pass rate (5/5), fallback frequency (0), and p95 TTFB (5.76ms) against ratchet thresholds.
- [x] AC3: Automated tests in `bench/` verify the replay gate passes on clean fixtures and fails on simulated quality/fallback/latency regressions, and `.github/workflows/ci.yml` runs the replay gate. verified(test): bench/replay_gate_test.go verifies clean pass + quality/fallback/latency regression failures; ci.yml runs -replay-gate.
- [x] AC4: `go test -v ./...` and `go build` pass. verified(cmd): go test -v ./... and go build exited 0.

## Steps

- [x] Implement versioned synthetic replay workloads and `RunReplayGate` (`bench/replay_gate.go` + `-replay-gate` flag in `bench/main.go`). (AC1, AC2)
- [x] Add deterministic contract & regression tests in `bench/replay_gate_test.go` and wire `go run ./bench -replay-gate` into `.github/workflows/ci.yml`. (AC2, AC3)
- [x] Check off M15.3 in `ROADMAP.md` and run `go test -v ./...` + `go build`. (AC4)

## Risks

Flaky p95 TTFB thresholds in CI; mitigated by using an in-process `httptest.NewServer` mock with generous deterministic p95 ceiling and explicit regression-injection tests.

## Out of scope

Shadow-ranking models (M16.1) and live cloud canarying (M16.2).

## Notes

User approval: "Okay then please loop through milestone 15 using Codex"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-12 10:26 UTC, Codex (review: pass): Codex implemented M15.3 (versioned synthetic replay workloads + CI ratchet gate), all Go tests, replay-gate CLI, and builds passed.
