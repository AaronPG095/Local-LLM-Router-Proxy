---
title: Plan - Feature: Ranked Free Classifiers
ticket: local://LLRP:LLRP-Plan-Ranked-Free-Classifiers-2026-11
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Ranked-Free-Classifiers-2026-11
agent: Codex
branch: feat/ranked-free-classifiers
worktree: Local-LLM-Router-Proxy
startedAt: 2026-11-30
reviewedBy: Codex
reviewVerdict: pass
reviewSession: guarded_cloud_review
baseBranch: main
reviewFingerprint: f46b82046d8c7d4e5cdc18589f7971c61f182f8744e52f86370076f1f59afaff
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/15
---
# Ranked Free Classifiers

## Summary

Make the router choose from a ranked list of verified OpenRouter classifiers and record direct-provider eligibility. Preserve the local fallback and existing single-model configurations.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None. The live list uses candidates that pass synthetic classification and zero-cost checks.

## Acceptance criteria

- [x] AC1: Configured pinned free classifiers are tried in order within one timeout. Rate limits, unavailable models, and invalid labels can fall through. Unverified billing receipts stop cloud dispatch. verified(test): Mock tests verify paid, missing and BYOK receipt handling, successful direct selection and fallback.
- [x] AC2: The provider inventory records evidence, direct activation blockers, and measured model selection. The full Go suite and Windows build pass. Live enablement uses only verified candidates. verified(test): Both ranked models passed three zero-cost canaries; staged Windows profile routed to Nemotron at cost 0 and kept privacy local on Ollama.

## Steps

- [x] Record the fallback contract and add regression tests (AC1). verified(inspect): ADR-005 records ranked fallback; regression tests were added before the implementation.
- [x] Implement ordered classification and verify legacy config and cloud safety (AC1). verified(test): Mock tests prove order, stop on billing anomalies, fallback after 429 and invalid output, and legacy operation.
- [x] Document provider eligibility and canary results and run the verification gates (AC2). verified(test): Provider inventory and canary results recorded; Go test suite and Windows build pass.

## Risks

Provider limits or catalog changes can invalidate a candidate. Keep a shared time limit, verify the receipt, and fall back to Ollama.

## Out of scope

Direct-provider activation requiring new billing credentials. Summarization, extraction, and bounded coding are subsequent slices in Milestone 5.

## Notes

Approval: “Right, then continue with milestone five”.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-11-30 12:51 UTC, Codex (handoff): Done: Ranked cloud classifiers and direct-provider inventory; staged smoke passed.; Next: Review, merge after CI, and install ranked models in the live verified-only config.; Open: Other cloud tasks and direct-provider gates remain in Milestone 5.; Tree: 12 dirty file(s)
- 2026-11-30 12:55 UTC, Codex (review: pass): Independent review verified ranked fallback and receipt safety, including a dropped HTTP response after dispatch, with passing tests and hygiene. [reviewer: guarded_cloud_review]
