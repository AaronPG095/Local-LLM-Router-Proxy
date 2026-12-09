---
title: Plan - Feature: Token-Aware-Quota-Manager
ticket: local://LLRP:LLRP-Plan-Token-Aware-Quota-Manager-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Token-Aware-Quota-Manager-2026-12
agent: Gemini
branch: feat/token-aware-quota-manager
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 4c90740b-0f7e-4f1d-a71b-bef4ede682b6
baseBranch: main
reviewFingerprint: 407dac614d7d493f87b17d68cd6abc6d088e32299395f1e3924cd8e03c8d939f
---
# Token-Aware-Quota-Manager

## Summary

Implement Milestone 11 (M11.1 + M11.2): add `MaxTPM` / `MaxTPD` config fields, token-aware TPM/TPD tracking and `x-ratelimit-remaining-tokens` / `x-ratelimit-reset-tokens` header parsing in `ProviderTracker`, and expose per-provider `day_headroom_pct` + `zero_cost_tokens` / `zero_cost_tokens_pct` in `/metrics/summary`.

## Context

- `ProviderTracker` (`internal/proxy/cooldown.go`) currently tracks RPM/RPD and `429`/`529`/`402`/`404`/`410` cooldowns.
- Adding TPM/TPD + upstream rate-limit header parsing enables proactive failover *before* hitting `429`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `ProviderConfig` supports `max_tpm` and `max_tpd`; `ProviderTracker` enforces them in `ReserveAttempt`, tracks usage via `RecordTokenUsage`, and parses `x-ratelimit-remaining-tokens` / `x-ratelimit-reset-tokens` in `UpdateRateLimitHeaders`. verified: ProviderConfig has max_tpm/max_tpd; ProviderTracker enforces them, records usage, and parses x-ratelimit-remaining-tokens/reset-tokens
- [x] AC2: `ProviderHealth` exposes `minute_tokens`, `day_tokens`, `max_tpm`, `max_tpd`, `remaining_tokens_header`, and `day_headroom_pct`; `storage.MetricsSummary` exposes `zero_cost_tokens` and `zero_cost_tokens_pct`. verified: ProviderHealth exposes minute_tokens, day_tokens, day_headroom_pct; MetricsSummary exposes zero_cost_tokens and zero_cost_tokens_pct
- [x] AC3: `internal/proxy/quota_test.go` passes, `ROADMAP.md` M11.1 & M11.2 are checked off, and `go vet ./...` + `go test ./...` pass. verified: quota_test.go, ROADMAP.md M11.1 and M11.2, go vet ./..., and go test ./... pass

## Steps

- [x] Add `MaxTPM` / `MaxTPD` to `internal/config/config.go` (AC1)
- [x] Implement TPM/TPD, `RecordTokenUsage`, `UpdateRateLimitHeaders`, and `DayHeadroomPct` in `internal/proxy/cooldown.go` + wire into `fallback.go` & `openai.go` (AC1, AC2)
- [x] Add `ZeroCostTokens` and `ZeroCostTokensPct` to `internal/storage/sqlite.go` (AC2)
- [x] Add `internal/proxy/quota_test.go`, check off M11.1 & M11.2 in `ROADMAP.md`, and run `go vet ./...` + `go test ./...` (AC3)

## Risks

- Header format differences across providers: mitigated by supporting both Go duration strings (`30s`) and integer seconds (`30`) with safe `[5s, 15m]` clamping.

## Out of scope

- Context-aware auto-routing (`>32K` -> Gemini) and `llm-router stats` CLI (Milestone 12).

## Notes

User approval: "Go."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 22:42 UTC, Gemini (review: pass): Independent review passed: TPM/TPD, rate-limit header parsing, DayHeadroomPct, ZeroCostTokensPct, and tests verified. [reviewer: 4c90740b-0f7e-4f1d-a71b-bef4ede682b6]
