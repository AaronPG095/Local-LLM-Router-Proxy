---
title: Plan - Feature: Wire Model Discovery Steward
ticket: local://LLRP:LLRP-Plan-Wire-Model-Discovery-Steward-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Wire-Model-Discovery-Steward-2026-12
agent: Codex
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

- [ ] `DiscoverModelsOnce` helper in `internal/proxy/steward_loop.go` calls `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels` for configured providers and marks retired models stale (or logs added/retired diffs).
- [ ] `StartStewardLoop` invokes `DiscoverModelsOnce` on each steward tick (safe/non-fatal on unreachable providers).
- [ ] Unit tests in `internal/proxy/steward_discovery_test.go` verify added/retired detection and stale marking, and `go test ./internal/proxy` passes.

## Steps

- [ ] Add `DiscoverModelsOnce` in `internal/proxy/steward_loop.go` calling `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels`.
- [ ] Invoke `DiscoverModelsOnce` inside `StartStewardLoop`.
- [ ] Add `httptest` tests in `internal/proxy/steward_discovery_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.

## Risks

- Transient provider network failures during discovery must never panic or mark healthy models stale; skip any provider whose discovery call returns an error.

## Out of scope

- Automatically rewriting `router.config.yaml` on disk from discovered models.

## Notes

Milestone 36.2 (`docs/ROADMAP.md`). Clears P0 dead-wiring finding for `model_discovery.go`.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
