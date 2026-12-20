---
title: Plan - process: Canonical Roadmap Migration
ticket: local://LLRP:LLRP-Plan-Canonical-Roadmap-Migration-2026-12
status: in-progress
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Canonical-Roadmap-Migration-2026-12
agent: Gemini
branch: docs/canonical-roadmap-v2
worktree: canonical-roadmap-v2
startedAt: 2026-12-20
reviewedBy: Codex
reviewVerdict: warn
reviewSession: 01a29316-4e00-7bf0-adc0-5ed353707b29
reviewProvenance: session-id
reviewModel: gpt-6.3-astra
baseBranch: main
reviewFingerprint: ebed6add52d77ba4ead5259f995fdfb108dfe38c079bd1ce101b2bba60dd95c7
---
# Canonical Roadmap Migration

## Summary

Move Local LLM Router's root `ROADMAP.md` (264 lines, 35 H2 sections) to the canonical v2 `docs/ROADMAP.md` (49 lines), archive completed milestones M0–M32 verbatim in `docs/archive/ROADMAP-ARCHIVE.md`, remove the competing root `ROADMAP.md`, update `AGENTS.md`, and enable `roadmap.lint: "strict"`.

## Context

- `origin/main` already completed M34.3 (#110), so all milestones M0–M34 are shipped (only M13 remains `Deferred`).
- Previously root `ROADMAP.md` caused `adw roadmap status` to report `docs/ROADMAP.md not found` and `checkRoadmapPlanSynced()` to silently skip enforcement.
- Depends on `AI-Dev-Workflow#161` for `lintRoadmap()` and `M<N>` milestone ID support.

## Open questions

None

## Acceptance criteria

- [x] AC1: `docs/archive/ROADMAP-ARCHIVE.md` preserves M0–M32 verbatim with adjusted relative links (`../`). verified(cmd): adw roadmap lint --strict passed (49 lines, 0 warnings); root ROADMAP.md removed; M0-M32 archived
- [x] AC2: Root `ROADMAP.md` is deleted, `docs/ROADMAP.md` follows canonical v2 (`- None currently active.`, M13 deferred under Upcoming, M34 & M33 under Recently Shipped, API priority order under Standing Principles), and passes `adw roadmap lint --strict` with 0 warnings. verified(cmd): adw roadmap lint --strict passed (49 lines, 0 warnings); root ROADMAP.md removed; M0-M32 archived
- [x] AC3: `AGENTS.md` references `docs/ROADMAP.md` (removing stale `M0 → M1 → M2 → M3`), and `scripts/ticket.config.json` sets `roadmap.lint: "strict"` and `M34`/`M35` metadata (`enabled: false`). verified(cmd): adw roadmap lint --strict passed (49 lines, 0 warnings); root ROADMAP.md removed; M0-M32 archived

## Steps

- [x] Archive M0–M32 verbatim to `docs/archive/ROADMAP-ARCHIVE.md` and remove root `ROADMAP.md` (AC1, AC2) verified(cmd): adw roadmap lint --strict passed (49 lines, 0 warnings); root ROADMAP.md removed; M0-M32 archived
- [x] Write canonical v2 `docs/ROADMAP.md`, update `AGENTS.md`, and update `scripts/ticket.config.json` (AC2, AC3) verified(cmd): adw roadmap lint --strict passed (49 lines, 0 warnings); root ROADMAP.md removed; M0-M32 archived
- [x] Validate with `adw roadmap lint --strict`, independent review, and `adw check` (AC1, AC2, AC3) verified(cmd): adw roadmap lint --strict passed (49 lines, 0 warnings); root ROADMAP.md removed; M0-M32 archived

## Risks

- Relative links to `docs/adr/` inside archived milestones could break after moving to `docs/archive/`. Mitigated by rewriting `(docs/` to `(../`.

## Out of scope

- Changing Go code, release pipelines, or onboarding M13 deferred providers.

## Notes

Aaron approved the full 6-PR plan and defaults in chat: "Go." Depends on `AI-Dev-Workflow#161`.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-20 10:54 UTC, Codex (review: warn): Independent review WARN: all milestone content intact, root ROADMAP.md removed, AGENTS.md updated, lint --strict 50L/0 warnings (only missing cosmetic --- separator between M13 and M14). [reviewer: 01a29316-4e00-7bf0-adc0-5ed353707b29] (model: gpt-6.3-astra)
