---
id: LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12
title: Plan - Feature: Free-Pool Quota and Cooldown Auto-Rebalancer
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12
devTicketKey: LLRP:LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12
agent: Codex
branch: feat/m28-2-rebalancer
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: b2a7a10f522d31361701bfca95cd089225c24b5ba8ab5c5724128bbbce543a8c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/90
---

# LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12

## Summary
Add `RebalanceFreeCandidates(candidates []string, tracker *ProviderTracker) []string` in `internal/proxy/rebalancer.go` to automatically deprioritize cooled-down/429'd providers and shift traffic to healthy free/local providers.

## Context
- `ROADMAP.md` M28.2 requires monitoring per-provider 429s/cooldowns and automatically shifting traffic across `groq`, `nvidia`, `cloudflare`, `cohere`, and `ollama` without manual intervention.

## Acceptance criteria
- [x] AC1: `internal/proxy/rebalancer.go` implements `RebalanceFreeCandidates(candidates []string, tracker *ProviderTracker) []string` which places healthy/non-cooled-down candidates first and cooled-down candidates last, preserving relative order. verified: go test ./internal/proxy
- [x] AC2: Unit tests in `internal/proxy/rebalancer_test.go` verify that a cooled-down `groq` candidate is shifted behind `nvidia` and `ollama` without dropping it. verified: go test ./internal/proxy
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M28.2 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Create `internal/proxy/rebalancer.go` and `internal/proxy/rebalancer_test.go`. verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy
- [x] Check off M28.2 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Nil `tracker`; return a copy of `candidates` unchanged.

## Out of scope
- External billing API polling.

## Progress log

- 2026-12-14 11:20 UTC, Other (review: pass): Pass: RebalanceFreeCandidates and IsInCooldown verified by go test ./internal/proxy. [reviewer: llm-router-offload]
