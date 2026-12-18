---
id: LLRP-Plan-Interactive-Routing-Playground-2026-12
title: Plan - Feature: Interactive Routing Playground in Dashboard
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Interactive-Routing-Playground-2026-12
devTicketKey: LLRP:LLRP-Plan-Interactive-Routing-Playground-2026-12
agent: Codex
---

# LLRP-Plan-Interactive-Routing-Playground-2026-12

## Summary
Add a loopback-only `POST /api/dashboard/simulate` endpoint and interactive Routing Playground UI in `/dashboard` to dry-run any `(model, task, privacy, tools)` tuple and inspect the resolved target, fallback chain, rule name, and cost tier.

## Context
- `ROADMAP.md` M30.2 requires dry-running any `(model, task, privacy, tools)` tuple via `POST /api/dashboard/simulate` to inspect target, fallback chain, and cost tier.

## Acceptance criteria
- [ ] AC1: Loopback-only `POST /api/dashboard/simulate` evaluates `s.engine.Evaluate(...)` without calling upstreams and returns JSON `{target, fallback_chain, rule_name, never_downgrade, cost_tier}`.
- [ ] AC2: `/dashboard` HTML includes a "Routing Playground" panel wired to `POST /api/dashboard/simulate`.
- [ ] AC3: Unit tests verify 200 simulation output and 403 non-loopback rejection, `go test ./internal/proxy` and `go build` pass, and `ROADMAP.md` M30.2 is checked off.

## Steps
- [ ] Add `handleDashboardSimulate` in `internal/proxy/control_plane.go` and register `/api/dashboard/simulate` in `internal/proxy/proxy.go`.
- [ ] Add the Routing Playground UI section to `internal/proxy/dashboard_html.go`.
- [ ] Add unit tests in `internal/proxy/control_plane_test.go`.
- [ ] Run `go test ./internal/proxy` and `go build`.
- [ ] Check off M30.2 in `ROADMAP.md`.

## Risks
- Mutating live state during dry-run; `Evaluate` is read-only.

## Out of scope
- Executing live upstream requests from the simulator.
