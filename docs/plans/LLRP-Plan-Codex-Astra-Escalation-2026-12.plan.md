---
title: Plan - Feature: Codex Astra Escalation
ticket: local://LLRP:LLRP-Plan-Codex-Astra-Escalation-2026-12
status: planned
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Codex-Astra-Escalation-2026-12
agent: Gemini
---
# Codex Astra Escalation

## Summary

Add optional `model` and `reasoning_effort` (`low|medium|high`) parameters to `codex_exec` so `gpt-6.2-sol` remains the default while demanding reviews/debugging can opt into `gpt-6.3-astra` at `medium` reasoning effort, plus a live head-to-head token/latency benchmark.

## Context

internal/mcp/codex.go, internal/mcp/server.go, docs/CLIENT_MATRIX.md, ROADMAP.md

## Open questions

None

## Acceptance criteria

- [ ] AC1: `codex_exec` accepts optional `model` and `reasoning_effort` (`low|medium|high`) and passes `-m <model>` and `-c model_reasoning_effort=<effort>` as separate args when supplied, inheriting `~/.codex/config.toml` when omitted.
- [ ] AC2: Unit tests in `internal/mcp/codex_test.go` and `server_test.go` verify omitted fields, both overrides, and invalid `reasoning_effort` rejection.
- [ ] AC3: `ROADMAP.md` and `docs/CLIENT_MATRIX.md` document `gpt-6.3-astra` escalation, and `go test -v ./...` + `go build -o bin/llm-router-mcp.exe ./cmd/router-mcp` pass.

## Steps

- [ ] Add `model` and `reasoning_effort` to `codex_exec` (`internal/mcp/codex.go`, `internal/mcp/server.go`) and unit tests (`codex_test.go`, `server_test.go`). (AC1, AC2)
- [ ] Update `ROADMAP.md` and `docs/CLIENT_MATRIX.md`, run `go test -v ./...`, and rebuild `bin/llm-router-mcp.exe`. (AC3)

## Risks

`codex-cli 0.172.0` might reject `-m gpt-6.3-astra` if it requires `0.177.3+`; mitigated by running a live smoke test and upgrading `@openai/codex` only if needed.

## Out of scope

Automatic quota-based switching between Sol and Astra inside `codex_exec`.

## Notes

User approval: "Use all recommendations. Do we really need Astra at high reasoning? Wouldn't medium be more than enough?" -> Use `gpt-6.3-astra` with `reasoning_effort: "medium"` for demanding tasks, `gpt-6.2-sol` as default.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
