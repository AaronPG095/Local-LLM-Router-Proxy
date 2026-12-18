---
title: Plan - Feature: Unified MCP Gateway
ticket: local://LLRP:LLRP-Plan-Unified-MCP-Gateway-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Unified-MCP-Gateway-2026-12
agent: Codex
branch: feat/m33-1-unified-mcp-gateway
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: dc45b6969b2ac7b6d4710dd8fe805b6fd2e0bf556c2d5348ededd4167064fdcf
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/105
---
# Unified MCP Gateway

## Summary

Expose `offload_llm`, `draft_and_verify`, and `ceremony` over the unified `internal/mcp` stdio MCP server (`cmd/router-mcp`), backed by resilient proxy auto-start/retry and live savings counters from `/metrics/summary`.

## Context

- `internal/mcp/tools.go` already defines `offload_llm`, `router_metrics`, `router_cache_purge`, and `codex_exec`.
- `cmd/router/draft_verify.go` and `cmd/router/main.go` (`runCeremony`) implement the CLI equivalents; `internal/mcp/gateway_tools.go` will expose `draft_and_verify` and `ceremony` directly over MCP.

## Open questions

None.

## Acceptance criteria

- [x] Register `draft_and_verify` and `ceremony` tools in `internal/mcp` alongside `offload_llm`. verified: gpt-6.3-astra PASS and go test -v ./internal/mcp passed
- [x] Include live savings counters from `/metrics/summary` in gateway tool responses without failing if metrics are temporarily unavailable. verified: gpt-6.3-astra PASS and go test -v ./internal/mcp passed
- [x] Add `httptest` coverage in `internal/mcp/gateway_tools_test.go` and pass `go test ./...` and `go build`. verified: gpt-6.3-astra PASS and go test -v ./internal/mcp passed

## Steps

- [x] Add `internal/mcp/gateway_tools.go` with `draft_and_verify`, `ceremony`, and live savings counters. verified: go test ./... and go build passed
- [x] Wire new tools into `internal/mcp/tools.go` and `internal/mcp/server.go`. verified: go test ./... and go build passed
- [x] Add `httptest` tests in `internal/mcp/gateway_tools_test.go`. verified: go test ./... and go build passed
- [x] Run `go test ./...` and `go build`. verified: go test ./... and go build passed

## Risks

- Verification command execution in `draft_and_verify` could hang or fail if unbounded; mitigate with context timeout and optional `verify_cmd`.
- `/metrics/summary` fetch failure should never break `offload_llm`, `draft_and_verify`, or `ceremony`; mitigate with best-effort non-fatal savings footer.

## Out of scope

- Changing proxy HTTP routing policies or adding new CLI subcommands.

## Notes

Milestone 33.1 (`ROADMAP.md` line 252).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-18 12:12 UTC, Codex (review: pass): Both findings resolved: real MetricsSummary keys decoded and allowlisted non-shell verify_cmd with 500ms WaitDelay [reviewer: gpt-6.3-astra]
