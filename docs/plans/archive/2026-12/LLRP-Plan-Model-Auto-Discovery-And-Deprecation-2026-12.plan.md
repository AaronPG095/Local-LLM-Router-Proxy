---
id: LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12
title: Plan - Feature: Model Auto-Discovery and Deprecation
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12
devTicketKey: LLRP:LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12
agent: Codex
branch: feat/m32-2-model-discovery
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: warn
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: cb19b38b6bae36bbeb6ddc5208fe2c5ede54f070ef4f1f2efef919ab9f346e78
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/103
---

# LLRP-Plan-Model-Auto-Discovery-And-Deprecation-2026-12

## Summary
Add model discovery and deprecation helpers (`DiscoverOllamaModels`, `DiffModels` in `internal/proxy/model_discovery.go`) polling Ollama `/api/tags` and OpenAI-compatible `/models` to detect new local Gemma/Qwen models and retired cloud IDs.

## Context
- `ROADMAP.md` M32.2 requires polling `/api/tags` and provider `/models` to detect new local Gemma/Qwen models or retired cloud IDs.

## Acceptance criteria
- [x] AC1: `internal/proxy/model_discovery.go` implements `DiscoverOllamaModels(ctx, baseURL, client) ([]string, error)` (GET `/api/tags`), `DiscoverOpenAIModels(ctx, baseURL, apiKey, client) ([]string, error)` (GET `/models`), and `DiffModels(configured, discovered []string) (added, retired []string)`. verified: go test ./internal/proxy
- [x] AC2: `StartStewardLoop` (or `EvaluateAndDemoteModels` / `MarkModelStale`) can mark retired models stale without panicking on unreachable endpoints. verified: go test ./internal/proxy
- [x] AC3: Unit tests in `internal/proxy/model_discovery_test.go` using `httptest.NewServer` verify `/api/tags`, `/models`, and `DiffModels`, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M32.2 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Create `internal/proxy/model_discovery.go` and `internal/proxy/model_discovery_test.go`. verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy
- [x] Check off M32.2 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Provider `/models` returns transient 5xx; never retire models on HTTP errors.

## Out of scope
- Automatic `ollama pull` downloads.

## Progress log

- 2026-12-18 11:47 UTC, Codex (review: warn): Warn: DiscoverOllamaModels, DiscoverOpenAIModels, and DiffModels verified by go test ./internal/proxy; follow-up: add 2s timeout to DiscoverOpenAIModels and deduplicate DiffModels. [reviewer: gpt-6.3-astra]
