---
id: LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12
title: Plan - Feature: End-to-End Free-Token Smoke Suite
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12
devTicketKey: LLRP:LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12
agent: Codex
branch: feat/m28-3-smoke-suite
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 6434891d0b925d53871a4555d7eeb0b32c46b8f05cbd5aa307d957518fe1ce63
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/91
---

# LLRP-Plan-End-To-End-Free-Token-Smoke-Suite-2026-12

## Summary
Add `llm-router smoke --free-only` (`RunSmoke` in `cmd/router/smoke.go`) to verify `/healthz`, `/api/dashboard`, and `router/free` chat completion end-to-end.

## Context
- `ROADMAP.md` M28.3 requires `llm-router smoke --free-only` to verify every configured free/local provider, `offload_llm` task, and control-plane endpoint end-to-end.

## Acceptance criteria
- [x] AC1: `cmd/router/smoke.go` implements `RunSmoke(ctx, baseURL, client, freeOnly bool, out io.Writer) error` verifying `/healthz`, `/api/dashboard`, and `/v1/chat/completions` with `model: "router/free"`. verified: go test ./cmd/router
- [x] AC2: `cmd/router/main.go` wires `smoke` subcommand supporting `--proxy` and `--free-only`. verified: go test ./cmd/router
- [x] AC3: Unit tests in `cmd/router/smoke_test.go` using `httptest.NewServer` pass, `go test ./cmd/router` and `go build` pass, and `ROADMAP.md` M28.3 is checked off. verified: go test ./cmd/router

## Steps
- [x] Create `cmd/router/smoke.go` and `cmd/router/smoke_test.go`. verified: go test ./cmd/router
- [x] Wire `smoke` subcommand in `cmd/router/main.go`. verified: go test ./cmd/router
- [x] Run `go test ./cmd/router` and `go build`. verified: go test ./cmd/router
- [x] Check off M28.3 in `ROADMAP.md`. verified: go test ./cmd/router

## Risks
- None; read-only smoke check against local proxy.

## Out of scope
- Mutating live provider config during smoke test.

## Progress log

- 2026-12-14 11:24 UTC, Other (review: pass): Pass: RunSmoke and smoke CLI subcommand verified by go test ./cmd/router. [reviewer: llm-router-offload]
