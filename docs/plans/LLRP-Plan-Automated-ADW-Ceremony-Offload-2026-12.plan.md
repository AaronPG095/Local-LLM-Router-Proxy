---
id: LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12
title: Plan - Feature: Automated ADW Ceremony Offload
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12
devTicketKey: LLRP:LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12
agent: Codex
---

# LLRP-Plan-Automated-ADW-Ceremony-Offload-2026-12

## Summary
Add a `llm-router ceremony` CLI helper (and `RunCeremony` function) that routes `commit_msg`, `pr_summary`, and `review_summary` tasks to `router/free` via the local proxy.

## Context
- `ROADMAP.md` M27.1 requires wiring `adw` helpers to use `router/free` for commit messages, PR descriptions, and pre-review summaries.

## Acceptance criteria
- [ ] AC1: `cmd/router/ceremony.go` implements `RunCeremony(ctx, baseURL, client, task, input, out)` calling `/v1/chat/completions` with `model: "router/free"` and `X-Router-Task: <task>`.
- [ ] AC2: `cmd/router/main.go` wires `case "ceremony":` supporting `--task` (`commit_msg|pr_summary|review_summary`) and `--proxy` (default `http://127.0.0.1:8787`).
- [ ] AC3: Unit tests with `httptest.NewServer` verify `model: "router/free"` and `X-Router-Task` header, `go test ./...` and `go build` pass, and `ROADMAP.md` M27.1 is checked off.

## Steps
- [ ] Create `cmd/router/ceremony.go` and `cmd/router/ceremony_test.go`.
- [ ] Wire `ceremony` subcommand in `cmd/router/main.go`.
- [ ] Run `go test ./cmd/router` and `go build`.
- [ ] Check off M27.1 in `ROADMAP.md`.

## Risks
- Proxy unreachable; return a clear error without modifying git state.

## Out of scope
- Replacing `git commit` or `gh pr create` directly.
