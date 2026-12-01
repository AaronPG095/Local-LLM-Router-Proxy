---
title: Plan - Feature: Attested-Free-Providers
ticket: local://LLRP:LLRP-Plan-Attested-Free-Providers-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Attested-Free-Providers-2026-12
agent: Gemini
---
# Attested-Free-Providers

## Summary

Add `ADR-008` and user-attested no-billing free provider support (`gemini_no_billing_attested` and `attested_providers` for OpenAI-compatible providers like Groq), unlocking Gemini Direct and Groq in the automatic free-cloud pool while preserving `verified_only` by default and `X-Router-Privacy: local` fail-closed guarantees.

## Context

- `internal/config/free_cloud.go` and `internal/proxy/gemini_free.go` currently require OAuth ADC for Gemini Direct and only support OpenRouter `:free` in `runFreeTextTask`.
- `ProviderTracker` (`internal/proxy/cooldown.go`) already tracks per-provider `429`/`529` cooldowns and `max_rpm`/`max_rpd`.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `docs/adr/ADR-008-user-attested-free-providers.md` documents the opt-in attested no-billing model and guardrails.
- [ ] AC2: `internal/config/free_cloud.go` + `config.go` validate `gemini_no_billing_attested` and `attested_providers` (rejecting `no_billing_attested: false`, non-HTTPS non-loopback URLs, and empty models).
- [ ] AC3: `internal/proxy/gemini_free.go`, `internal/proxy/attested_free.go`, and `internal/proxy/free_cloud.go` route attested Groq and Gemini Direct tasks with `429` cooldowns, fallback to OpenRouter `:free`/Ollama, and `X-Router-Privacy: local` fail-closed; `go vet ./...` and `go test ./...` pass.
- [ ] AC4: `router.config.example.yaml`, `docs/FREE_PROVIDER_ELIGIBILITY.md`, and `ROADMAP.md` (closing M5 and adding M8 with M8.1 checked) are updated.

## Steps

- [ ] Write `docs/adr/ADR-008-user-attested-free-providers.md` (AC1)
- [ ] Add `AttestedFreeProviderConfig`, `GeminiNoBillingAttested`, `GeminiModels`, and validation in `internal/config/free_cloud.go` and `config.go` (AC2)
- [ ] Update `internal/proxy/gemini_free.go`, create `internal/proxy/attested_free.go`, and wire `internal/proxy/free_cloud.go` (AC3)
- [ ] Add `internal/proxy/attested_free_test.go` and run `go vet ./...` + `go test ./...` (AC2, AC3)
- [ ] Update `router.config.example.yaml`, `docs/FREE_PROVIDER_ELIGIBILITY.md`, and `ROADMAP.md` (AC4)

## Risks

- Accidental paid API usage: mitigated by requiring explicit `no_billing_attested: true`, `https://` + `refuseRedirect`, `max_rpm`/`max_rpd` caps, and `X-Router-Privacy: local` fail-closed checks.

## Out of scope

- Passive health-weighted model re-ranking (covered in M8.2).

## Notes

User approval: "Confirmed. Implement milestone 8."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
