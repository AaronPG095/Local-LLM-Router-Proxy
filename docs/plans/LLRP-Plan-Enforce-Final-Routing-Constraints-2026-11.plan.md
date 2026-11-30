---
title: Plan - Fix: Enforce Final Routing Constraints
ticket: local://LLRP:LLRP-Plan-Enforce-Final-Routing-Constraints-2026-11
status: shipped
priority: 
state: 
due: 
appetite: L
version: 
impact: 
blueprint: docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md
devTicketKey: LLRP:LLRP-Plan-Enforce-Final-Routing-Constraints-2026-11
agent: Codex
branch: fix/final-routing-constraints
worktree: Local-LLM-Router-Proxy
startedAt: 2026-11-30
reviewedBy: Codex
reviewVerdict: pass
reviewSession: guarded_cloud_review
baseBranch: main
reviewFingerprint: 1bc670c351bd5739a15a554846c364539fc29af270946f0652bc7e1bc05ea084
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/13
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

- [x] AC1: The roadmap and linked blueprint cover the approved remaining work in milestone order. verified(inspect): Reviewed roadmap milestones and linked blueprint against the approved remaining work.
- [x] AC2: Private generation excludes remote candidates after budget downgrade on all four endpoints, prevents redirects, and avoids remote semantic embedding. verified(test): Private requests under budget downgrade use Ollama on all four protocols and send zero remote requests, including redirect and semantic embedding cases.
- [x] AC3: Configured provider limits and cooldowns gate each dispatch atomically. A blocked chain makes no upstream attempt, and an actual upstream failure retains its status when no eligible fallback exists. verified(test): 429 is preserved, cooled-down chains send zero further requests, and 16 parallel requests reserve one provider attempt with max_rpd 1.

## Steps

- [x] Write the roadmap, blueprint, and ADR (AC1, AC2, AC3). verified(inspect): Roadmap lists milestones 4–7; linked blueprint sequences the slices, and ADR-006 records privacy and fallback invariants.
- [x] Add regression tests and enforce final privacy and provider limits (AC2, AC3). verified(test): Reproduced both defects before changes; integration tests now pass for all four protocols and concurrent provider limits.
- [x] Run the full Go suite and Windows build (AC2, AC3). verified(test): go test -v ./... and Windows router build passed.

## Risks

Preserve normal public endpoint behavior and authenticated loopback aliases. Check provider limits at dispatch and keep the most recent upstream response when the rest of the chain is blocked.

## Out of scope

Direct provider activation, free-cloud policy consolidation, and client protocol expansion are tracked in later slices.

## Notes

Approval: “Okay, so let's extend the roadmap with everything that we want to still do. And then work through that.”

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-11-30 05:57 UTC, Codex (handoff): Done: Extended roadmap and implemented and tested the first dispatch constraint slice.; Next: Review, merge and deploy. Then consolidate free-only cloud eligibility under the blueprint.; Open: No direct provider activation in this slice.; Tree: 13 dirty file(s)
- 2026-11-30 06:01 UTC, Codex (review: pass): Independent review verified all four private protocol paths, atomic quota and UTC rollover, preserved 429, and passing test and hygiene gates. [reviewer: guarded_cloud_review]
