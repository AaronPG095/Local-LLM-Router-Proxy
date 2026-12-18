---
id: LLRP-Plan-Local-Hybrid-L2-Semantic-Cache-2026-12
title: Plan - Feature: Local Hybrid L2 Semantic Cache
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Local-Hybrid-L2-Semantic-Cache-2026-12
devTicketKey: LLRP:LLRP-Plan-Local-Hybrid-L2-Semantic-Cache-2026-12
agent: Codex
branch: feat/m31-1-hybrid-l2-cache
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: d00715c48b373b0b2803fd0ee27a5de480791e024d1c2d7b28080b488d8a2bbd
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/99
---

# LLRP-Plan-Local-Hybrid-L2-Semantic-Cache-2026-12

## Summary
Add a zero-config local trigram+cosine `TrigramEmbedder` in `internal/cache/` and use it as the default L2 semantic cache embedder in `proxy.NewServer` when no external embedding model is configured, enabling L2 cache hits for `summarize`/`classify`/`explain` without external dependencies.

## Context
- `ROADMAP.md` M31.1 requires a zero-config local embeddings/trigram+cosine L2 cache for `summarize`/`classify`/`explain` targeting `>25%` cache hit rate.

## Acceptance criteria
- [x] AC1: `internal/cache/trigram_embedder.go` implements `TrigramEmbedder` satisfying `cache.Embedder` with deterministic unit-normalized 256-dim character trigram vectors (`Embed(ctx, text) ([]float32, error)`). verified: go test ./internal/cache ./internal/proxy
- [x] AC2: `internal/proxy/proxy.go` falls back to `cache.NewTrigramEmbedder()` when `cfg.Cache.L2Semantic.Enabled` is true and no explicit embedding model is configured (keep `proxy.go` <= 350 lines). verified: go test ./internal/cache ./internal/proxy
- [x] AC3: Unit tests in `internal/cache/trigram_embedder_test.go` verify cosine similarity on near-duplicate prompts (`>0.85`) and dissimilar prompts (`<0.5`), `go test ./internal/cache ./internal/proxy` and `go build` pass, and `ROADMAP.md` M31.1 is checked off. verified: go test ./internal/cache ./internal/proxy

## Steps
- [x] Inspect `internal/cache/` (`Embedder` interface) and `internal/proxy/proxy.go`. verified: go test ./internal/cache ./internal/proxy
- [x] Create `internal/cache/trigram_embedder.go` and `internal/cache/trigram_embedder_test.go`. verified: go test ./internal/cache ./internal/proxy
- [x] Wire `cache.NewTrigramEmbedder()` fallback in `internal/proxy/proxy.go`. verified: go test ./internal/cache ./internal/proxy
- [x] Run `go test ./internal/cache ./internal/proxy` and `go build`. verified: go test ./internal/cache ./internal/proxy
- [x] Check off M31.1 in `ROADMAP.md`. verified: go test ./internal/cache ./internal/proxy

## Risks
- Trigram collisions on very short strings; use FNV-1a hashing into 256 buckets + L2 normalization.

## Out of scope
- Changing L1 exact-match key semantics.

## Progress log

- 2026-12-18 11:22 UTC, Codex (review: pass): Pass: TrigramEmbedder (>0.85 near-duplicate, <0.50 dissimilar, L2 hit) and proxy.NewServer fallback verified by go test ./internal/cache ./internal/proxy. [reviewer: gpt-6.3-astra]
