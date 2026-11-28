---
title: Plan - Feature: Guarded Free Cloud Classification
ticket: local://LLRP:LLRP-Plan-Guarded-Free-Cloud-Classification-2026-11
status: in-progress
priority: 
state: 
due: 
appetite: M
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Guarded-Free-Cloud-Classification-2026-11
agent: Codex
branch: feat/guarded-free-cloud-classification
worktree: Local-LLM-Router-Proxy
startedAt: 2026-11-28
---
# Guarded Free Cloud Classification

## Summary

Add an opt-in OpenRouter route for short, non-sensitive classification through the existing offload tool. Cloud generation requires a pinned free model and an explicitly zero-capped router credential. Use local Ollama whenever the cloud route is unavailable or fails validation.

## Context

- `internal/mcp/server.go:228` sends offloads to the Chat Completions endpoint.
- `internal/proxy/openai.go:80` handles routing, budget checks, caching, and normal provider fallback. The pilot needs its own outbound policy so caller credentials, price settings, and fallback models cannot reach OpenRouter.
- `internal/config/credentials.go:13` loads credentials from the local Windows-encrypted store. `internal/storage/sqlite.go:126` manages persistent guardrail state.

## Open questions

None. A live model is eligible for activation after a zero-cost synthetic classification passes.

## Acceptance criteria

- [ ] AC1: Ordinary traffic remains local in the deployed setup. Eligible opt-in classification uses only a configured pinned free model, the router credential with a verified zero cap, and an explicit zero-price constraint.
- [ ] AC2: Exhausted quota, provider or key-check failure, and invalid output fall back only to local Ollama. SQLite enforces five generation attempts per UTC day, including failures and concurrent requests.
- [ ] AC3: Mock end-to-end tests verify the outbound contract and failure cases. The full Go suite and both Windows binaries pass. Live activation requires a passing synthetic zero-cost classification.

## Steps

- [ ] Record the routing, privacy, and quota invariants in an ADR and add regression tests (AC1, AC2).
- [ ] Add the gated route, its MCP opt-in, and persistent quota (AC1, AC2).
- [ ] Document the config, run the verification gates, and check live model eligibility (AC3).

## Risks

Missing pricing data, rate limits, rejected model output, and credential errors can interrupt the pilot. Verify that those cases use the local fallback. Test the hard cap across concurrent requests and reopened storage.

## Out of scope

General cloud routing, new providers, subscription changes, and off-device credential storage.

## Notes

Approval to proceed from the chat: “Let's get this shit working.” The user limited separate API use to requests that cannot add charges. Credentials stay on this PC.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-11-28 12:38 UTC, Codex (handoff): Done: Created, linted, and started the approved local plan and recorded the privacy, pricing, and quota rules in ADR-005.; Next: Write regression tests for the outbound price gate, exact label verification, and persistent daily quota, then wire the gated route into offload_llm.; Open: Live activation requires a passing zero-cost synthetic classification on a pinned free model.; Tree: 2 dirty file(s)
