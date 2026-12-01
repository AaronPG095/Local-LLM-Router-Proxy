---
title: Plan - Feature: Windows-Startup-Script
ticket: local://LLRP:LLRP-Plan-Windows-Startup-Script-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Windows-Startup-Script-2026-12
agent: Gemini
branch: feat/windows-startup-script
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: 07f9ca96-6c1f-4024-a9e5-ef4a474c28bc
baseBranch: main
reviewFingerprint: 6f2e453de2755acca2968e35cce8f5a37a0240e018cf2f6bc24d47b525d29c77
---
# Windows-Startup-Script

## Summary

Add `scripts/install-startup.ps1` to register/unregister a non-admin Windows User-logon Scheduled Task that runs `scripts/start-proxy.ps1` hidden, and document it in `README.md`, `docs/WORKFLOW_INTEGRATION.md`, and `ROADMAP.md`.

## Context

- `scripts/start-proxy.ps1` already starts `bin/llm-router.exe` detached and waits for `/healthz`.
- Standalone terminals (`codex`, `claude`, `gemini` via PowerShell profile `*_BASE_URL`) expect `127.0.0.1:8787` to be listening even before Antigravity MCP auto-starts it.

## Open questions

None

## Acceptance criteria

- [x] AC1: `scripts/install-startup.ps1` supports `-Uninstall` and `-TaskName` (default `LocalLLMRouterProxy`), registers a CurrentUser `-AtLogOn` `RunLevel Limited` Scheduled Task invoking `scripts/start-proxy.ps1` hidden, and passes PowerShell AST syntax parsing. verified: scripts/install-startup.ps1 supports -Uninstall and -TaskName, uses RunLevel Limited AtLogOn, and passes PowerShell AST parse
- [x] AC2: `README.md`, `docs/WORKFLOW_INTEGRATION.md`, and `ROADMAP.md` (M8.3 checked) are updated, and `go test ./...` passes. verified: README.md, docs/WORKFLOW_INTEGRATION.md, and ROADMAP.md M8.3 updated; go test ./... passed

## Steps

- [x] Create `scripts/install-startup.ps1` and verify PowerShell syntax parse (AC1)
- [x] Document `scripts/install-startup.ps1` in `README.md` and `docs/WORKFLOW_INTEGRATION.md`, check off M8.3 in `ROADMAP.md`, and run `go test ./...` (AC2)

## Risks

- Requiring admin privileges: mitigated by using `RunLevel Limited` and `-AtLogOn -User $env:USERNAME`.

## Out of scope

- Running `install-startup.ps1` automatically during `go build`.

## Notes

User approval: "Confirmed. Implement milestone 8."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 19:16 UTC, Gemini (review: pass): Independent review passed: install-startup.ps1, docs, and ROADMAP.md M8.3 verified. [reviewer: 07f9ca96-6c1f-4024-a9e5-ef4a474c28bc]
