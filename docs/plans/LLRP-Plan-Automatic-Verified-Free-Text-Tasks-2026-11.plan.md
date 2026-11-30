---
title: Plan - Feature: Automatic Verified Free Text Tasks
ticket: local://LLRP:LLRP-Plan-Automatic-Verified-Free-Text-Tasks-2026-11
status: shipped
priority: 
state: 
due: 
appetite: L
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Automatic-Verified-Free-Text-Tasks-2026-11
agent: Codex
branch: feat/automatic-free-text-tasks
worktree: Local-LLM-Router-Proxy
startedAt: 2026-11-30
reviewedBy: Codex
reviewVerdict: pass
reviewSession: guarded_cloud_review
baseBranch: main
reviewFingerprint: d0ce1a6fc0322408b6d190e27880619429543ff8e50be1178b20649681cddebf
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/16
---
# Automatic Verified Free Text Tasks

## Summary

Automatically route supported non-sensitive tasks to verified free APIs before using a local fallback. Add guarded summary and structured extraction alongside classification.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None. Automatic cloud use applies to requests the caller marks non-sensitive. Private and frontier-protected work bypasses the free cloud path.

## Acceptance criteria

- [x] AC1: Configured automatic routing handles non-sensitive classification, summarization, and extraction without an explicit cloud toggle. Private, unmarked, and frontier-protected inputs never use automatic cloud routing. verified(test): Go regression cases and staged MCP exercises verified automatic non-sensitive routing and private local routing.
- [x] AC2: Tasks choose from ranked pinned free models. The zero-cap and receipt checks still apply, extraction validates its fields, and errors fall back locally. verified(test): Go tests cover receipt safety, ranked fallback, legacy classification, and strict extraction fields.
- [x] AC3: The provider inventory records the account actions and product constraints for all six providers. Full Go tests, Windows builds, and a synthetic live canary pass. verified(test): Six-provider inventory checked and staged live-API and Ollama canaries passed with full suite and builds.

## Steps

- [x] Record the routing policy and exercise task and privacy regressions (AC1, AC2). verified(test): ADR-005 records task boundaries. Tests cover private, unmarked, protected frontier, valid task output, and malformed extraction.
- [x] Implement the route and MCP fields and document the provider checks (AC1, AC2, AC3). verified(inspect): Task map, classes, MCP arguments, and six-provider inventory updated.
- [x] Verify the full suite, Windows builds, and zero-charge live canaries (AC3). verified(test): All Go tests and both Windows builds passed. Three staged MCP calls routed two non-sensitive tasks through OpenRouter at $0 and one private task to Ollama.

## Risks

An unsafe input could be treated as a small task. Require the caller to mark it non-sensitive for automatic routing, retain local and protected frontier guards, and test all blocked paths.

## Out of scope

Activation of unverified direct providers and automatic routing of frontier work. Account prerequisites are tracked in the provider inventory.

## Notes

Approval: “Automatically so as per your recommendation.” The user also approved verified free fallback, a zero maximum charge, and preferring free APIs when they are capable of the task.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-11-30 18:01 UTC, Codex (handoff): Done: Automatic text tasks implemented and verified on staged Windows MCP; dedicated Gemini project and saved key verified separately.; Next: Review and ship automatic text tasks, then add guarded direct Gemini billing verification.; Open: Continuous verification of the Gemini project needs a read-only Google Cloud identity.; Tree: 13 dirty file(s)
- 2026-11-30 18:07 UTC, Codex (review: pass): Independent review verified absolute local privacy precedence, bounded and validated extraction fallback, and passing test, hygiene, and workflow gates. [reviewer: guarded_cloud_review]
