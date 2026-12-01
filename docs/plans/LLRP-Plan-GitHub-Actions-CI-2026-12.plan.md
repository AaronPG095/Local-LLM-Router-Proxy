---
title: Plan - Feature: GitHub-Actions-CI
ticket: local://LLRP:LLRP-Plan-GitHub-Actions-CI-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-GitHub-Actions-CI-2026-12
agent: Gemini
branch: ci/github-actions-go
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 5618514c-ddf6-4de2-970d-fb73d8f28532
baseBranch: main
reviewFingerprint: 3e6c216c82244aee352d61b6521eb98c7c442f9792aae002f5c9dfc1ff853fe9
---
# GitHub-Actions-CI

## Summary

Add a lightweight public-repo GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `go vet ./...`, `go test ./...`, and `go build` on `ubuntu-latest` with Go module caching, `paths-ignore` for docs-only PRs, and `concurrency` cancel-in-progress, and check off M8.4 in `ROADMAP.md`.

## Context

- `Local-LLM-Router-Proxy` is a public GitHub repo (unlimited free GitHub Actions minutes).
- Keeping CI to a single cached `ubuntu-latest` job with `paths-ignore: ['docs/**', '*.md']` keeps PR checks fast (~30s).

## Open questions

None

## Acceptance criteria

- [x] AC1: `.github/workflows/ci.yml` runs `go vet ./...`, `go test ./...`, `go build ./cmd/router`, and `go build ./cmd/router-mcp` on `ubuntu-latest` with `go-version-file: go.mod`, `cache: true`, `paths-ignore`, and `concurrency`. verified: .github/workflows/ci.yml created with ubuntu-latest, go-version-file, cache, paths-ignore, concurrency, vet, test, and build
- [x] AC2: `ROADMAP.md` M8.4 is checked off, and `go vet ./...` + `go test ./...` pass locally. verified: ROADMAP.md M8.4 checked off; go vet ./... and go test ./... pass

## Steps

- [x] Create `.github/workflows/ci.yml` (AC1)
- [x] Check off M8.4 in `ROADMAP.md` and run `go vet ./...` + `go test ./...` (AC2)

## Risks

- Docs-only PRs skipping CI: intentional via `paths-ignore: ['docs/**', '*.md']` so doc updates don't wait on Go builds.

## Out of scope

- Multi-OS release matrix builds.

## Notes

User approval: "Confirmed. Implement milestone 8."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 19:17 UTC, Gemini (review: pass): Independent review passed: ci.yml and ROADMAP.md M8.4 verified. [reviewer: 5618514c-ddf6-4de2-970d-fb73d8f28532]
