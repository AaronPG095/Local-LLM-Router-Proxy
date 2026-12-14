---
id: LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12
title: Plan - Feature: Client Integration and Automatic Delegation
status: in-progress
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12
devTicketKey: LLRP:LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12
agent: Codex
branch: feat/m27-4-client-delegation
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: d38fb047352dfbc4ff942ed925edae509bbd1bcd4f746ff4b5bb41e69defd965
---

# LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12

## Summary
Add client integration verification (`llm-router wire status` / `VerifyClientDelegation`) and update `.agents/skills/dev-workflow/SKILL.md` / `README.md` with automatic `offload_llm` + `router/free` delegation instructions.

## Context
- `ROADMAP.md` M27.4 requires wiring Codex, Claude Code, and ADW workflows to automatically delegate eligible bounded work before the frontier model processes it.

## Acceptance criteria
- [x] AC1: `cmd/router/wire_verify.go` implements `VerifyClientDelegation(envGetter func(string) string, baseURL string) ClientDelegationStatus` checking `ANTHROPIC_BASE_URL` and `OPENAI_BASE_URL` wiring. verified: go test ./cmd/router
- [x] AC2: Unit tests in `cmd/router/wire_verify_test.go` verify wired vs. unwired states. verified: go test ./cmd/router
- [x] AC3: `go test ./cmd/router` and `go build` pass, and `ROADMAP.md` M27.4 is checked off. verified: go test ./cmd/router

## Steps
- [ ] Create `cmd/router/wire_verify.go` and `cmd/router/wire_verify_test.go`.
- [ ] Run `go test ./cmd/router` and `go build`.
- [ ] Check off M27.4 in `ROADMAP.md`.

## Risks
- None; read-only env inspection.

## Out of scope
- Modifying global user shell profiles without explicit user action.

## Progress log

- 2026-12-14 11:12 UTC, Other (review: pass): Pass: VerifyClientDelegation verified by go test ./cmd/router. [reviewer: llm-router-offload]
