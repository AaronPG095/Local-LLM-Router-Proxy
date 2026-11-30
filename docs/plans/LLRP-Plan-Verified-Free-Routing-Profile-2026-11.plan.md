---
title: Plan - Feature: Verified Free Routing Profile
ticket: local://LLRP:LLRP-Plan-Verified-Free-Routing-Profile-2026-11
status: shipped
priority: 
state: 
due: 
appetite: M
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Verified-Free-Routing-Profile-2026-11
agent: Codex
branch: feat/verified-free-routing
worktree: Local-LLM-Router-Proxy
startedAt: 2026-11-30
reviewedBy: Codex
reviewVerdict: pass
reviewSession: guarded_cloud_review
baseBranch: main
reviewFingerprint: b952ed074407640ba2146b5da92f3dda8cc3cb0f081c804c17447893e78d335d
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/14
---
# Verified Free Routing Profile

## Summary

Add a verified-free profile that closes generic paid dispatch paths while preserving the guarded OpenRouter classifier and local fallback.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None.

## Acceptance criteria

- [x] AC1: Verified-free mode filters generic generation to loopback targets across all supported protocols and skips semantic embedding. An explicitly protected frontier request cannot silently downgrade. verified(test): Four protocol tests assert zero remote generation and embedding calls in verified-only mode and block protected cloud targets.
- [x] AC2: The existing explicit OpenRouter classifier remains available and uses its provider-backed checks. Default deployments preserve existing capabilities when the profile is unset. verified(test): OpenRouter mocks pass with the profile enabled and staged Windows returned shipping from OpenRouter at cost 0; default-mode mock pass-through passed.

## Steps

- [x] Record profile boundaries and add regression tests (AC1, AC2). verified(inspect): ADR-006 documents the profile and regression coverage preceded the changes.
- [x] Implement and document the profile, then run the full Go suite and Windows build (AC1, AC2). verified(test): README and example updated; go test -v ./... and Windows build passed.

## Risks

Test cloud-primary, cloud-budget, and remote-embedding paths. Preserve local fallback and exercise a staged OpenRouter zero-charge smoke test.

## Out of scope

Additional providers, tasks, or client protocol features. Those follow the verified-free dispatch work.

## Notes

Approval: “Okay, so let's extend the roadmap with everything that we want to still do. And then work through that.”

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-11-30 06:08 UTC, Codex (handoff): Done: Verified-only profile implemented and staged with real zero-cost cloud and local results.; Next: Independent review, merge on passing CI, and enable profile in the existing desktop config.; Open: Provider expansion follows profile deployment.; Tree: 10 dirty file(s)
- 2026-11-30 10:23 UTC, Codex (review: pass): Independent review verified exact cache isolation, protected primary scope, all protocol boundaries and passing test and hygiene gates. [reviewer: guarded_cloud_review]
