---
id: LLRP-Plan-Interactive-Control-Plane-2026-12
title: Plan - Feature: Interactive Control Plane in Dashboard
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Interactive-Control-Plane-2026-12
devTicketKey: LLRP:LLRP-Plan-Interactive-Control-Plane-2026-12
agent: Codex
---

# LLRP-Plan-Interactive-Control-Plane-2026-12

## Summary
Add interactive provider/model enable/disable toggles and budget override/reset controls to `/dashboard` backed by loopback-only admin endpoints.

## Context
- `ROADMAP.md` M26.1 requires live provider/model enable/disable toggles, budget override/reset controls, and config diff preview in `/dashboard`.

## Acceptance criteria
- [ ] AC1: Loopback-only `POST /admin/provider/toggle` (or `/admin/control/provider`) toggles a provider's enabled state in live config.
- [ ] AC2: Loopback-only `POST /admin/budget/reset` resets session/project budget usage in `storage.Store`.
- [ ] AC3: `/dashboard` renders interactive controls wired to these endpoints, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.1 is checked off.

## Steps
- [ ] Inspect `internal/proxy/dashboard.go`, `internal/proxy/dashboard_html.go`, and `internal/proxy/proxy.go` for existing `/admin/` routes.
- [ ] Implement `/admin/provider/toggle` and `/admin/budget/reset` handlers with loopback-only guard.
- [ ] Add interactive controls to `/dashboard` HTML.
- [ ] Add unit tests in `internal/proxy/dashboard_test.go` (or `control_plane_test.go`).
- [ ] Run `go test ./internal/proxy` and `go build`, and check off M26.1 in `ROADMAP.md`.

## Risks
- Concurrent config mutation; guard with `s.mu.Lock()`.

## Out of scope
- Remote non-loopback admin access.
