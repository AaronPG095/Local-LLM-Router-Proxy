---
id: LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12
title: Plan - Refactor: Hotspot Modularity and Race-Clean CI
status: planned
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12
devTicketKey: LLRP:LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12
agent: Codex
---

# LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12

## Summary
Split remaining >350L hotspot files (`bench/main.go`, `internal/proxy/proxy.go`, `internal/mcp/server.go`, `internal/proxy/openai.go`, `internal/proxy/free_cloud.go`) into cohesive modules and enforce `go test -race ./...` in CI.

## Context
- `ROADMAP.md` M25.2 requires splitting remaining >350L files and enforcing `go test -race ./...` in CI.

## Acceptance criteria
- [ ] AC1: `.github/workflows/` CI workflow runs `go test -race ./...`.
- [ ] AC2: At least `bench/main.go` and `internal/proxy/free_cloud.go` (or all listed >350L files) are split into focused files with no behavior changes.
- [ ] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M25.2 is checked off.

## Steps
- [ ] Check `.github/workflows/` and line counts of `bench/main.go`, `internal/proxy/proxy.go`, `internal/mcp/server.go`, `internal/proxy/openai.go`, `internal/proxy/free_cloud.go`.
- [ ] Split oversized files into cohesive Go files in the same packages.
- [ ] Ensure `.github/workflows/` runs `go test -race ./...`.
- [ ] Run `go test ./...` and `go build`.
- [ ] Check off M25.2 in `ROADMAP.md`.

## Risks
- Moving unexported symbols across files in the same package is safe, but must preserve all imports and build tags.

## Out of scope
- Functional changes to routing, proxy, or MCP behavior.
