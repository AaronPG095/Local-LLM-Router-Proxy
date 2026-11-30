---
title: Plan - Feature: Ranked Free Classifiers
ticket: local://LLRP:LLRP-Plan-Ranked-Free-Classifiers-2026-11
status: planned
priority: 
state: 
due: 
appetite: M
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Ranked-Free-Classifiers-2026-11
agent: Codex
---
# Ranked Free Classifiers

## Summary

Make the router choose from a ranked list of verified OpenRouter classifiers and record direct-provider eligibility. Preserve the local fallback and existing single-model configurations.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None. The live list uses candidates that pass synthetic classification and zero-cost checks.

## Acceptance criteria

- [ ] AC1: Configured pinned free classifiers are tried in order within one timeout. Rate limits, unavailable models, and invalid labels can fall through. Unverified billing receipts stop cloud dispatch.
- [ ] AC2: The provider inventory records evidence, direct activation blockers, and measured model selection. The full Go suite and Windows build pass. Live enablement uses only verified candidates.

## Steps

- [ ] Record the fallback contract and add regression tests (AC1).
- [ ] Implement ordered classification and verify legacy config and cloud safety (AC1).
- [ ] Document provider eligibility and canary results and run the verification gates (AC2).

## Risks

Provider limits or catalog changes can invalidate a candidate. Keep a shared time limit, verify the receipt, and fall back to Ollama.

## Out of scope

Direct-provider activation requiring new billing credentials. Summarization, extraction, and bounded coding are subsequent slices in Milestone 5.

## Notes

Approval: “Right, then continue with milestone five”.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
