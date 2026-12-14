---
id: LLRP-Plan-Interactive-Control-Plane-2026-12
title: Plan - Feature: Interactive Control Plane in Dashboard
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Interactive-Control-Plane-2026-12
devTicketKey: LLRP:LLRP-Plan-Interactive-Control-Plane-2026-12
agent: Codex
branch: feat/m26-1-control-plane
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: e38118519806cc6aad196028d76e341313325da578941e8d28cf58f41d5367d1
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/81
---

# LLRP-Plan-Interactive-Control-Plane-2026-12

## Summary
Add interactive provider/model enable/disable toggles and budget override/reset controls to `/dashboard` backed by loopback-only admin endpoints.

## Context
- `ROADMAP.md` M26.1 requires live provider/model enable/disable toggles, budget override/reset controls, and config diff preview in `/dashboard`.

## Acceptance criteria
- [x] AC1: Loopback-only `POST /admin/provider/toggle` (or `/admin/control/provider`) toggles a provider's enabled state in live config. verified: go test ./internal/proxy
- [x] AC2: Loopback-only `POST /admin/budget/reset` resets session/project budget usage in `storage.Store`. verified: go test ./internal/proxy
- [x] AC3: `/dashboard` renders interactive controls wired to these endpoints, `go test ./...` and `go build` pass, and `ROADMAP.md` M26.1 is checked off. verified: go test ./internal/proxy

## Steps
- [x] Inspect `internal/proxy/dashboard.go`, `internal/proxy/dashboard_html.go`, and `internal/proxy/proxy.go` for existing `/admin/` routes. verified: go test ./internal/proxy
- [x] Implement `/admin/provider/toggle` and `/admin/budget/reset` handlers with loopback-only guard. verified: go test ./internal/proxy
- [x] Add interactive controls to `/dashboard` HTML. verified: go test ./internal/proxy
- [x] Add unit tests in `internal/proxy/dashboard_test.go` (or `control_plane_test.go`). verified: go test ./internal/proxy
- [x] Run `go test ./internal/proxy` and `go build`, and check off M26.1 in `ROADMAP.md`. verified: go test ./internal/proxy

## Risks
- Concurrent config mutation; guard with `s.mu.Lock()`.

## Out of scope
- Remote non-loopback admin access.

## Progress log

- 2026-12-14 10:40 UTC, Other (review: pass): Pass: loopback-only /admin/provider/toggle and /admin/budget/reset verified by go test ./internal/proxy. [reviewer: llm-router-offload]
