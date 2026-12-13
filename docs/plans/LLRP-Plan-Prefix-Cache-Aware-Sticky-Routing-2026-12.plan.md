---
title: Plan - Feature: Prefix Cache Aware Sticky Routing
ticket: local://LLRP:LLRP-Plan-Prefix-Cache-Aware-Sticky-Routing-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Prefix-Cache-Aware-Sticky-Routing-2026-12
agent: Gemini
branch: feat/m18-2-prefix-cache-affinity
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: research-b0ce8429
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: a15a756bc6d5cadebc159373f7b5b7e31ad41c0853251c05eaf35c7770d2735a
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/57
---
# Prefix Cache Aware Sticky Routing

## Summary

Implement M18.2: add privacy-preserving SHA-256 prompt-prefix affinity (`PrefixAffinity`) in `internal/proxy/prefix_affinity.go` and wire it into `handleOpenAIChat` so eligible warm provider/model targets are preferred when within headroom.

## Context

- `internal/proxy/openai.go` resolves eligible `candidates` before dispatching upstream requests.
- `PrefixAffinity` stores only SHA-256 prefix hashes (no raw prompt text) with a 10m TTL and bounded map size.

## Open questions

None

## Acceptance criteria

- [x] AC1: `ComputePrefixHash`, `Record`, `Lookup`, and `PreferWarm` promote eligible warm targets without injecting ineligible targets or storing prompt text. verified: TestComputePrefixHashDeterministicAndMinLength + TestPrefixAffinityPreferWarmAndExpiry passed
- [x] AC2: `handleOpenAIChat` applies `PreferWarm` before dispatch (setting `X-Router-Prefix-Affinity: hit`) and records successful winners. verified: handleOpenAIChat PreferWarm + Record wired
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M18.2 is checked off. verified: go test ./... and go build passed; ROADMAP.md M18.2 checked

## Steps

- [x] Create `internal/proxy/prefix_affinity.go` with `PrefixAffinity` and `ComputePrefixHash` (AC1)
- [x] Wire `PrefixAffinity` into `internal/proxy/proxy.go` and `internal/proxy/openai.go` (AC2)
- [x] Add `internal/proxy/prefix_affinity_test.go`, run `go test ./...` and `go build`, and check off M18.2 in `ROADMAP.md` (AC3)

## Risks

- Pinning to an exhausted/ineligible target; mitigated by `PreferWarm` only promoting targets already present in the eligible `candidates` slice.

## Out of scope

- Cross-process Redis/SQLite prefix affinity persistence.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 12:25 UTC, Gemini (review: warn): PrefixAffinity thread-safety, SHA-256 hashing, TTL expiry, and PreferWarm non-injection verified. [reviewer: research-b0ce8429]
