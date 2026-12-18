---
id: LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12
title: Plan - Feature: Persistent Control-Plane State and Config Diff
status: shipped
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12
devTicketKey: LLRP:LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12
agent: Codex
branch: feat/m30-1-persistent-control-plane
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-18
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 4fb72e3ff06b44305938beb345d4aaf5d67a2a86074db6d53ecebb061cdd4b40
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/96
---

# LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12

## Summary
Persist `/admin/provider/toggle` overrides in SQLite (`control_overrides` table) across restarts and expose `GET /admin/config/diff` in `internal/proxy/control_plane.go`.

## Context
- `ROADMAP.md` M30.1 requires persisting `/admin/provider/toggle` overrides across restarts (SQLite `control_overrides`) and exposing `GET /admin/config/diff`.

## Acceptance criteria
- [x] AC1: `internal/storage/` migrates `control_overrides(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_at_utc INTEGER NOT NULL)` and provides `SetControlOverride`, `ListControlOverrides`. verified: go test ./internal/storage ./internal/proxy
- [x] AC2: `POST /admin/provider/toggle` persists `provider:<name>:enabled` in `s.store`, `NewServer` applies stored overrides on startup, and `GET /admin/config/diff` (loopback-only) returns active overrides JSON. verified: go test ./internal/storage ./internal/proxy
- [x] AC3: Unit tests verify override persistence across `NewServer` restart and `GET /admin/config/diff`, `go test ./internal/storage ./internal/proxy` and `go build` pass, and `ROADMAP.md` M30.1 is checked off. verified: go test ./internal/storage ./internal/proxy

## Steps
- [x] Add `control_overrides` migration + CRUD in `internal/storage/`. verified: go test ./internal/storage ./internal/proxy
- [x] Wire persistence + `GET /admin/config/diff` in `internal/proxy/control_plane.go` and `proxy.go`. verified: go test ./internal/storage ./internal/proxy
- [x] Add unit tests in `internal/proxy/control_plane_test.go`. verified: go test ./internal/storage ./internal/proxy
- [x] Run `go test ./internal/storage ./internal/proxy` and `go build`. verified: go test ./internal/storage ./internal/proxy
- [x] Check off M30.1 in `ROADMAP.md`. verified: go test ./internal/storage ./internal/proxy

## Risks
- Nil `s.store` in minimal unit tests; guard all `s.store` calls with `if s.store != nil`.

## Out of scope
- Persisting arbitrary YAML edits outside `control_overrides`.

## Progress log

- 2026-12-18 10:08 UTC, Codex (review: pass): Pass: control_overrides persistence under s.mu.Lock(), NewServer restore, and loopback-only GET /admin/config/diff verified by go test ./internal/storage ./internal/proxy. [reviewer: gpt-6.3-astra]
