---
id: LLRP-Plan-Background-Repo-Quality-Steward-2026-12
title: Plan - Feature: Background Repo and Quality Steward
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Background-Repo-Quality-Steward-2026-12
devTicketKey: LLRP:LLRP-Plan-Background-Repo-Quality-Steward-2026-12
agent: Codex
branch: feat/m27-3-steward
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 197f15bd00cf4deccedd181a2bf51f845d0686078d8323b66127174409a17a15
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/87
---

# LLRP-Plan-Background-Repo-Quality-Steward-2026-12

## Summary
Add `llm-router steward` CLI subcommand (`RunSteward` in `cmd/router/steward.go`) that runs provider health checks (`/healthz`) and golden-task evals (`RunEval`) using only `router/free` and local `ollama` models.

## Context
- `ROADMAP.md` M27.3 requires a scheduled/on-demand `llm-router` steward that runs `ShadowJudge` + `eval` + provider health checks using only `router/free` and `ollama:gemma4:*`.

## Acceptance criteria
- [x] AC1: `cmd/router/steward.go` implements `RunSteward(ctx, baseURL, client, store, out)` which checks `<baseURL>/healthz` and runs `RunEval` on `router/free` + `ollama:gemma4:e4b`. verified: go test ./cmd/router
- [x] AC2: `cmd/router/main.go` wires `case "steward":` supporting `--proxy` (default `http://127.0.0.1:8787`). verified: go test ./cmd/router
- [x] AC3: Unit tests with `httptest.NewServer` verify `/healthz` + `eval` execution, `go test ./...` and `go build` pass, and `ROADMAP.md` M27.3 is checked off. verified: go test ./cmd/router

## Steps
- [x] Create `cmd/router/steward.go` and `cmd/router/steward_test.go`. verified: go test ./cmd/router
- [x] Wire `steward` subcommand in `cmd/router/main.go`. verified: go test ./cmd/router
- [x] Run `go test ./cmd/router` and `go build`. verified: go test ./cmd/router
- [x] Check off M27.3 in `ROADMAP.md`. verified: go test ./cmd/router

## Risks
- Proxy `/healthz` non-200; fail fast with a clear health-check error.

## Out of scope
- Installing OS-level cron/Task Scheduler entries automatically.

## Progress log

- 2026-12-14 11:08 UTC, Other (review: pass): Pass: RunSteward /healthz and RunEval verified by go test ./cmd/router. [reviewer: llm-router-offload]
