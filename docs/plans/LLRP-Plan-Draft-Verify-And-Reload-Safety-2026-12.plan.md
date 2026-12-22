---
title: Plan - Feature: Draft Verify And Reload Safety
ticket: local://LLRP:LLRP-Plan-Draft-Verify-And-Reload-Safety-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Draft-Verify-And-Reload-Safety-2026-12
agent: Codex
branch: feat/m36-3-draft-verify-reload-safety
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-22
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: d5d86368be45a0677c3097e7e8cd96198e2deed4efd65c4dc65d9e07ddc6d91f
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/118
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

- [x] `draft_and_verify` writes the generated draft to a temp file, sets `LLRP_DRAFT_FILE=<path>` in the verifier env, and cleans up the temp file afterward. verified: gpt-6.3-astra PASS and tests passed
- [x] `Reload` in `internal/proxy/reload.go` preserves `TrigramEmbedder` fallback when no external embedding provider is configured. verified: gpt-6.3-astra PASS and tests passed
- [x] Unit tests cover `LLRP_DRAFT_FILE` and reload `TrigramEmbedder` preservation, and `go test ./internal/mcp ./internal/proxy` passes. verified: gpt-6.3-astra PASS and tests passed

## Steps

- [x] Pass `LLRP_DRAFT_FILE` temp file into `verify_cmd` in `internal/mcp/gateway_tools.go` and remove it via `defer`. verified: go test ./internal/mcp ./internal/proxy passed
- [x] Preserve `TrigramEmbedder` fallback and atomic snapshot consistency in `internal/proxy/reload.go`. verified: go test ./internal/mcp ./internal/proxy passed
- [x] Add focused tests in `internal/mcp/gateway_tools_test.go` and `internal/proxy/reload_test.go` (or existing reload test file). verified: go test ./internal/mcp ./internal/proxy passed
- [x] Run `go test ./internal/mcp ./internal/proxy` and `go build`. verified: go test ./internal/mcp ./internal/proxy passed

## Risks

- Temp draft files must be removed even on verification timeout/error via `defer os.Remove`.

## Out of scope

- Auto-applying generated drafts directly onto user source files.

## Notes

Milestone 36.3 (`docs/ROADMAP.md`). Clears P1 `draft_and_verify` and reload/trigram findings.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-22 17:38 UTC, Codex (review: pass): LLRP_DRAFT_FILE cleanup, shared cacheEmbedder TrigramEmbedder reload preservation, and 350L limits verified [reviewer: gpt-6.3-astra]
