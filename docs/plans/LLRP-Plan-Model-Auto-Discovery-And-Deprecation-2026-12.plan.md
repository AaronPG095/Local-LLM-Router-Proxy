---
id: LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12
title: Plan - Feature: Model Auto-Discovery and Deprecation
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12
devTicketKey: LLRP:LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12
agent: Codex
---

# LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12

## Summary
Add model discovery and deprecation helpers (`DiscoverOllamaModels`, `DiffModels` in `internal/proxy/model_discovery.go`) polling Ollama `/api/tags` and OpenAI-compatible `/models` to detect new local Gemma/Qwen models and retired cloud IDs.

## Context
- `ROADMAP.md` M32.2 requires polling `/api/tags` and provider `/models` to detect new local Gemma/Qwen models or retired cloud IDs.

## Acceptance criteria
- [ ] AC1: `internal/proxy/model_discovery.go` implements `DiscoverOllamaModels(ctx, baseURL, client) ([]string, error)` (GET `/api/tags`), `DiscoverOpenAIModels(ctx, baseURL, apiKey, client) ([]string, error)` (GET `/models`), and `DiffModels(configured, discovered []string) (added, retired []string)`.
- [ ] AC2: `StartStewardLoop` (or `EvaluateAndDemoteModels` / `MarkModelStale`) can mark retired models stale without panicking on unreachable endpoints.
- [ ] AC3: Unit tests in `internal/proxy/model_discovery_test.go` using `httptest.NewServer` verify `/api/tags`, `/models`, and `DiffModels`, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M32.2 is checked off.

## Steps
- [ ] Create `internal/proxy/model_discovery.go` and `internal/proxy/model_discovery_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M32.2 in `ROADMAP.md`.

## Risks
- Provider `/models` returns transient 5xx; never retire models on HTTP errors.

## Out of scope
- Automatic `ollama pull` downloads.
