---
title: Plan - Feature: Secret Diversion And Verify Allowlist
ticket: local://LLRP:LLRP-Plan-Secret-Diversion-And-Verify-Allowlist-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Secret-Diversion-And-Verify-Allowlist-2026-12
agent: Codex
branch: feat/m35-1-secret-diversion-verify-allowlist
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
---
# Secret Diversion And Verify Allowlist

## Summary

Fix two P0 security findings from the `2026-12-22` `repo-health` audit: (1) propagate effective `private` flag after `secretDivert` into `resolveDispatchPlan` so secret-bearing requests fail closed when no local candidate exists, and (2) replace the broad executable allowlist in `internal/mcp/gateway_tools.go` (`runVerification`) with a strict subcommand allowlist rejecting interpreter/eval/exec flags.

## Context

- `internal/proxy/openai.go:78-108,196` sets local `private = true` on `secretDivert`, but `resolveDispatchPlan` recomputes privacy from raw request headers and leaves cloud candidates intact if no local target exists.
- `internal/mcp/gateway_tools.go:211-225` allows `node`, `npx`, `go`, `npm`, etc. with arbitrary arguments, allowing arbitrary execution (e.g., `node -e`).

## Open questions

None.

## Acceptance criteria

- [ ] When `ContainsSecret(reqBody)` triggers `secretDivert`, `resolveDispatchPlan` strips all cloud candidates and rejects with HTTP `403`/`503` if no local candidate is eligible (never sends secret to cloud).
- [ ] `internal/mcp/gateway_tools.go` `runVerification` allows only explicit safe verification subcommands (`go test`, `go vet`, `go build`, `npm test`, `pytest`, `cargo test`, `echo`, `true`, `false`) and rejects eval/exec flags (`-e`, `--eval`, `-c`, `--exec`).
- [ ] Unit/integration tests cover both fixes and `go test ./internal/proxy ./internal/mcp` passes.

## Steps

- [ ] Propagate effective `private` (`ForcePrivate bool`) into `dispatchPlanOptions` / `resolveDispatchPlan` in `internal/proxy/openai.go` and `internal/proxy/proxy.go` (fail closed if no local candidate remains).
- [ ] Tighten `runVerification` allowlist in `internal/mcp/gateway_tools.go`.
- [ ] Add regression tests in `internal/proxy/secret_divert_test.go` (or existing test file) and `internal/mcp/gateway_tools_test.go`.
- [ ] Verify `go test ./internal/proxy ./internal/mcp` and `go build`.

## Risks

- Tightening `verify_cmd` could break legitimate flags; allow safe test/vet/build flags while rejecting arbitrary script/eval flags.

## Out of scope

- Changing secret-detection regex patterns in `ContainsSecret`.

## Notes

Milestone 35.1 (`docs/ROADMAP.md`). Addresses two P0 findings from the `2026-12-22` `repo-health` `RED` audit.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
