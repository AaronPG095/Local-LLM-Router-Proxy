---
title: Plan - Feature: Automatic Verified Free Text Tasks
ticket: local://LLRP:LLRP-Plan-Automatic-Verified-Free-Text-Tasks-2026-11
status: planned
priority: 
state: 
due: 
appetite: L
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Automatic-Verified-Free-Text-Tasks-2026-11
agent: Codex
---
# Automatic Verified Free Text Tasks

## Summary

Automatically route supported non-sensitive tasks to verified free APIs before using a local fallback. Add guarded summary and structured extraction alongside classification.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None. Automatic cloud use applies to requests the caller marks non-sensitive. Private and frontier-protected work bypasses the free cloud path.

## Acceptance criteria

- [ ] AC1: Configured automatic routing handles non-sensitive classification, summarization, and extraction without an explicit cloud toggle. Private, unmarked, and frontier-protected inputs never use automatic cloud routing.
- [ ] AC2: Tasks choose from ranked pinned free models. The zero-cap and receipt checks still apply, extraction validates its fields, and errors fall back locally.
- [ ] AC3: The provider inventory records the account actions and product constraints for all six providers. Full Go tests, Windows builds, and a synthetic live canary pass.

## Steps

- [ ] Record the routing policy and exercise task and privacy regressions (AC1, AC2).
- [ ] Implement the route and MCP fields and document the provider checks (AC1, AC2, AC3).
- [ ] Verify the full suite, Windows builds, and zero-charge live canaries (AC3).

## Risks

An unsafe input could be treated as a small task. Require the caller to mark it non-sensitive for automatic routing, retain local and protected frontier guards, and test all blocked paths.

## Out of scope

Activation of unverified direct providers and automatic routing of frontier work. Account prerequisites are tracked in the provider inventory.

## Notes

Approval: “Automatically so as per your recommendation.” The user also approved verified free fallback, a zero maximum charge, and preferring free APIs when they are capable of the task.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
