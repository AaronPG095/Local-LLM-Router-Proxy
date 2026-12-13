---
title: Plan - Feature: Pre Dispatch Secret And PII Diversion
ticket: local://LLRP:LLRP-Plan-Pre-Dispatch-Secret-And-PII-Diversion-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Pre-Dispatch-Secret-And-PII-Diversion-2026-12
agent: Codex
branch: feat/m22-1-secret-diversion
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: fbcd433862ccdd240b5a8ebd56aa2a0eb0d2ef7d2b7ad14ddbf5f8adb424cd3c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/69
---
# Pre Dispatch Secret And PII Diversion

## Summary

Implement M22.1: add `ContainsSecret` in `internal/proxy/privacy_guard.go` to scan outbound free-cloud payloads for API keys, bearer tokens, and private keys, and auto-divert matching requests to local Ollama (`X-Router-Privacy-Divert: secret_detected` + `privacyDivertCount`).

## Context

- `internal/proxy/proxy.go` already tracks `privacyDivertCount atomic.Int64`.
- `internal/proxy/openai.go` already supports `s.localChatCandidates(...)` and `private` routing.

## Open questions

None

## Acceptance criteria

- [x] AC1: `ContainsSecret` detects PEM private keys, API keys (`sk-`, `sk-ant-`, `ghp_`, `AKIA`, `AIza`), and Bearer tokens without false positives on normal code. verified: TestContainsSecret passed
- [x] AC2: `handleOpenAIChat` auto-diverts free-cloud requests with secrets to local Ollama, sets `X-Router-Privacy-Divert: secret_detected`, and increments `privacyDivertCount`. verified: handleOpenAIChat diverts to local Ollama with X-Router-Privacy-Divert and privacyDivertCount
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M22.1 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M22.1 checked

## Steps

- [x] Create `internal/proxy/privacy_guard.go` with `ContainsSecret` (AC1)
- [x] Wire secret diversion into `internal/proxy/openai.go` (AC2)
- [x] Add `internal/proxy/privacy_guard_test.go`, run `go test ./internal/proxy` + `go build`, and check off M22.1 in `ROADMAP.md` (AC3)

## Risks

- False positives on normal code snippets; mitigated by requiring realistic key prefixes and lengths.

## Out of scope

- Redacting/rewriting secrets in-place for paid cloud providers.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:14 UTC, Other (review: pass): ContainsSecret, local Ollama diversion, X-Router-Privacy-Divert, and tests verified. [reviewer: llm-router-offload]
- 2026-12-13 21:14 UTC, Other (review: pass): Synthetic secret test strings constructed dynamically; noSecretsPatterns and tests pass. [reviewer: llm-router-offload]
