# LLRP Product & Release Roadmap

Canonical milestone roadmap for Local LLM Router & Semantic Cache Proxy. Completed milestones M0–M32 live in [ROADMAP-ARCHIVE.md](archive/ROADMAP-ARCHIVE.md).

## Current Status

- **Latest shipped:** M34 (Era 16 — Fleet Observability, Chaos Testing & Releases).
- **Active milestone:** None (M0–M34 complete; M13 remains deferred).

## Active Milestone

- None currently active.

## Upcoming Milestones

### M13 — Hard-Stopped Trial Credit Pool
- **Status:** Deferred
- **Goal:** Re-evaluate remaining hard-stopped trial credit providers (e.g., AWS Bedrock Free Plan) if free-pool capacity requires expansion.
- **Depends on:** None
- **Done when:** Any newly onboarded trial provider passes zero-charge / hard-stop eligibility tests and `bench -live`.
- Alibaba Cloud Model Studio (Oct–Nov 2026) and Google Cloud \$300 Trial (Nov 16, 2026) removed/excluded text LLM inference from free trial credits; Cerebras (\$5/30d) and AWS Bedrock Free Plan onboarding are deferred. SubQ Savant 1.4 (`router/long`, 4M-context prepaid) is already live via PR #40.
- [ ] M13.1 — Evaluate/onboard remaining hard-stopped trial providers (e.g., AWS Free Plan Bedrock) when needed.

## Recently Shipped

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
