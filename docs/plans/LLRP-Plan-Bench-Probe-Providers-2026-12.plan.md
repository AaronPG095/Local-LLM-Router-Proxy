---
title: Plan - Feature: Bench-Probe-Providers
ticket: local://LLRP:LLRP-Plan-Bench-Probe-Providers-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Bench-Probe-Providers-2026-12
agent: Gemini
branch: feat/bench-probe-providers
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 9d365d5a-40fa-4ad0-98b4-9bc44a7779f9
baseBranch: main
reviewFingerprint: 312b275bb493554be6fab7708941f12af96d252c316d988a197d67cfcaf0750e
---
# Bench-Probe-Providers

## Summary

Add `-probe-providers` and `-config` flags to `bench/main.go` to probe every configured free provider individually (attested providers, Gemini Direct, OpenRouter `:free`, and local Ollama) and print a unified latency/status scorecard, and check off M9.2 in `ROADMAP.md`.

## Context

- `bench/main.go` currently supports `-live` (which runs 4 synthetic tasks through the proxy, hitting whichever top-priority provider succeeds).
- With 7 free providers configured, we need a direct per-provider probe to verify each provider's key, endpoint, model, and latency individually.

## Open questions

None

## Acceptance criteria

- [x] AC1: `bench/main.go` supports `-probe-providers` and `-config` (default `router.config.yaml`), loads DPAPI credentials (ignoring missing store), and probes attested providers, Gemini Direct, OpenRouter `:free`, and Ollama with a 12s timeout without printing secrets. verified: bench/main.go supports -probe-providers and -config, loads DPAPI credentials, and probes all configured free providers without printing secrets
- [x] AC2: `ROADMAP.md` M9.2 is checked off, and `go vet ./...` + `go test ./...` pass. verified: ROADMAP.md M9.2 checked off; go vet ./... and go test ./... pass

## Steps

- [x] Add `-probe-providers`, `-config`, and `runProviderProbe` to `bench/main.go` (AC1)
- [x] Check off M9.2 in `ROADMAP.md` and run `go vet ./...` + `go test ./...` (AC2)

## Risks

- Leaking API keys in error output: mitigated by only printing HTTP status codes and sanitized response snippets.

## Out of scope

- Streaming virtual pool (`router/free`, covered in M10).

## Notes

User approval: "Done."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 20:18 UTC, Gemini (review: pass): Independent review passed: -probe-providers, LoadCredentials, no secret leakage, and ROADMAP.md M9.2 verified. [reviewer: 9d365d5a-40fa-4ad0-98b4-9bc44a7779f9]
