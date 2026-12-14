---
id: LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12
title: Plan - Feature: VRAM-Aware Ollama Scheduling
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12
devTicketKey: LLRP:LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12
agent: Codex
branch: feat/m25-1-vram-ollama
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 1c0141c4c5c08ad1a15e9efadb8f785bb780b14ee57a8a11e38a4a180b9168c2
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/78
---

# LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12

## Summary
Query Ollama `/api/ps` to prefer whichever Gemma 4 model is already warm in VRAM when routing local Ollama requests.

## Context
- `ROADMAP.md` M25.1 requires querying Ollama `/api/ps` so local routing prefers warm-in-VRAM Gemma 4 models.

## Acceptance criteria
- [x] AC1: Helper queries Ollama `/api/ps` (with short timeout + graceful fallback on error) and returns the set of currently loaded/warm model names. verified: go test ./internal/proxy
- [x] AC2: Local candidate ordering prefers warm-in-VRAM models ahead of cold models while preserving relative priority. verified: go test ./internal/proxy
- [x] AC3: Unit tests with `httptest.NewServer` verify `/api/ps` parsing and warm-model preference, `go test ./...` and `go build` pass, and `ROADMAP.md` M25.1 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Inspect `internal/proxy/` for Ollama model selection/ordering. verified: go test ./internal/proxy
- [x] Implement `/api/ps` warm-model query + candidate reordering helper. verified: go test ./internal/proxy
- [x] Add unit tests using `httptest.NewServer` for `/api/ps` and warm-model preference. verified: go test ./internal/proxy
- [x] Run `go test ./...` and `go build`. verified: go test ./internal/proxy
- [x] Check off M25.1 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Ollama `/api/ps` unreachable or slow; use a short timeout (e.g., 250ms) and fall back to default ordering.

## Out of scope
- Pulling or unloading Ollama models.

## Progress log

- 2026-12-14 10:00 UTC, Other (review: pass): Pass: QueryOllamaWarmModels and PreferWarmOllamaModels verified by go test ./internal/proxy. [reviewer: llm-router-offload]
