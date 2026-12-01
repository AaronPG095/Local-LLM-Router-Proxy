---
title: Plan - Feature: Router-Free-Streaming-Pool
ticket: local://LLRP:LLRP-Plan-Router-Free-Streaming-Pool-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Router-Free-Streaming-Pool-2026-12
agent: Gemini
branch: feat/router-free-streaming-pool
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 4bbd0ee9-240f-4052-bc91-dbe67dcc7c89
baseBranch: main
reviewFingerprint: 071863d40efc5113f9b1ad2087c78dcf91da91f728e8c7a20264ebc5c757ea64
---
# Router-Free-Streaming-Pool

## Summary

Add runtime self-healing quarantine (`404`/`410` 24h model quarantine, `402` 24h `billing_blocked` provider quarantine) in `ProviderTracker` + `fallback.go`, implement `router/free` and `router/free-fast` virtual streaming pool expansion (`internal/proxy/free_pool.go`) wired into `openai.go`, and update `ROADMAP.md` M10.

## Context

- `ProviderTracker` (`internal/proxy/cooldown.go`) currently only tracks 60s–15m `429`/`529` cooldowns.
- `free_cloud.go` only handles non-streaming `router/local` tasks ≤8 KB; general streaming traffic needs `router/free` / `router/free-fast`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `ProviderTracker` quarantines `404`/`410` models (`StaleModels`) and `402` providers (`BillingBlocked`) for 24h, and `executeWithFallbackReport` triggers them on `402`/`404`/`410`. verified: ProviderTracker quarantines 404/410 models (StaleModels) and 402 providers (BillingBlocked) for 24h; fallback.go triggers them on multi-candidate pools
- [x] AC2: `router/free` and `router/free-fast` expand across `AttestedProviders` + local Ollama fallback, support SSE streaming and prompts >8 KB, and fail closed to Ollama under `X-Router-Privacy: local`. verified: router/free and router/free-fast expand across AttestedProviders + Ollama fallback, stream SSE >8KB, and fail closed under X-Router-Privacy: local
- [x] AC3: `internal/proxy/free_pool_test.go` passes, `ROADMAP.md` M10 is updated with M10.1 checked off, and `go vet ./...` + `go test ./...` pass. verified: free_pool_test.go, ROADMAP.md M10.1, go vet ./..., and go test ./... pass

## Steps

- [x] Update `ROADMAP.md` with M10.1–M10.3 breakdown (checking off M10.1) (AC3)
- [x] Add 24h `404`/`410`/`402` quarantine to `internal/proxy/cooldown.go` and `internal/proxy/fallback.go` (AC1)
- [x] Implement `internal/proxy/free_pool.go` and wire into `internal/proxy/openai.go` (AC2)
- [x] Add `internal/proxy/free_pool_test.go` and verify `go vet ./...` + `go test ./...` (AC1, AC2, AC3)

## Risks

- `fallback.go` retry semantics on `404`: mitigated by checking `402`/`404`/`410` cleanly alongside existing `429`/`529`/`5xx` retryable statuses.

## Out of scope

- `bench -discover` canary (M10.2) and `add-provider.ps1` wizard (M10.3).

## Notes

User approval: "Update the ROADMAP.md and then implement."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 20:45 UTC, Gemini (review: pass): Independent review passed: 24h 402/404/410 quarantine, router/free streaming pool, local privacy fail-closed, and tests verified. [reviewer: 4bbd0ee9-240f-4052-bc91-dbe67dcc7c89]
