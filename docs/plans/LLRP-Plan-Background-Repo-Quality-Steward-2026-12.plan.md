---
id: LLRP-Plan-Background-Repo-Quality-Steward-2026-12
title: Plan - Feature: Background Repo and Quality Steward
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Background-Repo-Quality-Steward-2026-12
devTicketKey: LLRP:LLRP-Plan-Background-Repo-Quality-Steward-2026-12
agent: Codex
---

# LLRP-Plan-Background-Repo-Quality-Steward-2026-12

## Summary
Add `llm-router steward` CLI subcommand (`RunSteward` in `cmd/router/steward.go`) that runs provider health checks (`/healthz`) and golden-task evals (`RunEval`) using only `router/free` and local `ollama` models.

## Context
- `ROADMAP.md` M27.3 requires a scheduled/on-demand `llm-router` steward that runs `ShadowJudge` + `eval` + provider health checks using only `router/free` and `ollama:gemma4:*`.

## Acceptance criteria
- [ ] AC1: `cmd/router/steward.go` implements `RunSteward(ctx, baseURL, client, store, out)` which checks `<baseURL>/healthz` and runs `RunEval` on `router/free` + `ollama:gemma4:e4b`.
- [ ] AC2: `cmd/router/main.go` wires `case "steward":` supporting `--proxy` (default `http://127.0.0.1:8787`).
- [ ] AC3: Unit tests with `httptest.NewServer` verify `/healthz` + `eval` execution, `go test ./...` and `go build` pass, and `ROADMAP.md` M27.3 is checked off.

## Steps
- [ ] Create `cmd/router/steward.go` and `cmd/router/steward_test.go`.
- [ ] Wire `steward` subcommand in `cmd/router/main.go`.
- [ ] Run `go test ./cmd/router` and `go build`.
- [ ] Check off M27.3 in `ROADMAP.md`.

## Risks
- Proxy `/healthz` non-200; fail fast with a clear health-check error.

## Out of scope
- Installing OS-level cron/Task Scheduler entries automatically.
