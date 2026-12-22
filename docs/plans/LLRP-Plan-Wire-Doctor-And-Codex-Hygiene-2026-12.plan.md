---
title: Plan - Feature: Wire Doctor And Codex Hygiene
ticket: local://LLRP:LLRP-Plan-Wire-Doctor-And-Codex-Hygiene-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Wire-Doctor-And-Codex-Hygiene-2026-12
agent: Codex
branch: feat/m35-3-wire-doctor-codex-hygiene
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
---
# Wire Doctor And Codex Hygiene

## Summary

Harden `cmd/router/wire_clients.go` against snapshot read errors and TOML prefix overwrites, fix `doctor --strict` semantics in `internal/proxy/doctor.go` so healthy local/non-free-pool providers do not trigger false failures, and land the pending `internal/mcp/codex.go` process-tree/output-cap/login-cache improvements.

## Context

- `cmd/router/wire_clients.go:90-95,230-232,319-327` treats non-`NotExist` read errors as missing files and uses prefix matching for TOML keys.
- `internal/proxy/doctor.go:101-124` sets `status: "warn"` for healthy local `ollama` (`not_attested`) and intentionally excluded `subq` (`excluded_from_free_pool`).
- `internal/mcp/codex.go` has uncommitted process-tree kill, 64 KiB capped buffer, and 5-minute login-status cache changes on `main`.

## Open questions

None.

## Acceptance criteria

- [ ] `wire_clients.go` fails loudly on unexpected snapshot read errors (only treating `os.IsNotExist` as absent) and matches exact TOML keys (`key = ...`) instead of prefixes.
- [ ] `doctor --strict` treats healthy local fallback (`ollama`) and intentionally excluded non-free-pool providers as `ok` (not `warn`), while still failing on genuinely broken/missing checks.
- [ ] `internal/mcp/codex.go` changes are committed with passing `go test ./internal/mcp ./cmd/router ./internal/proxy` and clean working tree.

## Steps

- [ ] Fix snapshot read error handling and exact TOML key matching in `cmd/router/wire_clients.go`.
- [ ] Refine `doctor --strict` provider status classification in `internal/proxy/doctor.go` and update `doctor_test.go`.
- [ ] Verify and include the `internal/mcp/codex.go` improvements with tests.
- [ ] Run `go test ./...` and `go build`.

## Risks

- Changing `doctor.go` statuses must not hide real outages (cooling-down or unreachable local fallback must still fail `--strict`).

## Out of scope

- Removing `codex_exec` or changing MCP schemas.

## Notes

Milestone 35.3 (`docs/ROADMAP.md`). Clears P1 config-integrity, doctor semantics, and dirty working-tree findings.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
