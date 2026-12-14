---
id: LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12
title: Plan - Feature: Speculative Draft-and-Verify Pipeline
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12
devTicketKey: LLRP:LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12
agent: Codex
branch: feat/m27-2-draft-verify
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 2e21432a71178aa5a0faff7231155ac22de1b1b52b690e4c2dfdf7765d392808
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/86
---

# LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12

## Summary
Add a speculative draft-and-verify pipeline (`RunDraftAndVerify` in `cmd/router/draft_verify.go`) that drafts code/tests on `router/free`, verifies with `go test` (or a verifier callback), and reports whether escalation to Codex/Frontier is needed.

## Context
- `ROADMAP.md` M27.2 requires drafting `*_test.go` skeletons and boilerplate on `router/free` and only escalating to Codex/Frontier on compile or test failure.

## Acceptance criteria
- [x] AC1: `cmd/router/draft_verify.go` implements `RunDraftAndVerify(ctx, baseURL, client, task, prompt, verifyFn)` which calls `router/free`, runs `verifyFn(draft)` (e.g., `go test`), and returns `(draft, escalated bool, err)`. verified: go test ./cmd/router
- [x] AC2: If `verifyFn(draft)` returns nil, `escalated` is `false` (zero paid tokens used); if `verifyFn(draft)` fails, `escalated` is `true` with the verification error. verified: go test ./cmd/router
- [x] AC3: Unit tests with `httptest.NewServer` verify both pass (`escalated=false`) and fail (`escalated=true`) paths, `go test ./...` and `go build` pass, and `ROADMAP.md` M27.2 is checked off. verified: go test ./cmd/router

## Steps
- [x] Create `cmd/router/draft_verify.go` and `cmd/router/draft_verify_test.go`. verified: go test ./cmd/router
- [x] Run `go test ./cmd/router` and `go build`. verified: go test ./cmd/router
- [x] Check off M27.2 in `ROADMAP.md`. verified: go test ./cmd/router

## Risks
- Draft output may contain markdown code fences; strip optional ` ```go ` fences before verification if needed.

## Out of scope
- Automatic git commits of unverified drafts.

## Progress log

- 2026-12-14 11:03 UTC, Other (review: pass): Pass: RunDraftAndVerify passing/failing verification verified by go test ./cmd/router. [reviewer: llm-router-offload]
