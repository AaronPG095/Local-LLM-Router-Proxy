# Architecture Blueprint: Eras 14–16 (Milestones 29–34)

## 1. Goal & Grounding Summary

Based on the live `/metrics/summary` baseline and codebase audit on `main`:
- **Live Telemetry Baseline:** `90` total requests, `98.89%` free-pool utilization, `0` paid fallbacks, **`1.1%` cache hit rate** (`1/90`), and **`17,065ms` p95 total latency**.
- **Unwired M24–M28 Primitives:** Five tested helpers exist in the repo but are not yet wired into the live `proxy.Server` request path:
  1. `EnforceFreeOnlyPolicy` (`internal/router/auto_offload.go`)
  2. `RebalanceFreeCandidates` (`internal/proxy/rebalancer.go`)
  3. `ShadowJudge.SampleAndEvaluate` (`internal/proxy/shadow_judge.go`)
  4. `SendWebhookAlert` (`internal/budget/alert.go`)
  5. `PreferWarmOllamaModels` (`internal/proxy/ollama_vram.go`)
- **Control Plane Persistence Gap:** `/admin/provider/toggle` mutates in-memory config but resets on service restart.

Eras 14–16 close these live wiring gaps, collapse tail latency and cache misses, and establish fleet-wide client adoption and release readiness.

## 2. Target Request Pipeline

```mermaid
flowchart TD
  Client["Client / MCP Gateway"] --> Compress["Pre-Flight Compression (X-Router-Compress)"]
  Compress --> Cache["Prompt Canonicalization + Hybrid L2 Semantic Cache"]
  Cache -->|Hit| Resp["Return Cached Response"]
  Cache -->|Miss| Policy["router.Engine (EnforceFreeOnlyPolicy)"]
  Policy --> Order["Candidate Ordering (RebalanceFreeCandidates + Async VRAM Poller + Quality Bandit)"]
  Order --> Hedge["TTFT Speculative Hedging (>2.5s backup)"]
  Hedge --> Upstream["Upstreams (router/free / ollama)"]
  Upstream --> Post["Async ShadowJudge (5%) + budget.Guard (SendWebhookAlert)"]
  Post --> Store["SQLite + Persistent Control Plane (/dashboard)"]
```

## 3. Era Breakdown (Milestones 29–34)

### Era 14 — Live Request-Path Wiring & Persistent Control Plane

#### Milestone 29 — Close the M24–M28 Live Wiring Loop
- **M29.1 · Live Policy & Rebalancer Wiring:** Wire `EnforceFreeOnlyPolicy` into `internal/router/engine.go` and `RebalanceFreeCandidates` into `internal/proxy/free_pool.go`.
- **M29.2 · Live `ShadowJudge` & Budget Alert Hooks:** Trigger `ShadowJudge.SampleAndEvaluate` on `5%` of live free-pool responses in `internal/proxy/` and `SendWebhookAlert` when `budget.Guard` crosses `soft_warn_pct` in `internal/budget/`.
- **M29.3 · Async VRAM Poller (`PreferWarmOllamaModels`):** Add a background 15s `/api/ps` poller in `internal/proxy/ollama_vram.go` + `Server` so warm-VRAM Gemma 4 preference runs with `0ms` hot-path latency.

#### Milestone 30 — Persistent Control Plane & Dashboard v2
- **M30.1 · Persistent Control-Plane State & Config Diff:** Persist `/admin/provider/toggle` overrides in SQLite (`control_overrides` table) across restarts and expose `GET /admin/config/diff`.
- **M30.2 · Interactive Routing Playground in `/dashboard`:** Add `POST /api/dashboard/simulate` to dry-run any `(model, task, privacy, tools)` tuple and inspect the exact target, fallback chain, and cost tier.
- **M30.3 · Live Request Trace Drawer & Paid-Leak Drilldown:** Add a clickable request inspector in `/dashboard` showing cache miss reason, latency breakdown, and a one-click free-only rule generator.

### Era 15 — Sub-Second Latency, Semantic Cache & Quality Autonomy

#### Milestone 31 — Semantic Cache v2 & Tail-Latency Elimination
- **M31.1 · Local Hybrid L2 Semantic Cache:** Zero-config local embeddings/trigram+cosine L2 cache for `summarize`/`classify`/`explain` targeting `>25%` cache hit rate.
- **M31.2 · Prompt Canonicalization & Per-Task Cache Telemetry:** Strip volatile timestamps/UUIDs before L1/L2 hashing and expose per-task hit rates in `/dashboard`.
- **M31.3 · TTFT Speculative Hedging:** Hedge stalled free-cloud requests (`>2.5s` TTFT) to the fastest healthy free/local backup to slash p95 latency from `17s` to `<3s`.

#### Milestone 32 — Closed-Loop Quality Ratchet & Model Discovery
- **M32.1 · Built-in Scheduled Steward Loop:** Optional 6h background steward inside `llm-router` running `eval` + `ShadowJudge` summaries and auto-demoting degraded models.
- **M32.2 · Auto-Discovery & Deprecation (`ollama` + Free Cloud):** Poll Ollama `/api/tags` and cloud `/models` to detect new local Gemma/Qwen models or retired cloud IDs.
- **M32.3 · Quality-Weighted Thompson Sampling:** Feed `eval_runs` pass rate into `internal/proxy/bandit.go` so routing optimizes `(quality * headroom) / latency`.

### Era 16 — Fleet-Wide Client Adoption & Production Release Gate

#### Milestone 33 — Zero-Friction Multi-Client & MCP Gateway
- **M33.1 · Unified MCP Gateway (`offload_llm` + `draft_and_verify` + `ceremony`):** Expose all free-tier workflows over one resilient MCP server with live savings counters.
- **M33.2 · One-Command Client Auto-Wiring (`llm-router wire --all`):** Auto-detect and wire Codex CLI, Claude Code, Cursor, and ADW with reversible snapshots and drift checks.
- **M33.3 · Transparent Pre-Flight Context Compression Proxy:** Compress oversized tool/log messages on `router/free` when `X-Router-Compress: auto` is set.

#### Milestone 34 — Fleet Observability, Chaos Testing & Releases
- **M34.1 · Cross-Repo Savings Ledger & Weekly Digest:** Aggregate savings per repo/project with `llm-router report --weekly` (Markdown/JSON).
- **M34.2 · Chaos & Fault-Injection Regression Suite:** `httptest` chaos tests for `429` storms, `502`s, stalled SSE streams, and Ollama restarts—asserting zero unauthorized paid fallback.
- **M34.3 · Single-Binary Release Pipeline & `doctor --strict`:** GitHub Release workflow (Windows/Linux/macOS + SHA256) and strict production readiness gate.

## 4. Invariants & Exit Gates
- **Zero unauthorized paid fallbacks** across all bounded tasks and fault scenarios.
- **Modularity:** Keep all `.go` source files `<= 350` lines.
- **Race-clean CI:** `go test -race ./...` green on every PR.
- **Performance & Savings Targets:** Cache hit rate `>25%` on bounded tasks; p95 latency `<3s` with TTFT hedging.
