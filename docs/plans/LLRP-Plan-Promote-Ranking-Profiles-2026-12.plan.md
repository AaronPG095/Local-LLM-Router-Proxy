---
title: Plan - Feature: Promote Ranking Profiles
ticket: local://LLRP:LLRP-Plan-Promote-Ranking-Profiles-2026-12
status: planned
priority: 
state: 
due: 
appetite: S
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Promote-Ranking-Profiles-2026-12
agent: Gemini
---
# Promote Ranking Profiles

## Summary

Publish versioned, reversible adaptive ranking profiles (`profile_version`, `promoted_tasks`, `rollback_to_static`) and expose active profile, sample counts, diff rate, and rollback status through `llm-router stats`.

## Context

internal/config/free_cloud.go, internal/proxy/adaptive.go, cmd/router/main.go, ROADMAP.md

## Open questions

None

## Acceptance criteria

- [ ] AC1: `AdaptiveRoutingConfig` supports `profile_version` (string), `promoted_tasks` (`[]string`), and `rollback_to_static` (bool), and `ApplyAdaptiveCanary` honors `rollback_to_static` (`rolled_back`) and `promoted_tasks` (`promoted`).
- [ ] AC2: `llm-router stats` prints an **Adaptive Routing** section showing active `profile_version`, promoted/canary tasks, rollback status, shadow sample counts, diff rate, and predicted latency delta from `store.GetShadowSummary`.
- [ ] AC3: `internal/proxy/adaptive_test.go` verifies second-task promotion (`summarize`) and `rollback_to_static` restoring static order.
- [ ] AC4: `go test -v ./...`, `go build -o bin/llm-router.exe ./cmd/router`, and live `.\bin\llm-router.exe stats` pass.

## Steps

- [ ] Add `profile_version`, `promoted_tasks`, and `rollback_to_static` to `AdaptiveRoutingConfig` (`internal/config/free_cloud.go`) and update `ApplyAdaptiveCanary` (`internal/proxy/adaptive.go`). (AC1)
- [ ] Extend `runStats` in `cmd/router/main.go` with the **Adaptive Routing** section using `store.GetShadowSummary`. (AC2)
- [ ] Add promotion & rollback tests in `internal/proxy/adaptive_test.go`, check off M16.3 in `ROADMAP.md`, rebuild `bin/llm-router.exe`, and verify `go test -v ./...` + `stats`. (AC3, AC4)

## Risks

Stale profile state on rollback; mitigated by `rollback_to_static` taking precedence over both `canary_tasks` and `promoted_tasks` in `ApplyAdaptiveCanary`.

## Out of scope

Automated online weight tuning (post-M16).

## Notes

User approval: "Please loop through milestone 16. Here, not using Codex usage, use the LLM router proxy including anti-gravity usage."

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
