---
title: Plan - Feature: Guarded Free Cloud Classification
ticket: local://LLRP:LLRP-Plan-Guarded-Free-Cloud-Classification-2026-11
status: shipped
priority: 
state: 
due: 
appetite: L
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Guarded-Free-Cloud-Classification-2026-11
agent: Codex
branch: feat/guarded-free-cloud-classification
worktree: Local-LLM-Router-Proxy
startedAt: 2026-11-28
reviewedBy: Codex
reviewVerdict: warn
reviewSession: guarded_cloud_review
baseBranch: main
reviewFingerprint: dd6357e3c2278c3ee4a239a32f27cd439f303b37990540de50dae674f907d481
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/12
---
# Guarded Free Cloud Classification

## Summary

Add an opt-in OpenRouter route for short, non-sensitive classification through the existing offload tool. Cloud generation requires a pinned free model and an explicitly zero-capped router credential. Use local Ollama whenever the cloud route is unavailable or fails validation.

## Context

- `internal/mcp/server.go:228` sends offloads to the Chat Completions endpoint.
- `internal/proxy/openai.go:80` handles routing, budget checks, caching, and normal provider fallback. The pilot needs its own outbound policy so caller credentials, price settings, and fallback models cannot reach OpenRouter.
- `internal/config/credentials.go:13` loads credentials from the local Windows-encrypted store.

## Open questions

None. A live model is eligible for activation after a zero-cost synthetic classification passes.

## Acceptance criteria

- [x] AC1: Ordinary traffic remains local in the deployed setup. Eligible opt-in classification uses only a configured pinned free model, the router credential with a verified zero cap, and an explicit zero-price constraint. verified(test): Mock OpenRouter received only the pinned model, server key, and explicit zero prices. Live direct canary returned shipping with cost 0 and BYOK false.
- [ ] AC2: Exhausted quota, provider or key-check failure, and invalid output fall back only to local Ollama. SQLite enforces five generation attempts per UTC day, including failures and concurrent requests. deferred: Superseded by AC4 after the user removed the local attempt cap.
- [x] AC4: Provider or key-check failure, rate limiting, and invalid output fall back only to local Ollama. The provider's own free-tier quota applies. verified(test): Mock provider failures, local privacy, and invalid results used Ollama. Six cloud calls succeeded in one test instance.
- [x] AC3: Mock end-to-end tests verify the outbound contract and failure cases. The full Go suite and both Windows binaries pass. Live activation requires a passing synthetic zero-cost classification. verified(test): Full Go suite, both Windows builds, direct zero-cost canonical-model canary, and staged real MCP cloud/local checks passed.

## Steps

- [ ] Record the routing, privacy, and quota invariants in an ADR and add regression tests (AC1, AC2). deferred: Superseded by the routing and privacy step after the user removed the local quota.
- [ ] Add the gated route, its MCP opt-in, and persistent quota (AC1, AC2). deferred: Superseded by the gated route and MCP opt-in step after the user removed the local quota.
- [x] Record the routing and privacy invariants in an ADR and add regression tests (AC1, AC4). verified(inspect): ADR-005 updated and focused integration cases added before the route implementation.
- [x] Add the gated route and its MCP opt-in (AC1, AC4). verified(test): Full Go suite passed, including six guarded requests, fail-closed provider and output checks, and MCP opt-in headers.
- [x] Document the config, run the verification gates, and check live model eligibility (AC3). verified(test): README and example updated. Full Go suite and both Windows binaries passed. Staged Windows MCP returned shipping through OpenRouter and local Ollama with privacy local.

## Risks

Missing pricing data, rate limits, rejected model output, and credential errors can interrupt the pilot. Verify that those cases use the local fallback.

## Out of scope

General cloud routing, new providers, subscription changes, and off-device credential storage.

## Notes

Approval to proceed from the chat: “Let's get this shit working.” The user limited separate API use to requests that cannot add charges. Credentials stay on this PC.

The user removed the local attempt cap and asked to enable as many configured providers as can enforce zero additional charges. Expand provider coverage as each provider meets that requirement.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-11-28 12:38 UTC, Codex (handoff): Done: Created, linted, and started the approved local plan and recorded the privacy, pricing, and quota rules in ADR-005.; Next: Write regression tests for the outbound price gate, exact label verification, and persistent daily quota, then wire the gated route into offload_llm.; Open: Live activation requires a passing zero-cost synthetic classification on a pinned free model.; Tree: 2 dirty file(s)
- 2026-11-29 12:09 UTC, Codex (handoff): Done: Implemented and verified the guarded OpenRouter classification route without a local attempt cap. Real staged MCP passed on both OpenRouter and local Ollama.; Next: Complete independent review and ship through CI, then activate the verified model in the live config.; Open: Direct providers still need verifiable zero-charge controls.; Tree: 13 dirty file(s)
- 2026-11-29 12:13 UTC, Codex (review: warn): Independent re-review verified restored privacy-only compatibility and passed pack tests. The signed-in workspace has no upstream provider keys; adding BYOK keys would require reviewing zero-charge eligibility again. [reviewer: guarded_cloud_review]
- 2026-11-29 19:16 UTC, Codex (review: warn): Independent re-review confirmed original quota items are explicitly superseded by completed AC4, runtime code is unchanged, and test and hygiene gates pass. Verified no-upstream-key workspace requirement stands. [reviewer: guarded_cloud_review]
