---
title: Plan - Feature: Client Auto-Wiring
ticket: local://LLRP:LLRP-Plan-Client-Auto-Wiring-2026-12
status: shipped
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
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 8648f30752ff85b9e239883e666300cd04515ef72e4ec70c5db75de5c9e97f12
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/106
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

- [x] `llm-router wire --all` auto-detects and wires Codex CLI, Claude Code, Cursor, and ADW (plus env vars). verified: gpt-6.3-astra PASS and go test ./cmd/router passed
- [x] Reversible JSON snapshots are saved before edits and restored via `llm-router wire --restore`. verified: gpt-6.3-astra PASS and go test ./cmd/router passed
- [x] Drift checks via `llm-router wire --check` detect modified/unwired client configs and return an error on drift. verified: gpt-6.3-astra PASS and go test ./cmd/router passed
- [x] Unit tests in `cmd/router/wire_clients_test.go` and `go test ./...` / `go build` pass. verified: gpt-6.3-astra PASS and go test ./cmd/router passed

## Steps

- [x] Add `cmd/router/wire_clients.go` with auto-detection, wiring, snapshot/restore, and drift checks. verified: go test ./... and go build passed
- [x] Wire `--all`, `--check`, and `--restore` into `cmd/router/wire.go`. verified: go test ./... and go build passed
- [x] Add isolated `t.TempDir()` unit tests in `cmd/router/wire_clients_test.go`. verified: go test ./... and go build passed
- [x] Run `go test ./...` and `go build`. verified: go test ./... and go build passed

## Risks

- Modifying existing user config files (`config.toml`, `.claude.json`, `mcp.json`, `.adw.json`) must preserve unrelated settings and never corrupt TOML/JSON; mitigate with targeted JSON/TOML helpers and pre-edit snapshots.

## Out of scope

- Installing missing client CLIs or IDE extensions.

## Notes

Milestone 33.2 (`ROADMAP.md` line 253).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-18 12:34 UTC, Codex (review: pass): LLM_ROUTER_URL, snapshot merging, symlink bounds, and TOML section header parsing verified [reviewer: gpt-6.3-astra]
