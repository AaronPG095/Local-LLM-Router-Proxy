# ADR-008: User-Attested No-Billing Free Providers

## Status
Accepted (2026-12-01)

## Context
`ADR-005` through `ADR-007` established programmatic `$0` verification for OpenRouter `:free` and OAuth-backed billing checks for Google Cloud / Gemini. However, several high-value free-tier providers (such as Groq, and future Cerebras/SambaNova) have no programmatic API endpoint to prove free-tier status, and Google AI Studio projects without a billing account cannot be billed even without configuring local GCP OAuth ADC.

## Decision
Allow explicit **user-attested no-billing** free providers in `free_cloud`:
1. `free_cloud.gemini_no_billing_attested: true` (with optional `gemini_models` allowlist) enables direct Gemini free-tier routing for all supported free text tasks without requiring `gemini_project` or GCP OAuth ADC.
2. `free_cloud.attested_providers` accepts OpenAI-compatible provider entries (`name`, `base_url`, `api_key_env`, `no_billing_attested: true`, `models`, optional `tasks`).

## Guardrails
- **Strict default preserved:** `verified_only` remains enforced unless the user explicitly sets `no_billing_attested: true` / `gemini_no_billing_attested: true`.
- **Transport safety:** `base_url` must be `https://` (loopback `http://127.0.0.1` / `http://localhost` allowed for local tests) and all requests use `refuseRedirect`.
- **Explicit model allowlist:** Every attested provider must declare non-empty `models`.
- **Trial expiry:** An optional `trial_expires_at` sets the expiry instant. A date without a time expires at midnight UTC at the start of that date. The router checks expiry before dispatch and excludes expired trials from the free pool.
- **Quota & cooldown enforcement:** `ProviderTracker` enforces `max_rpm`, `max_rpd`, and `429`/`529` `Retry-After` cooldowns.
- **Privacy fail-closed:** `X-Router-Privacy: local` blocks all attested cloud providers and routes strictly to loopback Ollama.
