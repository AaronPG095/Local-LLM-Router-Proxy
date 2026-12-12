---
title: Plan - Feature: Codex Astra Escalation
ticket: local://LLRP:LLRP-Plan-Codex-Astra-Escalation-2026-12
status: shipped
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Codex-Astra-Escalation-2026-12
agent: Gemini
branch: feat/codex-astra-escalation
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-12
reviewedBy: Codex
reviewVerdict: pass
reviewSession: /root/reviewer
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 204cbd5c9185c30c016981fee4793020d06f3b306c775afe25618c83e0ebe271
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/45
---
# Codex Astra Escalation

## Summary

Add optional `model` and `reasoning_effort` (`low|medium|high`) parameters to `codex_exec` so `gpt-6.2-sol` remains the default while demanding reviews/debugging can opt into `gpt-6.3-astra` at `medium` reasoning effort, plus a live head-to-head token/latency benchmark.

## Context

internal/mcp/codex.go, internal/mcp/server.go, docs/CLIENT_MATRIX.md, ROADMAP.md

## Open questions

None

## Acceptance criteria

- [x] AC1: `codex_exec` accepts optional `model` and `reasoning_effort` (`low|medium|high`) and passes `-m <model>` and `-c model_reasoning_effort=<effort>` as separate args when supplied, inheriting `~/.codex/config.toml` when omitted. verified(test): go test -v ./internal/mcp -run CodexExec passed, covering schema, omitted and independent overrides, exact argv, and rejected input.
- [x] AC2: Unit tests in `internal/mcp/codex_test.go` and `server_test.go` verify omitted fields, both overrides, and invalid `reasoning_effort` rejection. verified(test): go test -v ./internal/mcp -run CodexExec passed, covering schema, omitted and independent overrides, exact argv, and rejected input.
- [x] AC3: `ROADMAP.md` and `docs/CLIENT_MATRIX.md` document `gpt-6.3-astra` escalation, and `go test -v ./...` + `go build -o bin/llm-router-mcp.exe ./cmd/router-mcp` pass. verified(cmd): M15.4 and the client example are documented. go test -v ./... and go build -o bin/llm-router-mcp.exe ./cmd/router-mcp passed.

## Steps

- [x] Add `model` and `reasoning_effort` to `codex_exec` (`internal/mcp/codex.go`, `internal/mcp/server.go`) and unit tests (`codex_test.go`, `server_test.go`). (AC1, AC2) verified(test): go test -v ./internal/mcp -run CodexExec passed, covering schema, omitted and independent overrides, exact argv, and rejected input.
- [x] Update `ROADMAP.md` and `docs/CLIENT_MATRIX.md`, run `go test -v ./...`, and rebuild `bin/llm-router-mcp.exe`. (AC3) verified(cmd): M15.4 and the client example are documented. go test -v ./... and go build -o bin/llm-router-mcp.exe ./cmd/router-mcp passed.

## Risks

`codex-cli 0.172.0` might reject `-m gpt-6.3-astra` if it requires `0.177.3+`; mitigated by running a live smoke test and upgrading `@openai/codex` only if needed.

## Out of scope

Automatic quota-based switching between Sol and Astra inside `codex_exec`.

## Notes

User approval: "Use all recommendations. Do we really need Astra at high reasoning? Wouldn't medium be more than enough?" -> Use `gpt-6.3-astra` with `reasoning_effort: "medium"` for demanding tasks, `gpt-6.2-sol` as default.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-12 09:27 UTC, Codex (handoff): Done: Implemented model and reasoning overrides and verified all five checklist items with the Go tests and Windows builds.; Next: Run the live Astra smoke test and Sol/Astra benchmark from a signed-in Codex CLI.; Open: The current Codex CLI reports Not logged in.; Tree: 7 dirty file(s)
- 2026-12-12 09:27 UTC, Codex (review: pass): Independent review confirmed all three acceptance criteria and both steps, including optional schema, exact argv, and rejected input. Live verification requires a signed-in Codex CLI. [reviewer: /root/reviewer]
- 2026-12-12 09:28 UTC, Codex (review: pass): Independent review confirmed all acceptance criteria, including optional schema, exact argv, rejected input, and the final client example. Live verification requires a signed-in Codex CLI. [reviewer: /root/reviewer]
