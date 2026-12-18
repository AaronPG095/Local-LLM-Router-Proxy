---
title: Plan - Feature: Unified MCP Gateway
ticket: local://LLRP:LLRP-Plan-Unified-MCP-Gateway-2026-12
status: in-progress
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

- [ ] Register `draft_and_verify` and `ceremony` tools in `internal/mcp` alongside `offload_llm`.
- [ ] Include live savings counters from `/metrics/summary` in gateway tool responses without failing if metrics are temporarily unavailable.
- [ ] Add `httptest` coverage in `internal/mcp/gateway_tools_test.go` and pass `go test ./...` and `go build`.

## Steps

- [ ] Add `internal/mcp/gateway_tools.go` with `draft_and_verify`, `ceremony`, and live savings counters.
- [ ] Wire new tools into `internal/mcp/tools.go` and `internal/mcp/server.go`.
- [ ] Add `httptest` tests in `internal/mcp/gateway_tools_test.go`.
- [ ] Run `go test ./...` and `go build`.

## Risks

- Verification command execution in `draft_and_verify` could hang or fail if unbounded; mitigate with context timeout and optional `verify_cmd`.
- `/metrics/summary` fetch failure should never break `offload_llm`, `draft_and_verify`, or `ceremony`; mitigate with best-effort non-fatal savings footer.

## Out of scope

- Changing proxy HTTP routing policies or adding new CLI subcommands.

## Notes

Milestone 33.1 (`ROADMAP.md` line 252).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
