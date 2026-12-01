---
title: Plan - Feature: Codex-Exec-MCP-Tool
ticket: local://LLRP:LLRP-Plan-Codex-Exec-MCP-Tool-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Codex-Exec-MCP-Tool-2026-12
agent: Gemini
branch: feat/codex-exec-mcp-tool
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 67567c55-7da8-4348-95dd-ce0866a9862b
baseBranch: main
reviewFingerprint: e1aa7cbe34738386d7a6622cf63745cb926bf9d0a073d5cc394943aa602293bb
---
# Codex-Exec-MCP-Tool

## Summary

Add a read-only-by-default `codex_exec` worker tool to `internal/mcp/` (`bin/llm-router-mcp.exe`) that invokes the official `codex exec` CLI using the user's native ChatGPT login, with closed stdin, `OPENAI_BASE_URL` stripped, and timeout clamping.

## Context

- `internal/mcp/server.go` exposes `offload_llm`, `router_metrics`, and `router_cache_purge`.
- `codex exec` hangs if stdin is not closed (`cmd.Stdin = nil`) and routes through `127.0.0.1:8787` unless `OPENAI_BASE_URL` is stripped from the subprocess environment.
- We must never extract or replay `~/.codex/auth.json` tokens outside the official `codex` CLI.

## Open questions

None

## Acceptance criteria

- [x] AC1: `tools/list` exposes `codex_exec` with `prompt` required, `sandbox` defaulting to `"read-only"` (`["read-only", "workspace-write"]`), and `timeout_seconds` defaulting to `120` clamped to `[10, 300]`. verified: tools/list exposes codex_exec with prompt required, read-only default, and timeout_seconds clamped [10, 300]
- [x] AC2: `sanitizedCodexEnv` strips `OPENAI_BASE_URL` (case-insensitive), `defaultRunCodex` closes stdin (`cmd.Stdin = nil`) and checks `codex login status`, and `internal/mcp/codex_test.go` passes. verified: sanitizedCodexEnv strips OPENAI_BASE_URL, defaultRunCodex closes stdin and checks codex login status, and internal/mcp/codex_test.go passes
- [x] AC3: `docs/CLIENT_MATRIX.md` and `docs/WORKFLOW_INTEGRATION.md` document `codex_exec`, and `go vet ./...` + `go test ./...` pass. verified: docs/CLIENT_MATRIX.md and docs/WORKFLOW_INTEGRATION.md updated; go vet ./... and go test ./... passed

## Steps

- [x] Add `runCodexFn` hook, `codex_exec` tool schema, and `callTool` dispatch in `internal/mcp/server.go` (AC1)
- [x] Implement `internal/mcp/codex.go` (`sanitizedCodexEnv`, `callCodexExec`, `defaultRunCodex` with closed stdin, `codex login status`, and output cap) (AC1, AC2)
- [x] Add unit tests in `internal/mcp/codex_test.go` covering schema, env sanitization, validation, timeout clamping, and runner errors (AC1, AC2)
- [x] Document `codex_exec` in `docs/CLIENT_MATRIX.md` and `docs/WORKFLOW_INTEGRATION.md` and verify `go vet ./...` + `go test ./...` (AC3)

## Risks

- `codex exec` hanging on stdin or hitting `OPENAI_BASE_URL`: mitigated by `cmd.Stdin = nil`, `sanitizedCodexEnv`, and `context.WithTimeout`.

## Out of scope

- Extracting or replaying ChatGPT OAuth tokens outside `codex` CLI.

## Notes

User approval: "Do all as per your recommendation."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 17:44 UTC, Gemini (review: pass): Independent review passed: codex_exec sets cmd.Stdin=nil, strips OPENAI_BASE_URL, defaults to read-only, clamps timeout [10,300], and all tests pass. [reviewer: 67567c55-7da8-4348-95dd-ce0866a9862b]
