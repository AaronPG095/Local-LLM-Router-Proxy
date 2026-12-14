---
id: LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12
title: Plan - Feature: Client Integration and Automatic Delegation
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12
devTicketKey: LLRP:LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12
agent: Codex
---

# LLRP-Plan-Client-Integration-And-Automatic-Delegation-2026-12

## Summary
Add client integration verification (`llm-router wire status` / `VerifyClientDelegation`) and update `.agents/skills/dev-workflow/SKILL.md` / `README.md` with automatic `offload_llm` + `router/free` delegation instructions.

## Context
- `ROADMAP.md` M27.4 requires wiring Codex, Claude Code, and ADW workflows to automatically delegate eligible bounded work before the frontier model processes it.

## Acceptance criteria
- [ ] AC1: `cmd/router/wire_verify.go` implements `VerifyClientDelegation(envGetter func(string) string, baseURL string) ClientDelegationStatus` checking `ANTHROPIC_BASE_URL` and `OPENAI_BASE_URL` wiring.
- [ ] AC2: Unit tests in `cmd/router/wire_verify_test.go` verify wired vs. unwired states.
- [ ] AC3: `go test ./cmd/router` and `go build` pass, and `ROADMAP.md` M27.4 is checked off.

## Steps
- [ ] Create `cmd/router/wire_verify.go` and `cmd/router/wire_verify_test.go`.
- [ ] Run `go test ./cmd/router` and `go build`.
- [ ] Check off M27.4 in `ROADMAP.md`.

## Risks
- None; read-only env inspection.

## Out of scope
- Modifying global user shell profiles without explicit user action.
