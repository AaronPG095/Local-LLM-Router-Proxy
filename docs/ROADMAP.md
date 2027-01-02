# LLRP Product & Release Roadmap

Canonical milestone roadmap for Local LLM Router & Semantic Cache Proxy. Completed milestones M0–M32 live in [ROADMAP-ARCHIVE.md](archive/ROADMAP-ARCHIVE.md).

## Current Status

- **Latest shipped:** v1.0.0 — M37 (Hot-Path Performance, Cache Telemetry & Verification Gate, Era 17).
- **Active milestone:** None (Maintenance mode — feature development frozen; passive background operation).

## Active Milestone

- None currently active.

## Upcoming Milestones

### M38 — Unified Ledger Emission & Cache-Hit Diagnosis *(System Radar, `2027-01-02`)*
- **Status:** Deferred
- **Goal:** Verify/emit redacted `router` events into `.adw/events.jsonl` and diagnose the low cache-hit rate (`1/92 = 1.09%`) and tail latency (`p95_total_ms=17065`) once request volume warrants optimization.
- **Depends on:** M37
- **Done when:** Redacted `router` ledger emission is verified against `AI-Dev-Workflow`'s contract (`13.3.0`), and cache-hit/latency diagnosis runs once volume exceeds `500` requests / 28d or paid fallbacks turn non-zero.
- [ ] M38.1 — Verify/wire redacted `router` event emission to `.adw/events.jsonl` (coordinate contract with `AI-Dev-Workflow` `13.3.0`).
- [ ] M38.2 — Diagnose cache-hit rate (`1.09%`) and `p95` latency (`17.1s`) when 28d volume exceeds `500` requests.

### M13 — Hard-Stopped Trial Credit Pool
- **Status:** Deferred
- **Goal:** Re-evaluate remaining hard-stopped trial credit providers (e.g., AWS Bedrock Free Plan) if free-pool capacity requires expansion.
- **Depends on:** None
- **Done when:** Any newly onboarded trial provider passes zero-charge / hard-stop eligibility tests and `bench -live`.
- Alibaba Cloud Model Studio (Oct–Nov 2026) and Google Cloud \$300 Trial (Nov 16, 2026) removed/excluded text LLM inference from free trial credits; Cerebras (\$5/30d) and AWS Bedrock Free Plan onboarding are deferred. SubQ Savant 1.4 (`router/long`, 4M-context prepaid) is already live via PR #40.
- [ ] M13.1 — Evaluate/onboard remaining hard-stopped trial providers (e.g., AWS Free Plan Bedrock) when needed.

## Recently Shipped

### M37 — Hot-Path Performance, Cache Telemetry & Verification Gate (Era 17)
- **Status:** Shipped
- **Goal:** Remove per-request SQL bottlenecks, report cache-eligible hit rate accurately, eliminate timer flake, add `cmd/router-mcp` tests, and pass a fresh `repo-health` `GREEN` re-audit.
- **Depends on:** M36
- **Done when:** Bandit/shadow stats and `/metrics/summary` percentiles are cached, `TestRetryAfterClampedToCallerDeadline` is deterministic, `cmd/router-mcp` has tests, and fresh `repo-health` returns `GREEN`.
- [x] M37.1 — Periodically cache bandit/shadow stats and `/metrics/summary` percentiles ([plan](plans/LLRP-Plan-Cache-Hot-Path-Stats-2026-12.plan.md)).
- [x] M37.2 — Separate cache-eligible hit rate from bypassed requests + deterministic clock in `TestRetryAfterClampedToCallerDeadline` ([plan](plans/LLRP-Plan-Cache-Hit-Rate-And-Retry-Clock-2026-12.plan.md)).
- [x] M37.3 — Add `cmd/router-mcp` lifecycle tests + fresh `repo-health` re-audit (`GREEN` exit gate) ([plan](plans/LLRP-Plan-Router-MCP-Tests-And-Health-Gate-2026-12.plan.md)).

