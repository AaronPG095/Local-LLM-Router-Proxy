---
id: LLRP-Plan-Async-VRAM-Poller-2026-12
title: Plan - Feature: Async VRAM Poller for Ollama
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Async-VRAM-Poller-2026-12
devTicketKey: LLRP:LLRP-Plan-Async-VRAM-Poller-2026-12
agent: Codex
branch: feat/m29-3-async-vram-poller
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 31e0ae6fd26f867c0390636f32dddfaca6bd25d35864d1a7dc264b9fccf53c17
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/95
---

# LLRP-Plan-Async-VRAM-Poller-2026-12

## Summary
Add a background 15s `/api/ps` VRAM cache (`WarmOllamaCache`) to `proxy.Server` and wire `PreferWarmOllamaModels` into local/free-pool Ollama candidate selection with `0ms` hot-path latency.

## Context
- `ROADMAP.md` M29.3 requires a background 15s `/api/ps` cache in `proxy.Server` for zero-overhead warm-VRAM Gemma 4 preference.

## Acceptance criteria
- [x] AC1: `internal/proxy/ollama_vram.go` provides a thread-safe `WarmOllamaCache` (or `RefreshWarmModels` + `Snapshot() map[string]bool`) polled asynchronously on a 15s ticker when `StartConfigWatcher` / `StartVRAMPoller` runs. verified: go test ./internal/proxy
- [x] AC2: `proxy.Server` reads the cached warm-models snapshot in `0ms` (no synchronous network call on request hot path) and applies `PreferWarmOllamaModels` when ordering `ollama` candidates. verified: go test ./internal/proxy
- [x] AC3: Unit tests in `internal/proxy/ollama_vram_test.go` verify `WarmOllamaCache` refresh, snapshot isolation, and warm-model preference; `go test ./internal/proxy` and `go build` pass; `ROADMAP.md` M29.3 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Add `WarmOllamaCache` and `StartVRAMPoller` to `internal/proxy/ollama_vram.go` and wire into `internal/proxy/proxy.go` + `free_pool.go`. verified: go test ./internal/proxy
- [x] Add unit tests in `internal/proxy/ollama_vram_test.go`. verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy
- [x] Check off M29.3 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Concurrent reads/writes on warm map; protect with `sync.RWMutex` and return a copy or read-only snapshot.

## Out of scope
- Loading or unloading models via Ollama `/api/generate`.

## Progress log

- 2026-12-18 10:02 UTC, Codex (review: pass): Pass: WarmOllamaCache, 15s StartPoller, reload SetBaseURL, loopback_client.go tracked, and PreferWarmOllamaModels verified by go test ./internal/proxy. [reviewer: gpt-6.3-astra]
