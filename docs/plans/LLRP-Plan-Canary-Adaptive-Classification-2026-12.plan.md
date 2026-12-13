---
title: Plan - Feature: Canary Adaptive Classification
ticket: local://LLRP:LLRP-Plan-Canary-Adaptive-Classification-2026-12
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Canary-Adaptive-Classification-2026-12
agent: Gemini
branch: feat/canary-adaptive-classification
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: 7d5bc6a3-8684-4de3-bdc2-2f8252143a0a
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: adf86c9976ee9e4ca53dbf4ee27e221c2c38551c52abbb1ff7f29adf481064b6
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/50
---
# Canary Adaptive Classification

## Summary

Enable adaptive ranking for one opted-in free-pool classification cohort (`free_cloud.adaptive_routing`) with automatic fallback to static order on sparse evidence or any breached quality/fallback gate, plus a rollback drill test.

## Context

internal/config/free_cloud.go, internal/proxy/adaptive.go, internal/proxy/openai.go, ROADMAP.md

## Open questions

None

## Acceptance criteria

- [x] AC1: `FreeCloudConfig` supports `adaptive_routing` (`enabled`, `canary_tasks`, `min_samples` default 10, `max_fallback_rate` default 0.25, `max_error_rate` default 0.10). verified(test): AdaptiveRoutingConfig added to FreeCloudConfig with enabled, canary_tasks, min_samples, max_fallback_rate, max_error_rate.
- [x] AC2: `ApplyAdaptiveCanary` promotes `shadow.Top` to position 0 only when `enabled`, `taskKind` is opted in, `sampleCount >= min_samples`, and error/fallback rates are within gate thresholds; otherwise falls back cleanly to static order (`disabled`, `task_not_opted_in`, `sparse_evidence`, `gate_breached`). verified(test): ApplyAdaptiveCanary promotes shadow.Top only when enabled, opted in, sampleCount >= min_samples, and gates pass.
- [x] AC3: `internal/proxy/adaptive_test.go` verifies opted-in canary promotion, sparse-evidence fallback, breached-gate fallback, and rollback drill restoring static order. verified(test): TestApplyAdaptiveCanaryGatesAndRollback verifies promotion, sparse/breached fallback, and rollback drill.
- [x] AC4: `go test -v ./...` and `go build` pass. verified(cmd): go test ./... and go build exited 0.

## Steps

- [x] Add `AdaptiveRoutingConfig` to `internal/config/free_cloud.go`. (AC1)
- [x] Implement `ApplyAdaptiveCanary` in `internal/proxy/adaptive.go` and wire into `internal/proxy/openai.go` (`X-Router-Route-Reason`). (AC2)
- [x] Add tests in `internal/proxy/adaptive_test.go`, check off M16.2 in `ROADMAP.md`, and verify `go test -v ./...` and build. (AC3, AC4)

## Risks

Promoting an unstable model on sparse data; mitigated by `min_samples` gate and immediate fallback to static order on any breached threshold.

## Out of scope

Versioned ranking profiles, second-task promotion, and `llm-router stats` adaptive reporting (M16.3).

## Notes

User approval: "Please loop through milestone 16. Here, not using Codex usage, use the LLM router proxy including anti-gravity usage."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 10:56 UTC, Gemini (review: warn): Independent review warn: live errorRate wired from GetProviderStats and all tests/build pass; fallbackRate remains 0. [reviewer: 7d5bc6a3-8684-4de3-bdc2-2f8252143a0a]
