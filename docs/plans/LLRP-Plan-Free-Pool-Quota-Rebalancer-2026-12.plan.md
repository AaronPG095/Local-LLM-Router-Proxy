---
id: LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12
title: Plan - Feature: Free-Pool Quota and Cooldown Auto-Rebalancer
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12
devTicketKey: LLRP:LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12
agent: Codex
---

# LLRP-Plan-Free-Pool-Quota-Rebalancer-2026-12

## Summary
Add `RebalanceFreeCandidates(candidates []string, tracker *ProviderTracker) []string` in `internal/proxy/rebalancer.go` to automatically deprioritize cooled-down/429'd providers and shift traffic to healthy free/local providers.

## Context
- `ROADMAP.md` M28.2 requires monitoring per-provider 429s/cooldowns and automatically shifting traffic across `groq`, `nvidia`, `cloudflare`, `cohere`, and `ollama` without manual intervention.

## Acceptance criteria
- [ ] AC1: `internal/proxy/rebalancer.go` implements `RebalanceFreeCandidates(candidates []string, tracker *ProviderTracker) []string` which places healthy/non-cooled-down candidates first and cooled-down candidates last, preserving relative order.
- [ ] AC2: Unit tests in `internal/proxy/rebalancer_test.go` verify that a cooled-down `groq` candidate is shifted behind `nvidia` and `ollama` without dropping it.
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M28.2 is checked off.

## Steps
- [ ] Create `internal/proxy/rebalancer.go` and `internal/proxy/rebalancer_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M28.2 in `ROADMAP.md`.

## Risks
- Nil `tracker`; return a copy of `candidates` unchanged.

## Out of scope
- External billing API polling.
