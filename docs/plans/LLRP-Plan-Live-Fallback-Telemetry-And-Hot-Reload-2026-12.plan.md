---
title: Plan - Feature: Live Fallback Telemetry And Hot Reload
ticket: local://LLRP:LLRP-Plan-Live-Fallback-Telemetry-And-Hot-Reload-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Live-Fallback-Telemetry-And-Hot-Reload-2026-12
agent: Gemini
branch: feat/m17-1-fallback-hot-reload
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: research-dae51fab
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: f5839005a9fc919d8886a51a92b82cd88df5ac3e10065c1afa590e2bd52e14e1
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/53
---
# Live Fallback Telemetry And Hot Reload

## Summary

Implement M17.1: wire live `GetFallbackRate` from SQLite into `ApplyAdaptiveCanary` (replacing the M16.2 literal `0` placeholder) and add atomic config hot-reload (`POST /admin/reload`, `POST /admin/adaptive/rollback`, and a zero-dependency `os.Stat` file watcher) without restarting `llm-router.exe`.

## Context

- `internal/proxy/openai.go:181` currently passes literal `0` for `fallbackRate` to `ApplyAdaptiveCanary`.
- `internal/storage/sqlite.go` already tracks `fallback_used` in `requests_log`.
- `internal/proxy/proxy.go` holds `cfg`, `engine`, `cache`, `geminiFree`, and `guard` on `Server`.

## Open questions

None

## Acceptance criteria

- [x] AC1: `Store.GetFallbackRate(ctx, sinceUTC)` returns accurate fallback rate from `requests_log` and is wired into `ApplyAdaptiveCanary`. verified: TestGetFallbackRate + openai.go wiring passed
- [x] AC2: `Server.ReloadConfig`, `POST /admin/reload`, `POST /admin/adaptive/rollback`, and `StartConfigWatcher` atomically swap config on valid YAML, reject invalid YAML while preserving the previous config, and enforce loopback-only `POST`. verified: TestReloadConfigAndAdminEndpoints + TestStartConfigWatcher passed
- [x] AC3: `go test -v ./...` and `go build` pass, and `ROADMAP.md` M17.1 is checked off. verified: go test -v ./... and go build passed; ROADMAP.md M17.1 checked

## Steps

- [x] Add `GetFallbackRate` to `internal/storage/sqlite.go` and `TestGetFallbackRate` to `internal/storage/sqlite_test.go` (AC1)
- [x] Wire `GetFallbackRate` into `internal/proxy/openai.go` (AC1)
- [x] Add `internal/proxy/reload.go`, update `internal/proxy/proxy.go` and `cmd/router/main.go` for atomic hot-reload, loopback admin endpoints, and file watcher (AC2)
- [x] Add `internal/proxy/reload_test.go`, run `go test -v ./...` and `go build`, and check off M17.1 in `ROADMAP.md` (AC3)

## Risks

- Concurrent requests reading `s.cfg` / `s.engine` / `s.cache` during reload could race if not guarded by `s.mu`; mitigated by `sync.RWMutex` and building new components before acquiring `s.mu.Lock()`.
- Invalid config edits could break a running proxy; mitigated by validating/loading before swap and keeping the previous valid config on error.

## Out of scope

- Embedded Web UI dashboard (M17.2) and OTel OTLP exporter (M17.3).

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 11:28 UTC, Gemini (review: warn): reloadMu, adaptiveRollback atomic.Bool, GetFallbackRate, and loopback-only admin endpoints verified; concurrent in-flight request snapshotting deferred. [reviewer: research-dae51fab]
