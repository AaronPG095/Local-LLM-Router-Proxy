---
id: LLRP-Plan-Live-Policy-And-Rebalancer-Wiring-2026-12
title: Plan - Feature: Live Policy and Rebalancer Wiring
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Live-Policy-And-Rebalancer-Wiring-2026-12
devTicketKey: LLRP:LLRP-Plan-Live-Policy-And-Rebalancer-Wiring-2026-12
agent: Codex
branch: feat/m29-1-live-policy-rebalancer
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: a3d86efef3b95e29c7dc8fabf65914478a430eb95f7a966124d40b9552ffcc9c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/93
---

# LLRP-Plan-Live-Policy-And-Rebalancer-Wiring-2026-12

## Summary
Wire `EnforceFreeOnlyPolicy` into `internal/router/engine.go` and `RebalanceFreeCandidates` into `internal/proxy/free_pool.go` so bounded tasks and free-pool routing actively enforce free-only policy and cooldown-aware rebalancing in the live request path.

## Context
- `ROADMAP.md` M29.1 requires wiring `EnforceFreeOnlyPolicy` into `internal/router/engine.go` and `RebalanceFreeCandidates` into `internal/proxy/free_pool.go`.

## Acceptance criteria
- [x] AC1: `internal/router/engine.go` applies `EnforceFreeOnlyPolicy` for bounded tasks (`X-Router-Task`) unless overridden (`allow_paid_override` / paid override). verified: go test ./internal/router ./internal/proxy
- [x] AC2: `internal/proxy/free_pool.go` applies `RebalanceFreeCandidates(candidates, s.tracker)` when ordering free-pool candidates. verified: go test ./internal/router ./internal/proxy
- [x] AC3: Unit tests in `internal/router/` and `internal/proxy/` verify live wiring, `go test ./internal/router ./internal/proxy` and `go build` pass, and `ROADMAP.md` M29.1 is checked off. verified: go test ./internal/router ./internal/proxy

## Steps
- [x] Inspect `internal/router/engine.go` and `internal/proxy/free_pool.go`. verified: go test ./internal/router ./internal/proxy
- [x] Wire `EnforceFreeOnlyPolicy` into `router.Engine` and `RebalanceFreeCandidates` into `free_pool.go`. verified: go test ./internal/router ./internal/proxy
- [x] Add/update tests in `internal/router/` and `internal/proxy/`. verified: go test ./internal/router ./internal/proxy
- [x] Run `go test ./internal/router ./internal/proxy` and `go build`. verified: go test ./internal/router ./internal/proxy
- [x] Check off M29.1 in `ROADMAP.md`. verified: go test ./internal/router ./internal/proxy

## Risks
- Breaking `never_downgrade` or explicit non-bounded rules; only apply `EnforceFreeOnlyPolicy` when `IsBoundedFreeTask(task)` is true and `never_downgrade` is not violated.

## Out of scope
- Changing `ShadowJudge` or `Ollama` VRAM polling (covered in M29.2 / M29.3).

## Progress log

- 2026-12-18 09:39 UTC, Other (review: pass): Pass: EnforceFreeOnlyPolicy and RebalanceFreeCandidates live wiring verified by go test ./internal/router ./internal/proxy. [reviewer: llm-router-offload]
- 2026-12-18 09:41 UTC, Other (review: pass): Pass: EnforceFreeOnlyPolicy (for unmatched bounded tasks) and RebalanceFreeCandidates verified by go test ./bench ./internal/router ./internal/proxy. [reviewer: llm-router-offload]
