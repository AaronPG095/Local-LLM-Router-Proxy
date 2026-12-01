---
title: Plan - Feature: Provider-Onboarding-Wizard
ticket: local://LLRP:LLRP-Plan-Provider-Onboarding-Wizard-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Provider-Onboarding-Wizard-2026-12
agent: Gemini
---
# Provider-Onboarding-Wizard

## Summary

Add `-KeyName` support to `scripts/setup-credentials.ps1`, create `scripts/add-provider.ps1` (1-command onboarding wizard with `https://` validation, DPAPI storage, `/models` discovery, and `200 OK` / `402` check), write `docs/PROVIDER_ONBOARDING_PLAYBOOK.md` (linked from `README.md`), and check off M10.3 in `ROADMAP.md`.

## Context

- Currently `scripts/setup-credentials.ps1` has a hardcoded `$names` list, requiring a code edit for each new provider.
- Adding `-KeyName` + `scripts/add-provider.ps1` + `docs/PROVIDER_ONBOARDING_PLAYBOOK.md` captures all lessons learned from onboarding Groq, NVIDIA NIM, Cloudflare, Cohere, Gemini, and SambaNova.

## Open questions

None

## Acceptance criteria

- [ ] AC1: `scripts/setup-credentials.ps1` supports `-KeyName <ENV_NAME>` and `TestWindowsCredentialSetupAndRotation` verifies `-KeyName CUSTOM_FREE_API_KEY`.
- [ ] AC2: `scripts/add-provider.ps1` passes PowerShell AST syntax parsing and validates `https://`, saves via `setup-credentials.ps1 -KeyName`, probes `/models` + chat completion, and prints/applies YAML.
- [ ] AC3: `docs/PROVIDER_ONBOARDING_PLAYBOOK.md` is created and linked from `README.md`, `ROADMAP.md` M10.3 is checked off, and `go vet ./...` + `go test ./...` pass.

## Steps

- [ ] Add `-KeyName` to `scripts/setup-credentials.ps1` and test in `internal/config/credentials_windows_test.go` (AC1)
- [ ] Create `scripts/add-provider.ps1` and verify PowerShell AST syntax parse (AC2)
- [ ] Create `docs/PROVIDER_ONBOARDING_PLAYBOOK.md`, link in `README.md`, check off M10.3 in `ROADMAP.md`, and run `go vet ./...` + `go test ./...` (AC3)

## Risks

- PowerShell syntax or DPAPI lock contention: mitigated by AST parse verification and existing `credentials.json.lock` handling.

## Out of scope

- Interactive GUI installer.

## Notes

User approval: "Update the ROADMAP.md and then implement."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
