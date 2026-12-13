---
title: Plan - Feature: Prefix Cache Aware Sticky Routing
ticket: local://LLRP:LLRP-Plan-Prefix-Cache-Aware-Sticky-Routing-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Prefix-Cache-Aware-Sticky-Routing-2026-12
agent: Gemini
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

- [ ] AC1: `ComputePrefixHash`, `Record`, `Lookup`, and `PreferWarm` promote eligible warm targets without injecting ineligible targets or storing prompt text.
- [ ] AC2: `handleOpenAIChat` applies `PreferWarm` before dispatch (setting `X-Router-Prefix-Affinity: hit`) and records successful winners.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M18.2 is checked off.

## Steps

- [ ] Create `internal/proxy/prefix_affinity.go` with `PrefixAffinity` and `ComputePrefixHash` (AC1)
- [ ] Wire `PrefixAffinity` into `internal/proxy/proxy.go` and `internal/proxy/openai.go` (AC2)
- [ ] Add `internal/proxy/prefix_affinity_test.go`, run `go test ./...` and `go build`, and check off M18.2 in `ROADMAP.md` (AC3)

## Risks

- Pinning to an exhausted/ineligible target; mitigated by `PreferWarm` only promoting targets already present in the eligible `candidates` slice.

## Out of scope

- Cross-process Redis/SQLite prefix affinity persistence.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
