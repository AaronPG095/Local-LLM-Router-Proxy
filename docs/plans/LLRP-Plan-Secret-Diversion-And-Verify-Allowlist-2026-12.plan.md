---
title: Plan - Feature: Secret Diversion And Verify Allowlist
ticket: local://LLRP:LLRP-Plan-Secret-Diversion-And-Verify-Allowlist-2026-12
status: shipped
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
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 9bb7043ea5d53a539bc8e697ce0b760201a03f5069cb570ba981fc0a1ce1dd19
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/113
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

- [x] When `ContainsSecret(reqBody)` triggers `secretDivert`, `resolveDispatchPlan` strips all cloud candidates and rejects with HTTP `403`/`503` if no local candidate is eligible (never sends secret to cloud). verified: gpt-6.3-astra findings resolved (secretDivert + strict verify_cmd) and tests passed
- [x] `internal/mcp/gateway_tools.go` `runVerification` allows only explicit safe verification subcommands (`go test`, `go vet`, `go build`, `npm test`, `pytest`, `cargo test`, `echo`, `true`, `false`) and rejects eval/exec flags (`-e`, `--eval`, `-c`, `--exec`). verified: gpt-6.3-astra findings resolved (secretDivert + strict verify_cmd) and tests passed
- [x] Unit/integration tests cover both fixes and `go test ./internal/proxy ./internal/mcp` passes. verified: gpt-6.3-astra findings resolved (secretDivert + strict verify_cmd) and tests passed

## Steps

- [x] Propagate effective `private` (`ForcePrivate bool`) into `dispatchPlanOptions` / `resolveDispatchPlan` in `internal/proxy/openai.go` and `internal/proxy/proxy.go` (fail closed if no local candidate remains). verified: go test ./internal/proxy ./internal/mcp and go build passed
- [x] Tighten `runVerification` allowlist in `internal/mcp/gateway_tools.go`. verified: go test ./internal/proxy ./internal/mcp and go build passed
- [x] Add regression tests in `internal/proxy/secret_divert_test.go` (or existing test file) and `internal/mcp/gateway_tools_test.go`. verified: go test ./internal/proxy ./internal/mcp and go build passed
- [x] Verify `go test ./internal/proxy ./internal/mcp` and `go build`. verified: go test ./internal/proxy ./internal/mcp and go build passed

## Risks

- Tightening `verify_cmd` could break legitimate flags; allow safe test/vet/build flags while rejecting arbitrary script/eval flags.

## Out of scope

- Changing secret-detection regex patterns in `ContainsSecret`.

## Notes

Milestone 35.1 (`docs/ROADMAP.md`). Addresses two P0 findings from the `2026-12-22` `repo-health` `RED` audit.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 16:58 UTC, Codex (review: pass): Fail-closed secret diversion (403, 0 cloud hits) and strict verify_cmd allowlist blocking --toolexec/--script-shell verified [reviewer: gpt-6.3-astra]
- 2026-12-22 16:59 UTC, Codex (review: pass): Fail-closed secret diversion (403, 0 cloud hits) and strict verify_cmd allowlist blocking --toolexec/--script-shell verified [reviewer: gpt-6.3-astra]
