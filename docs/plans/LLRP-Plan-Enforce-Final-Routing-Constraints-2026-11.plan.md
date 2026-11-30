---
title: Plan - Fix: Enforce Final Routing Constraints
ticket: local://LLRP:LLRP-Plan-Enforce-Final-Routing-Constraints-2026-11
status: planned
priority: 
state: 
due: 
appetite: L
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Enforce-Final-Routing-Constraints-2026-11
agent: Codex
---
# Enforce Final Routing Constraints

## Summary

Extend the roadmap and close the final privacy and provider-availability gaps before expanding cloud dispatch.

## Context

See architecture blueprint: `docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md`

`internal/proxy/proxy.go:240` builds candidates after privacy evaluation and can prepend a cloud downgrade. `internal/proxy/fallback.go:36` prechecks availability and tries the last candidate even when every candidate is blocked.

## Open questions

None.

## Acceptance criteria

- [ ] AC1: The roadmap and linked blueprint cover the approved remaining work in milestone order.
- [ ] AC2: Private generation excludes remote candidates after budget downgrade on all four endpoints, prevents redirects, and avoids remote semantic embedding.
- [ ] AC3: Configured provider limits and cooldowns gate each dispatch atomically. A blocked chain makes no upstream attempt, and an actual upstream failure retains its status when no eligible fallback exists.

## Steps

- [ ] Write the roadmap, blueprint, and ADR (AC1, AC2, AC3).
- [ ] Add regression tests and enforce final privacy and provider limits (AC2, AC3).
- [ ] Run the full Go suite and Windows build (AC2, AC3).

## Risks

Preserve normal public endpoint behavior and authenticated loopback aliases. Check provider limits at dispatch and keep the most recent upstream response when the rest of the chain is blocked.

## Out of scope

Direct provider activation, free-cloud policy consolidation, and client protocol expansion are tracked in later slices.

## Notes

Approval: “Okay, so let's extend the roadmap with everything that we want to still do. And then work through that.”

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
