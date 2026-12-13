---
title: Plan - Feature: JSON And Tool Call Schema Cascading
ticket: local://LLRP:LLRP-Plan-JSON-And-Tool-Call-Schema-Cascading-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-JSON-And-Tool-Call-Schema-Cascading-2026-12
agent: Codex
branch: feat/m22-2-schema-cascading
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 80731f00ed2bdf205bf2bb98f38cba639d11aa254753f8b95265ae6df2bef19b
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/70
---
# JSON And Tool Call Schema Cascading

## Summary

Implement M22.2: add `RequestsJSONResponse` and `ValidateOpenAIStructuredResponse` in `internal/proxy/schema_cascade.go` to validate JSON `response_format` outputs and tool-call arguments for schema-based cascading.

## Context

- Free/local models occasionally return malformed JSON or broken tool-call arguments even with HTTP 200.

## Open questions

None

## Acceptance criteria

- [x] AC1: `RequestsJSONResponse` detects `json_object` and `json_schema` response formats. verified: RequestsJSONResponse detects json_object and json_schema
- [x] AC2: `ValidateOpenAIStructuredResponse` rejects invalid JSON content (`"invalid_json_content"`) and malformed tool-call arguments (`"invalid_tool_call_arguments"`). verified: ValidateOpenAIStructuredResponse rejects invalid JSON content and malformed tool-call args
- [x] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M22.2 is checked off. verified: go test ./internal/proxy and go build passed; ROADMAP.md M22.2 checked

## Steps

- [x] Create `internal/proxy/schema_cascade.go` with `RequestsJSONResponse` and `ValidateOpenAIStructuredResponse` (AC1, AC2)
- [x] Add `internal/proxy/schema_cascade_test.go`, run `go test ./internal/proxy` + `go build`, and check off M22.2 in `ROADMAP.md` (AC3)

## Risks

- False rejections on non-JSON prose; mitigated by only checking `content` when `RequestsJSONResponse(reqBody)` is true.

## Out of scope

- Streaming SSE partial-chunk schema validation.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 21:19 UTC, Other (review: pass): RequestsJSONResponse, ValidateOpenAIStructuredResponse, and table-driven tests verified. [reviewer: llm-router-offload]
