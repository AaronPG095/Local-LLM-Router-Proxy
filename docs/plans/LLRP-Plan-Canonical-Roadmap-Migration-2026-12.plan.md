---
title: Plan - process: Canonical Roadmap Migration
ticket: local://LLRP:LLRP-Plan-Canonical-Roadmap-Migration-2026-12
status: planned
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Canonical-Roadmap-Migration-2026-12
agent: Gemini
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

- [ ] AC1: `docs/archive/ROADMAP-ARCHIVE.md` preserves M0–M32 verbatim with adjusted relative links (`../`).
- [ ] AC2: Root `ROADMAP.md` is deleted, `docs/ROADMAP.md` follows canonical v2 (`- None currently active.`, M13 deferred under Upcoming, M34 & M33 under Recently Shipped, API priority order under Standing Principles), and passes `adw roadmap lint --strict` with 0 warnings.
- [ ] AC3: `AGENTS.md` references `docs/ROADMAP.md` (removing stale `M0 → M1 → M2 → M3`), and `scripts/ticket.config.json` sets `roadmap.lint: "strict"` and `M34`/`M35` metadata (`enabled: false`).

## Steps

- [ ] Archive M0–M32 verbatim to `docs/archive/ROADMAP-ARCHIVE.md` and remove root `ROADMAP.md` (AC1, AC2)
- [ ] Write canonical v2 `docs/ROADMAP.md`, update `AGENTS.md`, and update `scripts/ticket.config.json` (AC2, AC3)
- [ ] Validate with `adw roadmap lint --strict`, independent review, and `adw check` (AC1, AC2, AC3)

## Risks

- Relative links to `docs/adr/` inside archived milestones could break after moving to `docs/archive/`. Mitigated by rewriting `(docs/` to `(../`.

## Out of scope

- Changing Go code, release pipelines, or onboarding M13 deferred providers.

## Notes

Aaron approved the full 6-PR plan and defaults in chat: "Go." Depends on `AI-Dev-Workflow#161`.

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
