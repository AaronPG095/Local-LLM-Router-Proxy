---
title: Plan - Feature: Route-Attribution-And-Bounded-Coding
ticket: local://LLRP:LLRP-Plan-Route-Attribution-And-Bounded-Coding-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Route-Attribution-And-Bounded-Coding-2026-12
agent: Gemini
branch: feat/route-attribution-and-bounded-coding
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 5290f385-fd48-4874-98a6-4a1f7a38e41d
baseBranch: main
reviewFingerprint: 73f2666d6df0ebfd4261df0a494a93e1d9c5972b1a9e40a5f146a4de052309d4
---
# Route-Attribution-And-Bounded-Coding

## Summary

Add concrete route skip-reason attribution (`X-Router-Skip-Reasons`), exact cache producer attribution (`X-Router-Cache-Producer`), verified-free task ranking for bounded coding (`draft_tests`, `boilerplate`, `explain`, `pr_summary`), and a `-live` synthetic benchmark mode in `bench/main.go`.

## Context

- `ROADMAP.md` Milestones 5 & 7 require bounded coding free-task ranking, route skip-reason reporting, cache-hit producer attribution, and real-provider synthetic benchmarking.
- `internal/proxy/free_cloud.go` currently supports `classify`, `summarize`, and `extract` with zero-cost, non-BYOK, and output-validation checks.

## Open questions

None

## Acceptance criteria

- [x] AC1: `X-Router-Skip-Reasons` reports skipped providers/reasons (`cooldown`, `max_rpm`, `max_rpd`, `http_429`) and `X-Router-Cache-Producer` reports the exact producer model on cache hits, verified by `internal/proxy/attribution_test.go`. verified: go test -v ./internal/proxy/... passed (TestSkipReasonsAndCacheProducerHeaders)
- [x] AC2: `free_cloud.go` supports bounded coding (`draft_tests`, `boilerplate`, `explain`, `pr_summary`) with zero-cost/non-BYOK checks and Ollama fallback, verified by `internal/proxy/attribution_test.go`. verified: go test -v ./internal/proxy/... passed (TestBoundedCodingFreeCloudAndLocalFallback)
- [x] AC3: `bench/main.go` supports `-live` synthetic benchmarking while preserving offline `go run ./bench`, `ROADMAP.md` is updated, and `go test ./...` + Windows builds pass. verified: go test ./... and go run ./bench passed; ROADMAP.md updated

## Steps

- [x] Step 1: Implement route skip reasons and cache producer attribution (`fallback.go`, `proxy.go`, `openai.go`, `attribution_test.go`) (AC1)
- [x] Step 2: Extend verified-free ranking to bounded coding (`free_cloud.go`, `attribution_test.go`) (AC2)
- [x] Step 3: Add `-live` synthetic benchmark mode (`bench/main.go`) and update `ROADMAP.md` (AC3)
- [x] Step 4: Verify, complete `adw pack --test`, independent review, `adw check`, merge PR #18, and rebuild binaries (AC1, AC2, AC3)

## Risks

- **Breaking existing `executeWithFallbackTracked` callers:** Mitigated by keeping existing signatures intact and adding `executeWithFallbackReport`.

## Out of scope

- Live network calls in `go test ./...` (unit/integration tests remain 100% `httptest` offline).

## Notes

Approved Plan:
> PR #18 (Route Attribution & Bounded Coding): X-Router-Skip-Reasons, X-Router-Cache-Producer, bounded coding free-task ranking (draft_tests, boilerplate, explain, pr_summary), -live benchmark mode in bench/main.go, and ROADMAP.md update.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 17:25 UTC, Gemini (review: pass): Verified executeWithFallbackReport skip-reason tracking, X-Router-Cache-Producer on cache hits, bounded coding zero-cost/privacy invariants, and -live benchmark offline-default safety with go test ./... passing. [reviewer: 5290f385-fd48-4874-98a6-4a1f7a38e41d]
