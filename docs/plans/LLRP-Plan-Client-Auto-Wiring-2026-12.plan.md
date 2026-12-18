---
title: Plan - Feature: Client Auto-Wiring
ticket: local://LLRP:LLRP-Plan-Client-Auto-Wiring-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Client-Auto-Wiring-2026-12
agent: Codex
branch: feat/m33-2-wire-all
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
---
# Client Auto-Wiring

## Summary

Implement `llm-router wire --all` (plus `--check` drift detection and `--restore` rollback) in `cmd/router/wire_clients.go` and `cmd/router/wire.go` to auto-detect and wire Codex CLI, Claude Code, Cursor, and ADW with reversible snapshots.

## Context

- `cmd/router/wire.go` currently supports `claude-code`, `openai`, `status`, and `unwire` via `wireEnvStore`.
- `cmd/router/wire_verify.go` checks `ANTHROPIC_BASE_URL` and `OPENAI_BASE_URL`.

## Open questions

None.

## Acceptance criteria

- [ ] `llm-router wire --all` auto-detects and wires Codex CLI, Claude Code, Cursor, and ADW (plus env vars).
- [ ] Reversible JSON snapshots are saved before edits and restored via `llm-router wire --restore`.
- [ ] Drift checks via `llm-router wire --check` detect modified/unwired client configs and return an error on drift.
- [ ] Unit tests in `cmd/router/wire_clients_test.go` and `go test ./...` / `go build` pass.

## Steps

- [ ] Add `cmd/router/wire_clients.go` with auto-detection, wiring, snapshot/restore, and drift checks.
- [ ] Wire `--all`, `--check`, and `--restore` into `cmd/router/wire.go`.
- [ ] Add isolated `t.TempDir()` unit tests in `cmd/router/wire_clients_test.go`.
- [ ] Run `go test ./...` and `go build`.

## Risks

- Modifying existing user config files (`config.toml`, `.claude.json`, `mcp.json`, `.adw.json`) must preserve unrelated settings and never corrupt TOML/JSON; mitigate with targeted JSON/TOML helpers and pre-edit snapshots.

## Out of scope

- Installing missing client CLIs or IDE extensions.

## Notes

Milestone 33.2 (`ROADMAP.md` line 253).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
