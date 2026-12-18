---
id: LLRP-Plan-Interactive-Routing-Playground-2026-12
title: Plan - Feature: Interactive Routing Playground in Dashboard
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Interactive-Routing-Playground-2026-12
devTicketKey: LLRP:LLRP-Plan-Interactive-Routing-Playground-2026-12
agent: Codex
branch: feat/m30-2-routing-playground
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 3e5978203cc88597cca74c4eb958cce243da955786117b435addf7a90db6ba41
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/97
---

# LLRP-Plan-Interactive-Routing-Playground-2026-12

## Summary
Add a loopback-only `POST /api/dashboard/simulate` endpoint and interactive Routing Playground UI in `/dashboard` to dry-run any `(model, task, privacy, tools)` tuple and inspect the resolved target, fallback chain, rule name, and cost tier.

## Context
- `ROADMAP.md` M30.2 requires dry-running any `(model, task, privacy, tools)` tuple via `POST /api/dashboard/simulate` to inspect target, fallback chain, and cost tier.

## Acceptance criteria
- [x] AC1: Loopback-only `POST /api/dashboard/simulate` evaluates `s.engine.Evaluate(...)` without calling upstreams and returns JSON `{target, fallback_chain, rule_name, never_downgrade, cost_tier}`. verified: go test ./internal/proxy
- [x] AC2: `/dashboard` HTML includes a "Routing Playground" panel wired to `POST /api/dashboard/simulate`. verified: go test ./internal/proxy
- [x] AC3: Unit tests verify 200 simulation output and 403 non-loopback rejection, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M30.2 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Add `handleDashboardSimulate` in `internal/proxy/control_plane.go` and register `/api/dashboard/simulate` in `internal/proxy/proxy.go`. verified: go test ./internal/proxy
- [x] Add the Routing Playground UI section to `internal/proxy/dashboard_html.go`. verified: go test ./internal/proxy
- [x] Add unit tests in `internal/proxy/control_plane_test.go`. verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`. verified: go test ./internal/proxy
- [x] Check off M30.2 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Mutating live state during dry-run; `Evaluate` is read-only.

## Out of scope
- Executing live upstream requests from the simulator.

## Progress log

- 2026-12-18 10:17 UTC, Codex (review: pass): Pass: handleDashboardSimulate (including fail-closed blocked tier), Routing Playground UI, and TestDashboardSimulate verified by go test ./internal/proxy. [reviewer: gpt-6.3-astra]
