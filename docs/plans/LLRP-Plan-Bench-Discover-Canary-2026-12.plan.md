---
title: Plan - Feature: Bench-Discover-Canary
ticket: local://LLRP:LLRP-Plan-Bench-Discover-Canary-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Bench-Discover-Canary-2026-12
agent: Gemini
---
# Bench-Discover-Canary

## Summary

Add `-discover` flag to `bench/main.go` backed by `bench/discover.go` to query live provider model catalogs, filter non-chat models, classify candidates into Tier A (fast) and Tier B (heavy), and run a 3-prompt `$0` micro-canary to rank the best live models, with unit tests in `bench/discover_test.go` and M10.2 checked off in `ROADMAP.md`.

## Context

- `bench/main.go` currently supports `-live` and `-probe-providers`.
- Adding `-discover` automates finding the latest non-deprecated chat/coding models and verifying quality via 3 micro-canary prompts.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `bench/discover.go` implements `isNonChatModel`, `classifyModelTier`, `evaluateCanaryResponse`, and `runDiscover` wired to `-discover` in `bench/main.go`.
- [ ] AC2: `bench/discover_test.go` tests non-chat filtering, Tier A/B classification, and 3-prompt canary evaluation.
- [ ] AC3: `ROADMAP.md` M10.2 is checked off, and `go vet ./...` + `go test ./...` pass.

## Steps

- [ ] Create `bench/discover.go` and wire `-discover` in `bench/main.go` (AC1)
- [ ] Create `bench/discover_test.go` (AC2)
- [ ] Check off M10.2 in `ROADMAP.md` and run `go vet ./...` + `go test ./...` (AC3)

## Risks

- Provider `/models` catalog differences: mitigated by supporting OpenAI-compat `/models`, Cloudflare `/ai/models/search`, and Gemini `/v1beta/models`.

## Out of scope

- Auto-writing `router.config.yaml` (prints ready-to-paste YAML).

## Notes

User approval: "Update the ROADMAP.md and then implement."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
