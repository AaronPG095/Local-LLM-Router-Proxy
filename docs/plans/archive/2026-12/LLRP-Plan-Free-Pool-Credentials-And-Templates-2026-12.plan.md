---
title: Plan - Feature: Free-Pool-Credentials-And-Templates
ticket: local://LLRP:LLRP-Plan-Free-Pool-Credentials-And-Templates-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Free-Pool-Credentials-And-Templates-2026-12
agent: Gemini
branch: feat/free-pool-credentials-and-templates
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-01
reviewedBy: Gemini
reviewVerdict: pass
reviewSession: bc70bdf8-21ee-4a4d-a84c-ce98861fe31f
baseBranch: main
reviewFingerprint: c540614f1feb4b16cbe1bf4ff42ae23f8d0abd2faa6056705b1a27ffffcfe703
---
# Free-Pool-Credentials-And-Templates

## Summary

Add `NVIDIA_API_KEY`, `SAMBANOVA_API_KEY`, and `CLOUDFLARE_API_TOKEN` to `scripts/setup-credentials.ps1`, add DPAPI test coverage, update `router.config.example.yaml` and `docs/FREE_PROVIDER_ELIGIBILITY.md`, and update `ROADMAP.md` M9–M12 (replacing Cerebras with NVIDIA NIM, SambaNova, and Cloudflare Workers AI, and checking off M9.1).

## Context

- `scripts/setup-credentials.ps1` prompts for 6 keys using Windows DPAPI.
- Cerebras discontinued its permanent free tier (now requires a credit card for a 30-day $5 trial), whereas NVIDIA NIM, SambaNova, and Cloudflare Workers AI offer permanent no-card free tiers.

## Open questions

None

## Acceptance criteria

- [x] AC1: `scripts/setup-credentials.ps1` prompts for `NVIDIA_API_KEY`, `SAMBANOVA_API_KEY`, and `CLOUDFLARE_API_TOKEN`, and `TestWindowsCredentialSetupAndRotation` verifies `ResolveProviderKey("NVIDIA_API_KEY")`. verified: setup-credentials.ps1 prompts for NVIDIA_API_KEY, SAMBANOVA_API_KEY, CLOUDFLARE_API_TOKEN; TestWindowsCredentialSetupAndRotation passes
- [x] AC2: `router.config.example.yaml` includes commented `attested_providers` templates (`groq`, `nvidia`, `sambanova`, `cloudflare`) and `gemini_no_billing_attested: true`, and `docs/FREE_PROVIDER_ELIGIBILITY.md` documents them. verified: router.config.example.yaml and docs/FREE_PROVIDER_ELIGIBILITY.md updated
- [x] AC3: `ROADMAP.md` replaces Cerebras with NVIDIA NIM / SambaNova / Cloudflare Workers AI and checks off M9.1; `go vet ./...` and `go test ./...` pass. verified: ROADMAP.md M9-M12 updated and M9.1 checked off; go vet ./... and go test ./... pass

## Steps

- [x] Update `scripts/setup-credentials.ps1` and `internal/config/credentials_windows_test.go` (AC1)
- [x] Update `router.config.example.yaml` and `docs/FREE_PROVIDER_ELIGIBILITY.md` (AC2)
- [x] Update `ROADMAP.md` M9–M12 and verify `go vet ./...` + `go test ./...` (AC3)

## Risks

- Breaking existing DPAPI rotation test: mitigated by keeping `OPENAI_API_KEY` and `ANTHROPIC_API_KEY` assertions intact and adding `NVIDIA_API_KEY`.

## Out of scope

- Saving live user keys (user runs `setup-credentials.ps1` locally after merge).

## Notes

User approval: "Go."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-01 19:56 UTC, Gemini (review: pass): Independent review passed: DPAPI prompts, tests, example config, eligibility docs, and ROADMAP.md M9.1 verified. [reviewer: bc70bdf8-21ee-4a4d-a84c-ce98861fe31f]
