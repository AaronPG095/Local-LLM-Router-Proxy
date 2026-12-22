---
title: Plan - Feature: Wire Model Discovery Steward
ticket: local://LLRP:LLRP-Plan-Wire-Model-Discovery-Steward-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Wire-Model-Discovery-Steward-2026-12
agent: Codex
branch: feat/m36-2-wire-model-discovery
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 242f1c7479ec9de28fa1d84ef9a2cde12e4f7d676ce7a7747bc126b154ef7548
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/117
---
# Wire Model Discovery Steward

## Summary

Wire `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels` (`internal/proxy/model_discovery.go`) into `StartStewardLoop` (`internal/proxy/steward_loop.go`) so the background steward automatically detects added and retired models on configured Ollama and OpenAI-compatible providers.

## Context

- `internal/proxy/model_discovery.go:14,51,87` defines `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels`, but none have production callers.
- `internal/proxy/steward_loop.go` already runs periodically via `internal/proxy/reload.go:140-143`.

## Open questions

None.

## Acceptance criteria

- [x] `DiscoverModelsOnce` helper in `internal/proxy/steward_loop.go` calls `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels` for configured providers and marks retired models stale (or logs added/retired diffs). verified: gpt-6.3-astra PASS and go test ./internal/proxy passed
- [x] `StartStewardLoop` invokes `DiscoverModelsOnce` on each steward tick (safe/non-fatal on unreachable providers). verified: gpt-6.3-astra PASS and go test ./internal/proxy passed
- [x] Unit tests in `internal/proxy/steward_discovery_test.go` verify added/retired detection and stale marking, and `go test ./internal/proxy` passes. verified: gpt-6.3-astra PASS and go test ./internal/proxy passed

## Steps

- [x] Add `DiscoverModelsOnce` in `internal/proxy/steward_loop.go` calling `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels`. verified: go test ./internal/proxy passed
- [x] Invoke `DiscoverModelsOnce` inside `StartStewardLoop`. verified: go test ./internal/proxy passed
- [x] Add `httptest` tests in `internal/proxy/steward_discovery_test.go`. verified: go test ./internal/proxy passed
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy passed

## Risks

- Transient provider network failures during discovery must never panic or mark healthy models stale; skip any provider whose discovery call returns an error.

## Out of scope

- Automatically rewriting `router.config.yaml` on disk from discovered models.

## Notes

Milestone 36.2 (`docs/ROADMAP.md`). Clears P0 dead-wiring finding for `model_discovery.go`.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 17:29 UTC, Codex (review: pass): DiscoverModelsOnce wired into StartStewardLoop calling DiscoverOllamaModels, DiscoverOpenAIModels, and DiffModels safely [reviewer: gpt-6.3-astra]
- 2026-12-22 17:30 UTC, Codex (review: pass): DiscoverModelsOnce wired into StartStewardLoop calling DiscoverOllamaModels, DiscoverOpenAIModels, and DiffModels safely [reviewer: gpt-6.3-astra]
