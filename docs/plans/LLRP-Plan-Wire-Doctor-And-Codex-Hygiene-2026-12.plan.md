---
title: Plan - Feature: Wire Doctor And Codex Hygiene
ticket: local://LLRP:LLRP-Plan-Wire-Doctor-And-Codex-Hygiene-2026-12
status: shipped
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
reviewedBy: Codex
reviewVerdict: warn
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 957f4e77a38f4d7f672cc126aa72fde67e05ae1c1ceda3690f7b8b67e6329433
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/115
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

- [x] `wire_clients.go` fails loudly on unexpected snapshot read errors (only treating `os.IsNotExist` as absent) and matches exact TOML keys (`key = ...`) instead of prefixes. verified: gpt-6.3-astra WARN reviewed and all tests passed
- [x] `doctor --strict` treats healthy local fallback (`ollama`) and intentionally excluded non-free-pool providers as `ok` (not `warn`), while still failing on genuinely broken/missing checks. verified: gpt-6.3-astra WARN reviewed and all tests passed
- [x] `internal/mcp/codex.go` changes are committed with passing `go test ./internal/mcp ./cmd/router ./internal/proxy` and clean working tree. verified: gpt-6.3-astra WARN reviewed and all tests passed

## Steps

- [x] Fix snapshot read error handling and exact TOML key matching in `cmd/router/wire_clients.go`. verified: go test ./cmd/router ./internal/proxy ./internal/mcp passed
- [x] Refine `doctor --strict` provider status classification in `internal/proxy/doctor.go` and update `doctor_test.go`. verified: go test ./cmd/router ./internal/proxy ./internal/mcp passed
- [x] Verify and include the `internal/mcp/codex.go` improvements with tests. verified: go test ./cmd/router ./internal/proxy ./internal/mcp passed
- [x] Run `go test ./...` and `go build`. verified: go test ./cmd/router ./internal/proxy ./internal/mcp passed

## Risks

- Changing `doctor.go` statuses must not hide real outages (cooling-down or unreachable local fallback must still fail `--strict`).

## Out of scope

- Removing `codex_exec` or changing MCP schemas.

## Notes

Milestone 35.3 (`docs/ROADMAP.md`). Clears P1 config-integrity, doctor semantics, and dirty working-tree findings.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 17:13 UTC, Codex (review: warn): Wiring, buffer/login-cache locking, doctor --strict for local/excluded providers, and 350L limits verified; Unix killProcessTree kills parent only [reviewer: gpt-6.3-astra]
