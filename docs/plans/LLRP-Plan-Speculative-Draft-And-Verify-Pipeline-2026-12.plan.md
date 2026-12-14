---
id: LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12
title: Plan - Feature: Speculative Draft-and-Verify Pipeline
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12
devTicketKey: LLRP:LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12
agent: Codex
---

# LLRP-Plan-Speculative-Draft-And-Verify-Pipeline-2026-12

## Summary
Add a speculative draft-and-verify pipeline (`RunDraftAndVerify` in `cmd/router/draft_verify.go`) that drafts code/tests on `router/free`, verifies with `go test` (or a verifier callback), and reports whether escalation to Codex/Frontier is needed.

## Context
- `ROADMAP.md` M27.2 requires drafting `*_test.go` skeletons and boilerplate on `router/free` and only escalating to Codex/Frontier on compile or test failure.

## Acceptance criteria
- [ ] AC1: `cmd/router/draft_verify.go` implements `RunDraftAndVerify(ctx, baseURL, client, task, prompt, verifyFn)` which calls `router/free`, runs `verifyFn(draft)` (e.g., `go test`), and returns `(draft, escalated bool, err)`.
- [ ] AC2: If `verifyFn(draft)` returns nil, `escalated` is `false` (zero paid tokens used); if `verifyFn(draft)` fails, `escalated` is `true` with the verification error.
- [ ] AC3: Unit tests with `httptest.NewServer` verify both pass (`escalated=false`) and fail (`escalated=true`) paths, `go test ./...` and `go build` pass, and `ROADMAP.md` M27.2 is checked off.

## Steps
- [ ] Create `cmd/router/draft_verify.go` and `cmd/router/draft_verify_test.go`.
- [ ] Run `go test ./cmd/router` and `go build`.
- [ ] Check off M27.2 in `ROADMAP.md`.

## Risks
- Draft output may contain markdown code fences; strip optional ` ```go ` fences before verification if needed.

## Out of scope
- Automatic git commits of unverified drafts.
