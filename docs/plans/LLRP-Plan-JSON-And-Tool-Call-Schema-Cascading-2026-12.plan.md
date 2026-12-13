---
title: Plan - Feature: JSON And Tool Call Schema Cascading
ticket: local://LLRP:LLRP-Plan-JSON-And-Tool-Call-Schema-Cascading-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-JSON-And-Tool-Call-Schema-Cascading-2026-12
agent: Codex
---
# JSON And Tool Call Schema Cascading

## Summary

Implement M22.2: add `RequestsJSONResponse` and `ValidateOpenAIStructuredResponse` in `internal/proxy/schema_cascade.go` to validate JSON `response_format` outputs and tool-call arguments for schema-based cascading.

## Context

- Free/local models occasionally return malformed JSON or broken tool-call arguments even with HTTP 200.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `RequestsJSONResponse` detects `json_object` and `json_schema` response formats.
- [ ] AC2: `ValidateOpenAIStructuredResponse` rejects invalid JSON content (`"invalid_json_content"`) and malformed tool-call arguments (`"invalid_tool_call_arguments"`).
- [ ] AC3: `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M22.2 is checked off.

## Steps

- [ ] Create `internal/proxy/schema_cascade.go` with `RequestsJSONResponse` and `ValidateOpenAIStructuredResponse` (AC1, AC2)
- [ ] Add `internal/proxy/schema_cascade_test.go`, run `go test ./internal/proxy` + `go build`, and check off M22.2 in `ROADMAP.md` (AC3)

## Risks

- False rejections on non-JSON prose; mitigated by only checking `content` when `RequestsJSONResponse(reqBody)` is true.

## Out of scope

- Streaming SSE partial-chunk schema validation.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
