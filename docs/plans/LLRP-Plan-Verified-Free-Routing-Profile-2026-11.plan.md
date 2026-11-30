---
title: Plan - Feature: Verified Free Routing Profile
ticket: local://LLRP:LLRP-Plan-Verified-Free-Routing-Profile-2026-11
status: planned
priority: 
state: 
due: 
appetite: M
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Verified-Free-Routing-Profile-2026-11
agent: Codex
---
# Verified Free Routing Profile

## Summary

Add a verified-free profile that closes generic paid dispatch paths while preserving the guarded OpenRouter classifier and local fallback.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

## Open questions

None.

## Acceptance criteria

- [ ] AC1: Verified-free mode filters generic generation to loopback targets across all supported protocols and skips semantic embedding. An explicitly protected frontier request cannot silently downgrade.
- [ ] AC2: The existing explicit OpenRouter classifier remains available and uses its provider-backed checks. Default deployments preserve existing capabilities when the profile is unset.

## Steps

- [ ] Record profile boundaries and add regression tests (AC1, AC2).
- [ ] Implement and document the profile, then run the full Go suite and Windows build (AC1, AC2).

## Risks

Test cloud-primary, cloud-budget, and remote-embedding paths. Preserve local fallback and exercise a staged OpenRouter zero-charge smoke test.

## Out of scope

Additional providers, tasks, or client protocol features. Those follow the verified-free dispatch work.

## Notes

Approval: “Okay, so let's extend the roadmap with everything that we want to still do. And then work through that.”

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
