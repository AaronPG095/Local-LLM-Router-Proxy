---
id: LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12
title: Plan - Feature: End-to-End Free-Token Smoke Suite
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12
devTicketKey: LLRP:LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12
agent: Codex
---

# LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12

## Summary
Add `llm-router smoke --free-only` (`RunSmoke` in `cmd/router/smoke.go`) to verify `/healthz`, `/api/dashboard`, and `router/free` chat completion end-to-end.

## Context
- `ROADMAP.md` M28.3 requires `llm-router smoke --free-only` to verify every configured free/local provider, `offload_llm` task, and control-plane endpoint end-to-end.

## Acceptance criteria
- [ ] AC1: `cmd/router/smoke.go` implements `RunSmoke(ctx, baseURL, client, freeOnly bool, out io.Writer) error` verifying `/healthz`, `/api/dashboard`, and `/v1/chat/completions` with `model: "router/free"`.
- [ ] AC2: `cmd/router/main.go` wires `smoke` subcommand supporting `--proxy` and `--free-only`.
- [ ] AC3: Unit tests in `cmd/router/smoke_test.go` using `httptest.NewServer` pass, `go test ./cmd/router` and `go build` pass, and `ROADMAP.md` M28.3 is checked off.

## Steps
- [ ] Create `cmd/router/smoke.go` and `cmd/router/smoke_test.go`.
- [ ] Wire `smoke` subcommand in `cmd/router/main.go`.
- [ ] Run `go test ./cmd/router` and `go build`.
- [ ] Check off M28.3 in `ROADMAP.md`.

## Risks
- None; read-only smoke check against local proxy.

## Out of scope
- Mutating live provider config during smoke test.
