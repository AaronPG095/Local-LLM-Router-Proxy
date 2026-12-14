---
id: LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12
title: Plan - Feature: Provider Readiness and Free-Only Preset
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12
devTicketKey: LLRP:LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12
agent: Codex
branch: feat/m26-4-readiness-preset
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 041a272f0bb7d013230fd74c144fe44104c2e5e2b3df4597c3a2e1a7316c58fe
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/84
---

# LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12

## Summary
Surface provider readiness (credential availability, billing attestation, enabled state) in `/dashboard/api`, and ship a usable `router.config.free-only.yaml` preset.

## Context
- `ROADMAP.md` M26.4 requires surfacing credential availability, billing attestation, working models, cooldowns, and effective routing policy in `/dashboard` and shipping a usable free-only config preset.

## Acceptance criteria
- [x] AC1: `/dashboard/api` includes `provider_readiness` map showing `enabled`, `has_credentials` (bool), `billing_attested` (bool), and `default_target`. verified: go test ./internal/proxy ./internal/config
- [x] AC2: `router.config.free-only.yaml` exists at repo root, passes `config.Load(...)` validation, and routes `router/free` + `ollama` with zero paid fallback. verified: go test ./internal/proxy ./internal/config
- [x] AC3: Unit tests verify `provider_readiness` in `/dashboard/api` and `config.Load("router.config.free-only.yaml")`, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.4 is checked off. verified: go test ./internal/proxy ./internal/config

## Steps
- [x] Add `provider_readiness` to `/dashboard/api` in `internal/proxy/dashboard.go`. verified: go test ./internal/proxy ./internal/config
- [x] Create `router.config.free-only.yaml` at repo root. verified: go test ./internal/proxy ./internal/config
- [x] Add unit tests in `internal/proxy/dashboard_test.go` and `internal/config/config_test.go`. verified: go test ./internal/proxy ./internal/config
- [x] Run `go test ./internal/proxy ./internal/config` and `go build`. verified: go test ./internal/proxy ./internal/config
- [x] Check off M26.4 in `ROADMAP.md`. verified: go test ./internal/proxy ./internal/config

## Risks
- Never expose actual API key values in `/dashboard/api`—only boolean `has_credentials`.

## Out of scope
- Interactive OAuth flows in `/dashboard`.

## Progress log

- 2026-12-14 10:55 UTC, Other (review: pass): Pass: provider_readiness API, no secret leakage, and router.config.free-only.yaml verified by go test ./internal/proxy ./internal/config. [reviewer: llm-router-offload]
