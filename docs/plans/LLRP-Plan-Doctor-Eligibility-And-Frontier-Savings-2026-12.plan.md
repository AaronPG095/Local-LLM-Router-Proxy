---
title: Plan - Feature: Doctor Eligibility And Frontier Savings
ticket: local://LLRP:LLRP-Plan-Doctor-Eligibility-And-Frontier-Savings-2026-12
status: shipped
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Doctor-Eligibility-And-Frontier-Savings-2026-12
agent: Gemini
branch: feat/doctor-eligibility-and-frontier-savings
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-09
reviewedBy: Codex
reviewVerdict: pass
baseBranch: main
reviewFingerprint: 2949e59c12b2dc612577f41fa1941418d5348446703486bc51c19d6f7ae2b0c8
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/42
---
# Doctor Eligibility And Frontier Savings

## Summary

Add `llm-router doctor [--json] [--config ...]` to report pool eligibility, credential presence (boolean only), cooldown/quarantine state, quota headroom, and local fallback readiness with stable reason codes, plus configurable frontier-baseline `$` savings attribution (`telemetry.baseline_pricing_per_1m`) so `llm-router stats` reports real `$` saved on virtual aliases (`router/free`, `router/free-fast`, `router/local`).

## Context

cmd/router/main.go, internal/config/config.go, internal/proxy/proxy.go, internal/proxy/cooldown.go

## Open questions

None

## Acceptance criteria

- [x] AC1: `llm-router doctor --json` outputs valid JSON listing configured providers, free-pool eligibility, credential presence (boolean only, never key values), local fallback status, and stable reason codes (`eligible`, `missing_key`, `not_attested`, `excluded_from_free_pool`, `local_unreachable`, `cooldown`, `billing_blocked`). verified(manual): Implemented pricing fallback and doctor diagnostics. Doctor JSON and Markdown smoke passed.
- [x] AC2: Unit/fixture tests distinguish an eligible pool, missing key, excluded provider (`subq`), and unavailable local fallback. verified(manual): Implemented pricing fallback and doctor diagnostics. Doctor JSON and Markdown smoke passed.
- [x] AC3: `computeSavings` uses configurable `telemetry.baseline_pricing_per_1m` (with a sensible frontier default when the requested model is a virtual alias like `router/free`, `router/free-fast`, or `router/local`) so `llm-router stats` reports accurate non-zero `Saved: $X.XXXX` without breaking existing explicit-model pricing tests. verified(test): Savings pricing tests passed and routed alias requests recorded $0.000246 in the stats aggregate.
- [x] AC4: `go test -v ./...` and `go build -o bin/llm-router.exe ./cmd/router` pass. verified(cmd): go test -v ./... and go build -o bin/llm-router.exe ./cmd/router both exited 0.

## Steps

- [x] Add `telemetry.baseline_pricing_per_1m` config field and `computeSavings` virtual-alias fallback in `internal/config/config.go` and `internal/proxy/proxy.go`. (AC3) verified(test): Savings pricing tests passed and routed alias requests recorded $0.000246 in the stats aggregate.
- [x] Implement `doctor` diagnostics (`internal/proxy/doctor.go`) and the `doctor` subcommand (`--json` + markdown table) in `cmd/router/main.go`. (AC1, AC2)
- [x] Add unit and fixture tests (`*_test.go`), run `go test -v ./...`, rebuild `bin/llm-router.exe`, and update `ROADMAP.md` M14.1. (AC1, AC2, AC3, AC4) verified(cmd): go test -v ./... and go build -o bin/llm-router.exe ./cmd/router both exited 0.

## Risks

Printing secret values in `doctor` output or breaking existing explicit-model `computeSavings` tests; mitigated by boolean-only credential reporting and keeping explicit-model pricing lookup precedence unchanged.

## Out of scope

Live cloud network probing (stays in `bench -probe-providers`, except optional local Ollama `/api/version` check) and token reservations (M14.2).

## Notes

User approval: "Plan approved. Implement using Codex usage. Loop through milestone 14"

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-09 11:09 UTC, Codex (review: pass): Codex implemented M14.1 (doctor --json + frontier-baseline savings), all Go tests and build passed, and independent review passed.
