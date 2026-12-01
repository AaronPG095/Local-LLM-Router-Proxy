---
title: Plan - Feature: Token-Aware-Quota-Manager
ticket: local://LLRP:LLRP-Plan-Token-Aware-Quota-Manager-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Token-Aware-Quota-Manager-2026-12
agent: Gemini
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

- [ ] AC1: `ProviderConfig` supports `max_tpm` and `max_tpd`; `ProviderTracker` enforces them in `ReserveAttempt`, tracks usage via `RecordTokenUsage`, and parses `x-ratelimit-remaining-tokens` / `x-ratelimit-reset-tokens` in `UpdateRateLimitHeaders`.
- [ ] AC2: `ProviderHealth` exposes `minute_tokens`, `day_tokens`, `max_tpm`, `max_tpd`, `remaining_tokens_header`, and `day_headroom_pct`; `storage.MetricsSummary` exposes `zero_cost_tokens` and `zero_cost_tokens_pct`.
- [ ] AC3: `internal/proxy/quota_test.go` passes, `ROADMAP.md` M11.1 & M11.2 are checked off, and `go vet ./...` + `go test ./...` pass.

## Steps

- [ ] Add `MaxTPM` / `MaxTPD` to `internal/config/config.go` (AC1)
- [ ] Implement TPM/TPD, `RecordTokenUsage`, `UpdateRateLimitHeaders`, and `DayHeadroomPct` in `internal/proxy/cooldown.go` + wire into `fallback.go` & `openai.go` (AC1, AC2)
- [ ] Add `ZeroCostTokens` and `ZeroCostTokensPct` to `internal/storage/sqlite.go` (AC2)
- [ ] Add `internal/proxy/quota_test.go`, check off M11.1 & M11.2 in `ROADMAP.md`, and run `go vet ./...` + `go test ./...` (AC3)

## Risks

- Header format differences across providers: mitigated by supporting both Go duration strings (`30s`) and integer seconds (`30`) with safe `[5s, 15m]` clamping.

## Out of scope

- Context-aware auto-routing (`>32K` -> Gemini) and `llm-router stats` CLI (Milestone 12).

## Notes

User approval: "Go."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
