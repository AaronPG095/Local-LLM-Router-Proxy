---
title: Blueprint: Free Cloud Routing Expansion
status: active
plannerModel: gemini-4-neon-medium
created: 2026-11-30
---
# Architecture Blueprint: Free Cloud Routing Expansion

## Goal & Non-Goals

Expand the working OpenRouter classifier into a multi-provider router for verified free models. Keep provider API credentials on the desktop and preserve native subscription sign-ins.

## Architecture & Boundaries

The routing engine proposes candidates. The proxy applies budget and privacy rules and checks eligibility at dispatch. Provider adapters verify billing constraints and construct requests with router-owned credentials. The MCP bridge exposes supported tasks. Benchmarks and telemetry measure outcomes and report actual routing.

## Contracts & Invariants

Privacy applies to final candidates, redirects, and embeddings. Free routing requires opt-in for non-sensitive text and provider-backed zero-charge controls. Cooldowns and configured provider quotas apply to each dispatch. Fallback must preserve cost and privacy constraints.

## PR Slice Breakdown

1. Enforce final privacy and configured provider limits across the shared proxy path.
2. Consolidate free-cloud dispatch and preserve the existing OpenRouter route.
3. Verify each remaining provider separately and enable eligible providers after synthetic zero-charge calls.
4. Add task-specific model policy and response checks. Verify fresh Codex and Antigravity sessions and required native protocol features.
5. Evaluate real providers, explain routing and cache attribution, and reconcile historical tracking.

## Living Updates & ADRs

[Roadmap](../../ROADMAP.md) and [ADR-005](../adr/ADR-005-guarded-free-cloud-classification.md). Record routing, budget, cache, or streaming invariant changes in ADRs before implementation.
