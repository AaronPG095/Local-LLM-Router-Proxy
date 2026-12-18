---
id: LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12
title: Plan - Feature: Persistent Control-Plane State and Config Diff
status: planned
created: 2026-12-18
ticket: local://LLRP:LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12
devTicketKey: LLRP:LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12
agent: Codex
---

# LLRP-Plan-Persistent-Control-Plane-And-Config-Diff-2026-12

## Summary
Persist `/admin/provider/toggle` overrides in SQLite (`control_overrides` table) across restarts and expose `GET /admin/config/diff` in `internal/proxy/control_plane.go`.

## Context
- `ROADMAP.md` M30.1 requires persisting `/admin/provider/toggle` overrides across restarts (SQLite `control_overrides`) and exposing `GET /admin/config/diff`.

## Acceptance criteria
- [ ] AC1: `internal/storage/` migrates `control_overrides(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_at_utc INTEGER NOT NULL)` and provides `SetControlOverride`, `ListControlOverrides`.
- [ ] AC2: `POST /admin/provider/toggle` persists `provider:<name>:enabled` in `s.store`, `NewServer` applies stored overrides on startup, and `GET /admin/config/diff` (loopback-only) returns active overrides JSON.
- [ ] AC3: Unit tests verify override persistence across `NewServer` restart and `GET /admin/config/diff`, `go test ./internal/storage ./internal/proxy` and `go build` pass, and `ROADMAP.md` M30.1 is checked off.

## Steps
- [ ] Add `control_overrides` migration + CRUD in `internal/storage/`.
- [ ] Wire persistence + `GET /admin/config/diff` in `internal/proxy/control_plane.go` and `proxy.go`.
- [ ] Add unit tests in `internal/proxy/control_plane_test.go`.
- [ ] Run `go test ./internal/storage ./internal/proxy` and `go build`.
- [ ] Check off M30.1 in `ROADMAP.md`.

## Risks
- Nil `s.store` in minimal unit tests; guard all `s.store` calls with `if s.store != nil`.

## Out of scope
- Persisting arbitrary YAML edits outside `control_overrides`.
