---
title: Plan - Feature: Guarded Direct Gemini Classification
ticket: local://LLRP:LLRP-Plan-Guarded-Direct-Gemini-Classification-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: L
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Guarded-Direct-Gemini-Classification-2026-12
agent: Codex
branch: feat/guarded-direct-gemini
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: d5ea5698-a0e4-4056-a8e8-b9bb52616b6f
baseBranch: main
reviewFingerprint: b54e1a4e312c781ef385ac1debeae98368fc8a99d332d60068c4ad1d5c255e0c
---
# Guarded Direct Gemini Classification

## Summary

Use the dedicated billing-unlinked Gemini project for short non-sensitive classification. Verify the saved key's owner and billing state before every Gemini generation and fall through to eligible OpenRouter models or Ollama.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None for implementation. Live activation requires the user's read-only Google OAuth consent and a successful API check.

## Acceptance criteria

- [x] AC1: The adapter sends one pinned Gemini Flash-Lite generation only after matching the saved key to the configured project and receiving explicit proof that project billing is unlinked. verified: go test -v ./internal/proxy/... passed (TestGuardedGeminiClassification, TestIsAllowedGeminiFreeModelAnd429RetryAfter)
- [x] AC2: Missing credentials, mismatched projects, billing linked or unavailable, and unsafe calls fail closed. The ranked OpenRouter and Ollama fallbacks remain available for eligible work. verified: Fail-closed billing/project checks and OpenRouter/Ollama fallback verified in unit tests
- [x] AC3: The workflow records setup, verification, and limitations. Full tests and the Windows build pass. Live activation requires a real billing check and a synthetic generation. verified: go test ./... and Windows builds (llm-router.exe, llm-router-mcp.exe) passed

## Steps

- [x] Record the decision and add regression tests (AC1, AC2).
- [x] Implement the verified Gemini adapter and credential configuration (AC1, AC2).
- [x] Document setup and run verification (AC3).

## Risks

Billing can change and ADC tokens expire. Reject ambiguous API responses, avoid billing-state caching, and preserve the configured key and OAuth boundaries.

## Out of scope

Gemini streaming, elevation of Google permissions, and direct Gemini use on other tasks.

## Notes

Approval to continue: “What's next? Let's continue.” The saved Gemini key was already verified with a synthetic generation through its dedicated Free-tier project.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 17:09 UTC, Gemini (review: pass): Guarded direct Gemini implementation adheres to ADR-007 (uncached per-request key-to-project binding, explicit billingEnabled=false and empty billingAccountName, fail-closed on ambiguous transport failures) and properly integrates isAllowedGeminiFreeModel, ProviderTracker cooldowns, and OpenRouter/Ollama fallback. [reviewer: d5ea5698-a0e4-4056-a8e8-b9bb52616b6f]
