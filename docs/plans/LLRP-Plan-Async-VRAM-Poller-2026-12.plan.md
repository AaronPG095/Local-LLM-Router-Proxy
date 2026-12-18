---
id: LLRP-Plan-Async-VRAM-Poller-2026-12
title: Plan - Feature: Async VRAM Poller for Ollama
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Async-VRAM-Poller-2026-12
devTicketKey: LLRP:LLRP-Plan-Async-VRAM-Poller-2026-12
agent: Codex
---

# LLRP-Plan-Async-VRAM-Poller-2026-12

## Summary
Add a background 15s `/api/ps` VRAM cache (`WarmOllamaCache`) to `proxy.Server` and wire `PreferWarmOllamaModels` into local/free-pool Ollama candidate selection with `0ms` hot-path latency.

## Context
- `ROADMAP.md` M29.3 requires a background 15s `/api/ps` cache in `proxy.Server` for zero-overhead warm-VRAM Gemma 4 preference.

## Acceptance criteria
- [ ] AC1: `internal/proxy/ollama_vram.go` provides a thread-safe `WarmOllamaCache` (or `RefreshWarmModels` + `Snapshot() map[string]bool`) polled asynchronously on a 15s ticker when `StartConfigWatcher` / `StartVRAMPoller` runs.
- [ ] AC2: `proxy.Server` reads the cached warm-models snapshot in `0ms` (no synchronous network call on request hot path) and applies `PreferWarmOllamaModels` when ordering `ollama` candidates.
- [ ] AC3: Unit tests in `internal/proxy/ollama_vram_test.go` verify `WarmOllamaCache` refresh, snapshot isolation, and warm-model preference; `go test ./internal/proxy` and `go build` pass; `ROADMAP.md` M29.3 is checked off.

## Steps
- [ ] Add `WarmOllamaCache` and `StartVRAMPoller` to `internal/proxy/ollama_vram.go` and wire into `internal/proxy/proxy.go` + `free_pool.go`.
- [ ] Add unit tests in `internal/proxy/ollama_vram_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M29.3 in `ROADMAP.md`.

## Risks
- Concurrent reads/writes on warm map; protect with `sync.RWMutex` and return a copy or read-only snapshot.

## Out of scope
- Loading or unloading models via Ollama `/api/generate`.
