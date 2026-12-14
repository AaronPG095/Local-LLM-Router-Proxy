---
id: LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12
title: Plan - Feature: Automated ADW Ceremony Offload
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12
devTicketKey: LLRP:LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12
agent: Codex
branch: feat/m27-1-adw-offload
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: beddf986e3d2eb807c1e5d9686c5eb683db8a7267edb22f63abaf23c16c87c71
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/85
---

# LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12

## Summary
Add a `llm-router ceremony` CLI helper (and `RunCeremony` function) that routes `commit_msg`, `pr_summary`, and `review_summary` tasks to `router/free` via the local proxy.

## Context
- `ROADMAP.md` M27.1 requires wiring `adw` helpers to use `router/free` for commit messages, PR descriptions, and pre-review summaries.

## Acceptance criteria
- [x] AC1: `cmd/router/ceremony.go` implements `RunCeremony(ctx, baseURL, client, task, input, out)` calling `/v1/chat/completions` with `model: "router/free"` and `X-Router-Task: <task>`. verified: go test ./cmd/router
- [x] AC2: `cmd/router/main.go` wires `case "ceremony":` supporting `--task` (`commit_msg|pr_summary|review_summary`) and `--proxy` (default `http://127.0.0.1:8787`). verified: go test ./cmd/router
- [x] AC3: Unit tests with `httptest.NewServer` verify `model: "router/free"` and `X-Router-Task` header, `go test ./...` and `go build` pass, and `ROADMAP.md` M27.1 is checked off. verified: go test ./cmd/router

## Steps
- [x] Create `cmd/router/ceremony.go` and `cmd/router/ceremony_test.go`. verified: go test ./cmd/router
- [x] Wire `ceremony` subcommand in `cmd/router/main.go`. verified: go test ./cmd/router
- [x] Run `go test ./cmd/router` and `go build`. verified: go test ./cmd/router
- [x] Check off M27.1 in `ROADMAP.md`. verified: go test ./cmd/router

## Risks
- Proxy unreachable; return a clear error without modifying git state.

## Out of scope
- Replacing `git commit` or `gh pr create` directly.

## Progress log

- 2026-12-14 10:59 UTC, Other (review: pass): Pass: RunCeremony and ceremony CLI subcommand verified by go test ./cmd/router. [reviewer: llm-router-offload]
