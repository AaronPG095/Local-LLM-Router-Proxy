---
id: LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12
title: Plan - Feature: Provider Readiness and Free-Only Preset
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12
devTicketKey: LLRP:LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12
agent: Codex
---

# LLRP-Plan-Provider-Readiness-And-Free-Preset-2026-12

## Summary
Surface provider readiness (credential availability, billing attestation, enabled state) in `/dashboard/api`, and ship a usable `router.config.free-only.yaml` preset.

## Context
- `ROADMAP.md` M26.4 requires surfacing credential availability, billing attestation, working models, cooldowns, and effective routing policy in `/dashboard` and shipping a usable free-only config preset.

## Acceptance criteria
- [ ] AC1: `/dashboard/api` includes `provider_readiness` map showing `enabled`, `has_credentials` (bool), `billing_attested` (bool), and `default_target`.
- [ ] AC2: `router.config.free-only.yaml` exists at repo root, passes `config.Load(...)` validation, and routes `router/free` + `ollama` with zero paid fallback.
- [ ] AC3: Unit tests verify `provider_readiness` in `/dashboard/api` and `config.Load("router.config.free-only.yaml")`, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.4 is checked off.

## Steps
- [ ] Add `provider_readiness` to `/dashboard/api` in `internal/proxy/dashboard.go`.
- [ ] Create `router.config.free-only.yaml` at repo root.
- [ ] Add unit tests in `internal/proxy/dashboard_test.go` and `internal/config/config_test.go`.
- [ ] Run `go test ./internal/proxy ./internal/config` and `go build`.
- [ ] Check off M26.4 in `ROADMAP.md`.

## Risks
- Never expose actual API key values in `/dashboard/api`—only boolean `has_credentials`.

## Out of scope
- Interactive OAuth flows in `/dashboard`.
