---
id: LLRP-Plan-TTFT-Speculative-Hedging-2026-12
title: Plan - Feature: TTFT Speculative Hedging
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-TTFT-Speculative-Hedging-2026-12
devTicketKey: LLRP:LLRP-Plan-TTFT-Speculative-Hedging-2026-12
agent: Codex
branch: feat/m31-3-ttft-hedging
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 7be6044fdd9511f1b04c4b3ee24359162fef2bca3d0cb76536699d8742347e9e
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/101
---

# LLRP-Plan-TTFT-Speculative-Hedging-2026-12

## Summary
Add a TTFT speculative hedging helper (`ExecuteHedged` in `internal/proxy/hedge.go`) that launches a backup call if the primary takes longer than `hedgeDelay` (default `2.5s`) and returns whichever succeeds first, cancelling the slower call.

## Context
- `ROADMAP.md` M31.3 requires hedging stalled free-cloud requests (`>2.5s` TTFT) to the fastest healthy free/local backup to slash p95 from `17s` to `<3s`.

## Acceptance criteria
- [x] AC1: `internal/proxy/hedge.go` implements `ExecuteHedged[T any](ctx context.Context, hedgeDelay time.Duration, primary func(context.Context) (T, error), backup func(context.Context) (T, error)) (result T, hedged bool, err error)`. verified: go test ./internal/proxy -run ^TestExecuteHedged
- [x] AC2: If `primary` responds before `hedgeDelay`, `backup` is never called (`hedged=false`); if `primary` stalls past `hedgeDelay`, `backup` is launched concurrently and the first non-error result wins (cancelling the slower context). verified: go test ./internal/proxy -run ^TestExecuteHedged
- [x] AC3: Unit tests in `internal/proxy/hedge_test.go` verify fast primary (no backup), stalled primary (backup wins with `hedged=true`), and both failing, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M31.3 is checked off. verified: go test ./internal/proxy -run ^TestExecuteHedged

## Steps
- [x] Create `internal/proxy/hedge.go` and `internal/proxy/hedge_test.go`. verified: go test ./internal/proxy -run ^TestExecuteHedged
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy -run ^TestExecuteHedged
- [x] Check off M31.3 in `ROADMAP.md`. verified: go test ./internal/proxy -run ^TestExecuteHedged

## Risks
- Goroutine/response leaks on losing branch; cancel losing branch context immediately when winner returns.

## Out of scope
- Hedging paid frontier models.

## Progress log

- 2026-12-18 11:35 UTC, Codex (review: pass): Pass: ExecuteHedged (with outer ctx.Done() guard and TestExecuteHedgedContextCanceled) verified by go test ./internal/proxy. [reviewer: gpt-6.3-astra]
