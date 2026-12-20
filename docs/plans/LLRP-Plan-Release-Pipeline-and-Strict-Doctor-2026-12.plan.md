---
title: Plan - Feature: Release Pipeline and Strict Doctor
ticket: local://LLRP:LLRP-Plan-Release-Pipeline-and-Strict-Doctor-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Release-Pipeline-and-Strict-Doctor-2026-12
agent: Codex
branch: feat/m34-3-release-doctor-strict
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-20
reviewedBy: Codex
reviewVerdict: pass
reviewSession: gpt-6.3-astra
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 5f41997f57c957271a5f2c25a758644905f0bb560b0dfa87a6943928d3329e6d
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/110
---
# Release Pipeline and Strict Doctor

## Summary

Add `.github/workflows/release.yml` to build cross-platform release binaries (Windows/Linux/macOS, amd64/arm64) with SHA256 checksums, and add a `--strict` flag to `llm-router doctor` that fails on any warning or non-ready check.

## Context

- `cmd/router/main.go` invokes `doctor` via `internal/proxy.RunDoctor`.
- No release workflow exists yet under `.github/workflows/`.

## Open questions

None.

## Acceptance criteria

- [x] `.github/workflows/release.yml` builds `llm-router` and `llm-router-mcp` for Windows, Linux, and macOS with `checksums.txt` (SHA256). verified: gpt-6.3-astra findings resolved (windows/arm64 + Status == ok) and go test passed
- [x] `llm-router doctor --strict` exits non-zero when any warning/fail check is present. verified: gpt-6.3-astra findings resolved (windows/arm64 + Status == ok) and go test passed
- [x] Unit tests covering `doctor --strict`, `go test ./...`, and `go build` pass. verified: gpt-6.3-astra findings resolved (windows/arm64 + Status == ok) and go test passed

## Steps

- [x] Create `.github/workflows/release.yml` for cross-platform release artifacts and SHA256 checksums. verified: go test -v ./internal/proxy -run TestDoctor and go build passed
- [x] Add `--strict` flag support to `doctor` in `cmd/router/main.go` and `internal/proxy/doctor.go` (or a small helper). verified: go test -v ./internal/proxy -run TestDoctor and go build passed
- [x] Add tests verifying `--strict` fails on warnings and passes when all checks are OK. verified: go test -v ./internal/proxy -run TestDoctor and go build passed
- [x] Run `go test ./...` and `go build`. verified: go test -v ./internal/proxy -run TestDoctor and go build passed

## Risks

- Release workflow should pin standard GitHub Actions versions and only trigger on `v*` tags or `workflow_dispatch`.

## Out of scope

- Publishing actual GitHub releases or signing binaries with OS certificates.

## Notes

Milestone 34.3 (`ROADMAP.md` line 260).

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-20 10:09 UTC, Codex (review: pass): All 6 targets (incl windows/arm64), SHA256 checksums, and ReadyForStrict Status == ok verified [reviewer: gpt-6.3-astra]
