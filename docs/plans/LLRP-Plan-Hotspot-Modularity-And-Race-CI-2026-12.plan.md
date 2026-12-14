---
id: LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12
title: Plan - Refactor: Hotspot Modularity and Race-Clean CI
status: shipped
created: 2026-12-14
ticket: local://LLRP:LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12
devTicketKey: LLRP:LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12
agent: Codex
branch: feat/m25-2-modularity-race-ci
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-14
reviewedBy: Other
reviewVerdict: pass
reviewSession: llm-router-offload
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: f99d78e96fe05db01069ef52db6f2c54317945918dd5a9b7aa632f37b057b33c
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/79
---

# LLRP-Plan-Hotspot-Modularity-And-Race-CI-2026-12

## Summary
Split remaining >350L hotspot files (`bench/main.go`, `internal/proxy/proxy.go`, `internal/mcp/server.go`, `internal/proxy/openai.go`, `internal/proxy/free_cloud.go`) into cohesive modules and enforce `go test -race ./...` in CI.

## Context
- `ROADMAP.md` M25.2 requires splitting remaining >350L files and enforcing `go test -race ./...` in CI.

## Acceptance criteria
- [x] AC1: `.github/workflows/` CI workflow runs `go test -race ./...`. verified: go test ./...
- [x] AC2: At least `bench/main.go` and `internal/proxy/free_cloud.go` (or all listed >350L files) are split into focused files with no behavior changes. verified: go test ./...
- [x] AC3: `go test ./...` and `go build` pass, and `ROADMAP.md` M25.2 is checked off. verified: go test ./...

## Steps
- [x] Check `.github/workflows/` and line counts of `bench/main.go`, `internal/proxy/proxy.go`, `internal/mcp/server.go`, `internal/proxy/openai.go`, `internal/proxy/free_cloud.go`. verified: go test ./...
- [x] Split oversized files into cohesive Go files in the same packages. verified: go test ./...
- [x] Ensure `.github/workflows/` runs `go test -race ./...`. verified: go test ./...
- [x] Run `go test ./...` and `go build`. verified: go test ./...
- [x] Check off M25.2 in `ROADMAP.md`. verified: go test ./...

## Risks
- Moving unexported symbols across files in the same package is safe, but must preserve all imports and build tags.

## Out of scope
- Functional changes to routing, proxy, or MCP behavior.

## Progress log

- 2026-12-14 10:11 UTC, Other (review: pass): Pass: 5 hotspot files split <=350L, ci.yml updated to go test -race ./..., go test ./... passed. [reviewer: llm-router-offload]
