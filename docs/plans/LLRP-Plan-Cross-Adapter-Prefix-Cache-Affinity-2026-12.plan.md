---
title: Plan - Feature: Cross Adapter Prefix Cache Affinity
ticket: local://LLRP:LLRP-Plan-Cross-Adapter-Prefix-Cache-Affinity-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Cross-Adapter-Prefix-Cache-Affinity-2026-12
agent: Codex
---
# Cross Adapter Prefix Cache Affinity

## Summary

Implement M21.3: extend `ComputePrefixHash` in `internal/proxy/prefix_affinity.go` to support Anthropic Messages (`system`) and OpenAI Responses (`instructions`/`input`), and wire `PreferWarm` + `Record` into `anthropic.go` and `responses.go`.

## Context

- `internal/proxy/prefix_affinity.go` currently parses OpenAI `messages` only.
- `internal/proxy/openai.go` already calls `PreferWarm` before dispatch and `Record` after `<400` responses.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `ComputePrefixHash` hashes Anthropic `system` and OpenAI Responses `instructions`/`input` prefixes (>=64 bytes, <=2048 bytes, SHA-256).
- [ ] AC2: `anthropic.go` and `responses.go` apply `PreferWarm` (setting `X-Router-Prefix-Affinity: hit`) and `Record` winners on `<400` responses.
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M21.3 is checked off.

## Steps

- [ ] Extend `ComputePrefixHash` in `internal/proxy/prefix_affinity.go` (AC1)
- [ ] Wire `PreferWarm` and `Record` into `internal/proxy/anthropic.go` and `internal/proxy/responses.go` (AC2)
- [ ] Add unit tests in `internal/proxy/prefix_affinity_test.go`, run `go test ./internal/proxy` + `go build`, and check off M21.3 in `ROADMAP.md` (AC3)

## Risks

- Pinning to an ineligible target; mitigated by `PreferWarm` only promoting targets already in `candidates`.

## Out of scope

- Gemini `v1beta` prefix affinity.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
