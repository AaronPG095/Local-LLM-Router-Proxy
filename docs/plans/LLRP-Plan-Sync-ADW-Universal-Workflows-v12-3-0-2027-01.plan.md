---
title: Plan - Chore: Sync ADW Universal Workflows v12.3.0
ticket: local://LLRP:LLRP-Plan-Sync-ADW-Universal-Workflows-v12-3-0-2027-01
status: planned
priority: 
state: 
due: 
appetite: S
version: 
impact: 
dependsOn: 
devTicketKey: LLRP:LLRP-Plan-Sync-ADW-Universal-Workflows-v12-3-0-2027-01
agent: Gemini
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: 928d0e4d-37af-415f-9db2-a961cd0459c7
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 90c86ccdec460854fc20778abcf3b0fe5119a59e01cfcb054f41202f4e8ecb4d
---
# Sync ADW Universal Workflows v12.3.0

## Summary

Pin `.github/workflows/plan-check.yml` and `.github/workflows/ticket-done.yml` to `AI-Dev-Workflow@v12.3.0` with single-quoted `workflow-ref: 'v12.3.0'` for PR https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/123.

## Context

- Upstream `AI-Dev-Workflow` tagged `v12.3.0` with quoted `workflow-ref` rendering and fail-closed verification fixes.
- Existing build/test CI checks on this PR already pass.

## Open questions

None

## Acceptance criteria

- [x] AC1: Reusable workflows (`plan-check.yml` and `ticket-done.yml`) pin `@v12.3.0` with single-quoted `workflow-ref: 'v12.3.0'`. verified: plan-check.yml and ticket-done.yml pinned to @v12.3.0 with single-quoted workflow-ref: 'v12.3.0'

## Steps

- [x] Sync universal workflows via `sync.mjs --universal --pin v12.3.0`. (AC1) verified: Synced via sync.mjs --universal --pin v12.3.0 and pre-push/CI build checks passed

## Risks

- Low: workflow-only pin update; zero application code changed.

## Out of scope

No application code or dependency changes.

## Notes

> User approval (2027-01-02): "Do all." (Approve adding stamped workflow-sync plan docs to pass `plan-check` and merge all 7 open v12.3.0 fleet PRs.)

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2027-01-02 13:23 UTC, Gemini (review: warn): Workflow files pin @v12.3.0 with single-quoted workflow-ref: 'v12.3.0'; no app code or secrets modified. [reviewer: 928d0e4d-37af-415f-9db2-a961cd0459c7]
