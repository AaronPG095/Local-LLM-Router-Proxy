---
id: LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12
title: Plan - Feature: VRAM-Aware Ollama Scheduling
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12
devTicketKey: LLRP:LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12
agent: Codex
---

# LLRP-Plan-VRAM-Aware-Ollama-Scheduling-2026-12

## Summary
Query Ollama `/api/ps` to prefer whichever Gemma 4 model is already warm in VRAM when routing local Ollama requests.

## Context
- `ROADMAP.md` M25.1 requires querying Ollama `/api/ps` so local routing prefers warm-in-VRAM Gemma 4 models.

## Acceptance criteria
- [ ] AC1: Helper queries Ollama `/api/ps` (with short timeout + graceful fallback on error) and returns the set of currently loaded/warm model names.
- [ ] AC2: Local candidate ordering prefers warm-in-VRAM models ahead of cold models while preserving relative priority.
- [ ] AC3: Unit tests with `httptest.NewServer` verify `/api/ps` parsing and warm-model preference, `go test ./...` and `go build` pass, and `ROADMAP.md` M25.1 is checked off.

## Steps
- [ ] Inspect `internal/proxy/` for Ollama model selection/ordering.
- [ ] Implement `/api/ps` warm-model query + candidate reordering helper.
- [ ] Add unit tests using `httptest.NewServer` for `/api/ps` and warm-model preference.
- [ ] Run `go test ./...` and `go build`.
- [ ] Check off M25.1 in `ROADMAP.md`.

## Risks
- Ollama `/api/ps` unreachable or slow; use a short timeout (e.g., 250ms) and fall back to default ordering.

## Out of scope
- Pulling or unloading Ollama models.
