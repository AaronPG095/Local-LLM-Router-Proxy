---
title: Plan - Feature: Draft Verify And Reload Safety
ticket: local://LLRP:LLRP-Plan-Draft-Verify-And-Reload-Safety-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Draft-Verify-And-Reload-Safety-2026-12
agent: Codex
---
# Draft Verify And Reload Safety

## Summary

Pass generated drafts to `draft_and_verify` verification via `LLRP_DRAFT_FILE` (temp file cleaned up after verification), and preserve the zero-config `TrigramEmbedder` fallback and atomic snapshot consistency during config hot-reload (`internal/proxy/reload.go`).

## Context

- `internal/mcp/gateway_tools.go:54-65` runs `verify_cmd` against the unchanged workspace without exposing the generated draft.
- `internal/proxy/reload.go:45-66` builds a new cache without the `TrigramEmbedder` fallback used at startup (`internal/proxy/proxy.go:74-77`) and swaps pointers while helpers read unsynchronized fields.

## Open questions

None.

## Acceptance criteria

- [ ] `draft_and_verify` writes the generated draft to a temp file, sets `LLRP_DRAFT_FILE=<path>` in the verifier env, and cleans up the temp file afterward.
- [ ] `Reload` in `internal/proxy/reload.go` preserves `TrigramEmbedder` fallback when no external embedding provider is configured.
- [ ] Unit tests cover `LLRP_DRAFT_FILE` and reload `TrigramEmbedder` preservation, and `go test ./internal/mcp ./internal/proxy` passes.

## Steps

- [ ] Pass `LLRP_DRAFT_FILE` temp file into `verify_cmd` in `internal/mcp/gateway_tools.go` and remove it via `defer`.
- [ ] Preserve `TrigramEmbedder` fallback and atomic snapshot consistency in `internal/proxy/reload.go`.
- [ ] Add focused tests in `internal/mcp/gateway_tools_test.go` and `internal/proxy/reload_test.go` (or existing reload test file).
- [ ] Run `go test ./internal/mcp ./internal/proxy` and `go build`.

## Risks

- Temp draft files must be removed even on verification timeout/error via `defer os.Remove`.

## Out of scope

- Auto-applying generated drafts directly onto user source files.

## Notes

Milestone 36.3 (`docs/ROADMAP.md`). Clears P1 `draft_and_verify` and reload/trigram findings.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