### M36 — Live Wiring Completion for M31–M33 Capabilities (Era 17)
- **Status:** Shipped
- **Goal:** Wire dead M31–M33 production paths (`ExecuteHedged`, model discovery/diff, draft-aware `draft_and_verify`, and reload-safe `TrigramEmbedder`).
- **Depends on:** M35
- **Done when:** Hedging, model discovery/diff, draft verification, and hot-reload trigram fallback are live and covered by unit/integration tests.
- [x] M36.1 — Wire `ExecuteHedged` into live free-pool dispatch with streaming/reservation invariant tests ([PR #116](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/116)).
- [x] M36.2 — Wire `DiscoverOllamaModels`, `DiscoverOpenAIModels`, and `DiffModels` into `StartStewardLoop` and `llm-router steward` ([plan](plans/LLRP-Plan-Wire-Model-Discovery-Steward-2026-12.plan.md)).
- [x] M36.3 — Fix `draft_and_verify` draft-aware verification + preserve `TrigramEmbedder` and atomic snapshot access across hot-reloads ([plan](plans/LLRP-Plan-Draft-Verify-And-Reload-Safety-2026-12.plan.md)).

### M35 — Security, Privacy & Data Correctness (Era 17)
- **Status:** Shipped
- **Goal:** Clear all security, privacy, timestamp, config-integrity, and `doctor --strict` defects from the `2026-12-22` `repo-health` `RED` audit.
- **Depends on:** M34
- **Done when:** Secret diversion fails closed, `verify_cmd` uses a strict subcommand allowlist, reports use Unix ms bounds, non-streaming HTTP errors fail before committing 200, `wire --restore` and TOML edits are safe, `doctor --strict` matches healthy local setups, and dirty working-tree files are clean.
- [x] M35.1 — Fail-closed secret diversion across dispatch + strict subcommand allowlist for MCP `verify_cmd` ([plan](plans/LLRP-Plan-Secret-Diversion-And-Verify-Allowlist-2026-12.plan.md)).
- [x] M35.2 — Unix ms timestamp bounds in monthly/weekly `report` + fix non-streaming status-before-read error handling ([plan](plans/LLRP-Plan-Report-Timestamps-And-Response-Errors-2026-12.plan.md)).
- [x] M35.3 — Harden `wire_clients.go` + fix `doctor --strict` semantics for local/non-free-pool providers + land dirty `internal/mcp/codex.go` ([plan](plans/LLRP-Plan-Wire-Doctor-And-Codex-Hygiene-2026-12.plan.md)).

### M34 — Fleet Observability, Chaos Testing & Releases (Era 16)
- **Status:** Shipped
- [x] M34.1 — Cross-repo savings ledger & weekly digest (`llm-router report --weekly`, [PR #108](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/108)).
- [x] M34.2 — Chaos & fault-injection regression suite ([PR #109](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/109)).
- [x] M34.3 — Single-binary release pipeline & `doctor --strict` ([PR #110](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/110)).

### M33 — Zero-Friction Multi-Client & MCP Gateway (Era 16)
- **Status:** Shipped
- [x] M33.1 — Unified MCP gateway (`offload_llm` + `draft_and_verify` + `ceremony`, [PR #105](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/105)).
- [x] M33.2 — One-command client auto-wiring (`llm-router wire --all`, [PR #106](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/106)).
- [x] M33.3 — Transparent pre-flight context compression proxy ([PR #107](https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/107)).

## Backlog (Unassigned)

- [x] Canonical Roadmap Migration — `docs/plans/LLRP-Plan-Canonical-Roadmap-Migration-2026-12.plan.md`

## Standing Principles

- **Upstream API priority order:**
  1. **Gemini Native API:** `/v1beta/models/{model}:generateContent` & `:streamGenerateContent?alt=sse`.
  2. **OpenAI / Codex:** `/v1/chat/completions` (OpenAI + local Ollama) and `/v1/responses` (Codex CLI).
  3. **Anthropic / Claude:** `/v1/messages` (Claude Code / Anthropic SDKs).
  4. **Local Offload:** Local Ollama (`http://127.0.0.1:11434/v1`) for mechanical sub-tasks & local embeddings.
- **Blueprints:** [Eras 14–16 Architecture Blueprint](architecture/LLRP-Blueprint-Eras-14-16.md), [Free Cloud Routing Expansion Blueprint](architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md).
