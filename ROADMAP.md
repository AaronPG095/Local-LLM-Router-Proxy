# ROADMAP — Local LLM Router & Semantic Cache Proxy

## Upstream API Priority Order
1. **Priority 1 — Gemini Native API:** `/v1beta/models/{model}:generateContent` & `:streamGenerateContent?alt=sse` (used by Gemini CLI & Google GenAI SDKs).
2. **Priority 2 — OpenAI / Codex:** `/v1/chat/completions` (OpenAI + local Ollama) and `/v1/responses` (Codex CLI).
3. **Priority 3 — Anthropic / Claude:** `/v1/messages` (Claude Code / Anthropic SDKs).
4. **Local Offload:** Local Ollama (`http://127.0.0.1:11434/v1`) for mechanical sub-tasks & local embeddings.

---

## Milestone 0 — Scaffold, AI Dev Workflow, Config & Storage
**Goal:** Establish project structure, architectural invariants, YAML config, and WAL-mode SQLite persistence.
- [x] Initialize Go module, `.gitignore`, and dependencies (`yaml.v3`, `modernc.org/sqlite`).
- [x] Create `AGENTS.md` with `Development process`, `ROADMAP.md`, and `ARCHITECTURE.md`.
- [x] Write core ADRs (`ADR-001` streaming proxy, `ADR-002` cache invalidation & opt-in semantic cache, `ADR-003` budget guardrails & `never_downgrade`).
- [x] Create `router.config.example.yaml` and `internal/config` loader + validator + unit tests.
- [x] Create `internal/storage` SQLite WAL runner, idempotent migrations (`requests_log`, `budget_usage`, `cache_entries`), and unit tests.

**Exit Criteria:** `go test ./internal/config/... ./internal/storage/...` passes against a temp WAL SQLite DB.

---

## Milestone 1 — Transparent SSE Proxy, Dual Telemetry & Budget Guardrails
**Goal:** Working local proxy for Gemini Native + OpenAI Chat Completions / Ollama with zero-buffering SSE, `TokenHUD`-ready telemetry, and hard/soft budget caps.
- [x] Zero-buffering line-by-line SSE forwarder (`internal/proxy/sse.go`) using `bufio.Reader` + `http.Flusher`.
- [x] Gemini Native handler (`:generateContent` & `:streamGenerateContent?alt=sse`) with `usageMetadata` extraction and `thinkingConfig` detection.
- [x] OpenAI Chat Completions handler (`/v1/chat/completions`) with automatic `stream_options.include_usage` injection and `usage` extraction.
- [x] Dual telemetry writer (`internal/telemetry`): SQLite `requests_log` + append-only `telemetry.jsonl` + `GET /metrics/summary` endpoint.
- [x] Per-session and per-project-daily budget guardrails (`internal/budget`): `X-Router-Budget-Warning` on soft cap, `429` block or safe downgrade on hard cap, respecting `never_downgrade`.
- [x] `cmd/router/main.go` entrypoint with graceful shutdown & integration tests (`internal/proxy/proxy_test.go`).

**Exit Criteria:** `go test -v ./...` passes; `bin/llm-router.exe` builds cleanly and proxies both streaming and non-streaming Gemini & OpenAI/Ollama calls.

---

## Milestone 2 — Policy Routing, Fallback Chains & Full Multi-Provider Support
**Goal:** Automatically offload mechanical tasks to cheap/local models, recover from `429`/`529` errors transparently, and add OpenAI Responses (Codex) + Anthropic Messages adapters.
- [x] Deterministic policy routing engine (headers, model aliases, estimated token threshold, system-prompt regex, tool-call awareness).
- [x] Strict `never_downgrade` enforcement across all routing and budget-downgrade paths.
- [x] Pre-first-byte `429`/`529`/`5xx` retry & fallback chains across providers.
- [x] Cross-protocol translation for local Ollama offload (Gemini Native ↔ Ollama, OpenAI Responses ↔ Ollama).
- [x] **OpenAI Responses API (`/v1/responses`)** adapter for Codex CLI.
- [x] **Anthropic Messages API (`/v1/messages`)** adapter with Anthropic SSE framing and prompt-cache token accounting.

**Exit Criteria:** Mocked `429`/`529` upstreams fail over cleanly before first byte; Gemini & Codex mechanical prompts offload to local Ollama seamlessly.

---

## Milestone 3 — L1 Exact Cache, Opt-In L2 Semantic Cache & Benchmark Harness
**Goal:** Eliminate redundant calls with local caching and prove token/cost/latency savings with a reproducible benchmark suite.
- [x] L1 Exact/Prefix Cache (SHA-256 canonicalized request tuple) with synthetic **SSE frame replay** for streaming clients.
- [x] Opt-in L2 Semantic Cache (local Ollama embeddings + cosine similarity + namespace isolation + TTL + manual invalidation endpoint).
- [x] Reproducible Benchmark & Proof Harness (`bench/`): compares direct API calls vs. routed + cached workload, reporting cache hit rate, p50/p95 latency overhead (ms), and % frontier tokens/cost saved.

**Exit Criteria:** Benchmark script produces reproducible markdown/JSON report demonstrating >0% frontier token savings with <5ms p50 proxy overhead on pass-through.

---

## Milestone 4 — Safe Dispatch

- [x] Recheck local privacy after budget downgrade and fallback selection in all four generation protocols. Keep private redirects and embedding traffic off the network.
- [x] Enforce configured cooldowns and quotas at dispatch, including concurrent attempts and exhausted fallback chains.
- [x] Consolidate cloud eligibility into a free-only policy with explicit opt-in, provider-backed zero-charge checks, router-owned credentials, and local fallback.

**Exit Criteria:** Failure tests cover paid and private routes, redirects, and exhausted providers. OpenRouter and Ollama pass deployment smoke tests.

## Milestone 5 — Providers and Model Selection

- [x] Verify Gemini billing against the project that owns the saved key, establish a verifiable free-only control for Groq, and investigate Mistral's 402 responses. ([ADR-008](docs/adr/ADR-008-user-attested-free-providers.md))
- [x] Record the eligibility of every configured provider. Keep direct OpenAI and Anthropic disabled until a zero-charge route is verified. [Provider eligibility](docs/FREE_PROVIDER_ELIGIBILITY.md)
- [x] Rank pinned free classifiers and verify ordered fallback and reported zero cost.
- [x] Apply automatic verified-free routing to eligible non-sensitive classification, summarization, and extraction. Test cloud and private local routes through MCP.
- [x] Rank eligible models for classification, summarization, extraction, and bounded coding. Use quality, supported features, input size, latency, and availability. Validate output and fall back to Ollama.

**Exit Criteria:** Every enabled provider passes a synthetic zero-charge call and an ineligible-account or model test. Provider quotas apply without a fixed router-wide pilot cap.

## Milestone 6 — Client Integration

- [x] Verify cloud opt-in, privacy, and fallback through MCP in fresh Codex and Antigravity sessions. ([Client Matrix](docs/CLIENT_MATRIX.md))
- [x] Exercise native proxy mode where needed. Add model discovery, token counting, streaming features, or WebSockets where the real client requires them. ([Client Matrix](docs/CLIENT_MATRIX.md))

**Exit Criteria:** A client matrix records verified MCP and native protocol support. Native subscription sign-ins continue to work.

## Milestone 7 — Evaluation and Operations

- [x] Benchmark approved real providers with synthetic tasks. Measure accuracy, latency, rate limits, and fallback frequency.
- [x] Report route skip reasons and the model that produced each result, including on cache hits.
- [x] Reconcile older workflow plans against their merged PRs and execution evidence.

**Exit Criteria:** Real-provider measurements and telemetry explain the selected model, fallback, and zero-charge path. Older plans reflect their verified status.

---

## Milestone 8 — Maximum Free Token Pool & Daily-Driver Reliability

- [x] **M8.1:** Unlock user-attested no-billing free providers (`gemini_no_billing_attested`, `attested_providers` for Groq) with `ADR-008` guardrails.
- [x] **M8.2:** Passive health-weighted free-model re-ranking using `ProviderTracker` cooldown/failure stats.
- [x] **M8.3:** Windows user-logon startup persistence (`scripts/install-startup.ps1`).
- [x] **M8.4:** Lightweight public-repo GitHub Actions CI (`.github/workflows/ci.yml`).

---

## Milestone 9 — Multi-Provider Free Pool Expansion & Live Activation

- [x] **M9.1:** Activate local **Gemini Direct** + **Groq** and add **NVIDIA NIM** (`NVIDIA_API_KEY`), **SambaNova** (`SAMBANOVA_API_KEY`), and **Cloudflare Workers AI** (`CLOUDFLARE_API_TOKEN`) to `setup-credentials.ps1`, `router.config.example.yaml`, and `docs/FREE_PROVIDER_ELIGIBILITY.md`.
- [x] **M9.2:** Expand `bench -live` to probe all configured free providers and output a unified latency/status/fallback report.

## Milestone 10 — `router/free` Virtual Pool, Model Intelligence & Reusable Onboarding

- [x] **M10.1:** Runtime self-healing quarantine (`404`/`410` 24h model quarantine, `402` `billing_blocked` provider quarantine) + `router/free` & `router/free-fast` virtual streaming pool across `AttestedProviders` + Ollama fallback.
- [x] **M10.2:** Live model discovery & 3-prompt quality canary (`bench -discover`) with non-chat model filtering and Tier A/B ranking.
- [x] **M10.3:** Streamlined 1-command provider onboarding (`setup-credentials.ps1 -KeyName`, `scripts/add-provider.ps1`, and `docs/PROVIDER_ONBOARDING_PLAYBOOK.md`).

## Milestone 11 — Token-Aware Quota Manager (TPM/TPD + Rate-Limit Headers)

- [x] **M11.1:** Track TPM/TPD in `ProviderTracker` and parse upstream `x-ratelimit-remaining-tokens` / `x-ratelimit-reset-tokens` headers for proactive failover before `429`.
- [x] **M11.2:** Expose per-provider free-pool headroom and `% tokens served at $0` in `/metrics/summary`.

## Milestone 12 — Context- & Capability-Aware Auto-Routing + CLI Telemetry Report

- [x] **M12.1:** Auto-route by context size and task strength (`>32K` -> Gemini Direct; fast short tasks -> Groq / NVIDIA NIM; heavy coding -> NVIDIA NIM / SambaNova; private/offline -> Ollama).
- [x] **M12.2:** Add `llm-router stats` CLI summary from SQLite telemetry (top tasks, cache hit rate, provider failure rates, estimated `$` saved).

## Milestone 13 — Hard-Stopped Trial Credit Pool (Deferred)

> **Status: Deferred.** Alibaba Cloud Model Studio (Oct–Nov 2026) and Google Cloud \$300 Trial (Nov 16, 2026) removed/excluded text LLM inference from free trial credits; Cerebras (\$5/30d) and AWS Bedrock Free Plan onboarding are deferred to a later point. SubQ Savant 1.4 (`router/long`, 4M-context prepaid) is already live via PR #40.

- [ ] **M13.1 (Deferred):** Evaluate/onboard remaining hard-stopped trial providers (e.g., AWS Free Plan Bedrock) when needed.

---

## Milestone 14 — Era 1: Predictable Dispatch & Diagnostics

- [x] **M14.1 · Explain route eligibility & savings:** Add `llm-router doctor --json` reporting pool eligibility, cooldowns, quota headroom, and fallback availability with stable reason codes, plus configurable frontier-baseline `$` savings attribution in `stats`.
- [x] **M14.2 · Reserve before dispatch:** Reserve estimated input + bounded output tokens per attempt against provider quota and session/project hard caps in a short SQLite transaction, settling by attempt ID (covering concurrency, cancellation, missing usage, and restart).
- [x] **M14.3 · Bound retries & trial exposure:** Give each request a single pre-commit fallback budget, enforce trial expiry / billing-control checks, and apply cooldown and `Retry-After` strictly within the caller deadline.

## Milestone 15 — Era 2: Policy Parity & Cache Correctness

- [x] **M15.1 · Share dispatch policy:** Route all 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) and the MCP path (`offload_llm`, including `router/long`) through one shared candidate-eligibility layer while keeping protocol framing per adapter.
- [x] **M15.2 · Verify cache compatibility:** Version cache keys around namespace, response format, and task schema; preserve deterministic L1 SSE replay and strict tool-free L2 opt-in.
- [x] **M15.3 · Gate changes with replay:** Extend `bench` with versioned synthetic workloads (`classify`, `extract`, `summarize`, bounded coding) capturing pass rate, fallback frequency, and p95 TTFB as a CI ratchet gate.
- [x] **M15.4 · Codex Astra escalation:** Allow `codex_exec` callers to select `gpt-6.3-astra` at `medium` reasoning effort while inheriting Codex configuration for omitted overrides.

## Milestone 16 — Era 3: Measured Adaptive Routing

- [x] **M16.1 · Shadow-rank eligible models:** Rank eligible candidates by task quality, context fit, quota headroom, and observed latency; log proposed routes locally without duplicate requests or storing prompt text.
- [x] **M16.2 · Canary one task:** Enable adaptive ranking for one opted-in free-pool classification cohort with automatic fallback to static order on sparse evidence or any breached M15 gate.
- [x] **M16.3 · Promote per task:** Publish versioned, reversible ranking profiles and expose active profile, sample counts, route reasons, and rollback status in `llm-router stats`.

## Milestone 17 — Era 4: Zero-Downtime Ops & Live Observability

- [x] **M17.1 · Live fallback telemetry & hot-reload:** Wire live `GetFallbackRate` into `ApplyAdaptiveCanary` (replacing the M16.2 literal `0` placeholder) and add atomic config hot-reload (`POST /admin/reload` + file watcher) without restarting `llm-router.exe`.
- [x] **M17.2 · Embedded Web UI dashboard:** Serve a zero-dependency `go:embed` web dashboard at `http://127.0.0.1:8787/dashboard` (loopback-only interactive control plane: `$` saved, `% tokens at $0`, provider headroom bars, last 50 requests table via `GetRecentRequests`, Adaptive Routing status, 5s polling with Pause/Refresh toggle, and Reload Config / Purge Cache / Rollback to Static actions).
- [x] **M17.3 · Native OTel OTLP exporter:** Emit `gen_ai.*` spans over OTLP/HTTP when `telemetry.otlp_endpoint` is configured.

## Milestone 18 — Era 5: Modularity, Prefix-Cache Affinity & Multi-Client Isolation

- [x] **M18.1 · Split core hotspots:** Refactor `internal/storage/sqlite.go` and `internal/proxy/cooldown.go` into focused files (`<350` lines each) with zero behavior change.
- [x] **M18.2 · Prefix-cache-aware sticky routing:** Track prompt-prefix hashes to prefer the warm provider/model when eligible and within headroom.
- [x] **M18.3 · Per-client virtual keys & budget scopes:** Support scoped client keys with independent session/daily budget limits and telemetry attribution.

## Milestone 19 — Era 6: Closed-Loop Bandit & Autonomous Pool Steward

- [x] **M19.1 · Constrained Thompson/UCB bandit ranker:** Add bounded exploration (`explore_pct` cap) over eligible free-pool candidates using observed latency, quality, and error telemetry.
- [x] **M19.2 · Auto-rollback circuit breaker:** Automatically flip adaptive routing back to static order when rolling error or fallback rates breach configured thresholds.
- [x] **M19.3 · Steward auto-apply:** Wire `bench -discover -apply` with `/admin/reload` and `-replay-gate` verification for autonomous pool updates.

## Milestone 20 — Era 7: Real Traffic Activation & Dashboard v2

- [x] **M20.1 · 1-Command Client Wiring (`llm-router wire`):** Add `llm-router wire claude-code|openai|status|unwire` to configure/revert `ANTHROPIC_BASE_URL` / `OPENAI_BASE_URL` so external coding tools route through `127.0.0.1:8787` automatically.
- [x] **M20.2 · Live UCB bandit wiring:** Wire `RankWithBandit` (M19.1) into `handleOpenAIChat` using live `ProviderStats` + `ModelAvgLatencyMs` and add handler-level bandit/circuit-breaker tests.
- [x] **M20.3 · Dashboard v2:** Add per-virtual-key spend, live bandit explore/exploit counters, and privacy-divert counters to `http://127.0.0.1:8787/dashboard`.

## Milestone 21 — Era 8: Concurrency Hardening & Cross-Adapter Parity

- [x] **M21.1 · Lock-free request state snapshot:** Snapshot `(cfg, engine, cache, geminiFree, guard)` via `s.snapshot()` across all 4 HTTP adapters (`openai`, `responses`, `anthropic`, `gemini`) so hot-reload is 100% race-free.
- [x] **M21.2 · Cross-adapter virtual keys & budget scopes:** Extend `resolveClientScope` and `budgetGuardForClient` to `anthropic.go`, `responses.go`, and `gemini.go`.
- [x] **M21.3 · Cross-adapter prefix-cache affinity:** Extend `PrefixAffinity` to Anthropic Messages and OpenAI Responses so Claude Code and Codex sessions stick to warm KV caches.

## Milestone 22 — Era 9: Input Guardrails, Secret Diversion & Schema Cascading

- [x] **M22.1 · Pre-dispatch secret & PII diversion:** Scan outbound free-cloud payloads for API keys, bearer tokens, and private keys; auto-divert sensitive payloads to local Ollama (`X-Router-Privacy-Divert: secret_detected`).
- [x] **M22.2 · JSON & tool-call schema cascading:** Validate JSON / tool-call arguments from free/local models and automatically cascade to the next stronger tier on malformed output.
- [x] **M22.3 · Runaway agent loop breaker:** Detect repeated identical tool-call/prompt hashes within a session window and short-circuit or downgrade before burning token budgets.

## Milestone 23 — Era 10: Context Compression & Prompt Diet

- [x] **M23.1 · Cross-adapter tool-output & log compaction:** Extend tool-output trimming to Anthropic & Responses, plus middle-truncation of large build logs/stack traces (`>4K` chars).
- [x] **M23.2 · Automatic provider prompt-cache breakpoints:** Auto-inject Anthropic `cache_control: {"type": "ephemeral"}` on long system prompts and tool schemas (`>1024` tokens).
- [x] **M23.3 · Semantic L2 cache auto-tuning:** Per-task cosine threshold & TTL tuning (`classify`, `extract`, `summarize`) to lift cache hit rate safely without false hits.

## Milestone 24 — Era 11: Quality Evals & Cost-Per-Outcome Arena

- [x] **M24.1 · Automated golden-task eval CLI (`llm-router eval`):** Score `ollama:gemma4:*`, `groq`, `nvidia`, `cloudflare`, `cohere`, and `subq` on coding/extraction/summarization rubrics with SQLite history.
- [x] **M24.2 · Async shadow quality judge:** Sample `5%` of free-pool responses asynchronously against a deterministic rubric/reference model to detect silent upstream degradation.
- [x] **M24.3 · Model Quality vs. Cost leaderboard in Dashboard:** Add a `/dashboard` view comparing pass rate, p95 latency, and `$` saved per model/provider.

## Milestone 25 — Era 12: VRAM-Aware Local Scheduling, Modularity & Reporting

- [x] **M25.1 · VRAM-aware Ollama scheduling:** Query Ollama `/api/ps` to prefer whichever Gemma 4 model (`e2b`/`e4b`/`12b`/`26b`/`31b`) is already warm in VRAM.
- [x] **M25.2 · Hotspot modularity & race-clean CI:** Split remaining `>350L` files (`bench/main.go`, `proxy.go`, `mcp/server.go`, `openai.go`, `free_cloud.go`) and enforce `go test -race ./...` in CI.
- [x] **M25.3 · Monthly savings report & budget alerts:** Add `llm-router report --month YYYY-MM` (Markdown/CSV) and Windows toast / webhook alerts when budgets cross `soft_warn_pct`.

## Milestone 26 — Era 13: Control Plane & Free-Token Visibility

- [x] **M26.1 · Interactive Control Plane in `/dashboard`:** Add live provider/model enable/disable toggles, budget override/reset controls, and config diff preview.
- [x] **M26.2 · Free-Token Utilization Telemetry:** Track `free_pool_utilization_pct` and fallback-to-paid reasons in `/metrics/summary` and `/dashboard` so paid-tier leaks are immediately visible.
- [x] **M26.3 · Automatic Context-Trimming Middleware:** Automatically compress oversized `log_trim` / diff / test-output payloads on `router/free` before they reach Frontier/Codex.
- [x] **M26.4 · Provider Onboarding, Readiness & Persistent Control Plane:** Surface credential availability, billing attestation, working models, cooldowns, and effective routing policy in `/dashboard`; persist dashboard changes across restarts; ship a usable free-only config preset.

## Milestone 27 — Era 13: High-Volume Free-Pool Workloads

- [x] **M27.1 · Automated ADW Ceremony Offload:** Wire `adw` helpers to use `router/free` for commit messages, PR descriptions, and pre-review summaries.
- [x] **M27.2 · Speculative Draft-and-Verify Pipeline:** Draft `*_test.go` skeletons and boilerplate on `router/free` and only escalate to Codex/Frontier on compile or test failure.
- [x] **M27.3 · Background Repo & Quality Steward:** Scheduled/on-demand `llm-router` steward that runs `ShadowJudge` + `eval` + provider health checks using only `router/free` and `ollama:gemma4:*`.
- [x] **M27.4 · Client Integration & Automatic Delegation:** Wire Codex, Claude Code, and ADW workflows to automatically delegate eligible bounded work before the frontier model processes it.

## Milestone 28 — Era 13: Closed-Loop Free-Tier Routing & Self-Healing

- [x] **M28.1 · Task-Aware Auto-Offload Policy Engine:** Automatically classify incoming `offload_llm` / proxy requests by complexity and route bounded tasks (`summarize`, `classify`, `extract`, `log_trim`, `commit_msg`) strictly to `router/free` or `ollama:gemma4:*` with zero paid fallback unless explicitly overridden.
- [x] **M28.2 · Free-Pool Quota & Cooldown Auto-Rebalancer:** Monitor per-provider 429s/cooldowns and automatically shift traffic across `groq`, `nvidia`, `cloudflare`, `cohere`, and `ollama` without manual intervention.
- [x] **M28.3 · End-to-End Free-Token Verification & Live Smoke Suite:** Add `llm-router smoke --free-only` to verify every configured free/local provider, `offload_llm` task, and control-plane endpoint end-to-end.
- [x] **M28.4 · Real-Workload Savings Verification:** Replay representative development workflows to measure actual free-cloud vs. local vs. paid tokens, delegation coverage, and zero unauthorized paid fallback.

## Milestone 29 — Era 14: Live Request-Path Wiring

- [x] **M29.1 · Live Policy & Rebalancer Wiring:** Wire `EnforceFreeOnlyPolicy` into `internal/router/engine.go` and `RebalanceFreeCandidates` into `internal/proxy/free_pool.go`.
- [x] **M29.2 · Live `ShadowJudge` & Budget Alert Hooks:** Trigger `ShadowJudge.SampleAndEvaluate` on `5%` of live free-pool responses and `SendWebhookAlert` on `budget.Guard` `soft_warn_pct`.
- [x] **M29.3 · Async VRAM Poller (`PreferWarmOllamaModels`):** Background 15s `/api/ps` cache in `proxy.Server` for zero-overhead warm-VRAM Gemma 4 preference.

## Milestone 30 — Era 14: Persistent Control Plane & Dashboard v2

- [x] **M30.1 · Persistent Control-Plane State & Config Diff:** Persist `/admin/provider/toggle` overrides across restarts (SQLite `control_overrides`) and expose `GET /admin/config/diff`.
- [ ] **M30.2 · Interactive Routing Playground in `/dashboard`:** Dry-run any `(model, task, privacy, tools)` tuple via `POST /api/dashboard/simulate` to inspect target, fallback chain, and cost tier.
- [ ] **M30.3 · Live Request Trace Drawer & Paid-Leak Drilldown:** Clickable request inspector in `/dashboard` showing cache miss reason, latency breakdown, and one-click free-only rule generator.

## Milestone 31 — Era 15: Semantic Cache v2 & Tail-Latency Elimination

- [ ] **M31.1 · Local Hybrid L2 Semantic Cache:** Zero-config local embeddings/trigram+cosine L2 cache for `summarize`/`classify`/`explain` targeting `>25%` cache hit rate.
- [ ] **M31.2 · Prompt Canonicalization & Per-Task Cache Telemetry:** Strip volatile timestamps/UUIDs before L1/L2 hashing and expose per-task hit rates in `/dashboard`.
- [ ] **M31.3 · TTFT Speculative Hedging:** Hedge stalled free-cloud requests (`>2.5s` TTFT) to the fastest healthy free/local backup to slash p95 from `17s` to `<3s`.

## Milestone 32 — Era 15: Closed-Loop Quality Ratchet & Model Discovery

- [ ] **M32.1 · Built-in Scheduled Steward Loop:** Optional 6h background steward inside `llm-router` running `eval` + `ShadowJudge` summaries and auto-demoting degraded models.
- [ ] **M32.2 · Auto-Discovery & Deprecation (`ollama` + Free Cloud):** Poll `/api/tags` and provider `/models` to detect new local Gemma/Qwen models or retired cloud IDs.
- [ ] **M32.3 · Quality-Weighted Thompson Sampling:** Feed `eval_runs` pass rate into `internal/proxy/bandit.go` so routing optimizes `(quality * headroom) / latency`.

## Milestone 33 — Era 16: Zero-Friction Multi-Client & MCP Gateway

- [ ] **M33.1 · Unified MCP Gateway (`offload_llm` + `draft_and_verify` + `ceremony`):** Expose all free-tier workflows over one resilient MCP server with live savings counters.
- [ ] **M33.2 · One-Command Client Auto-Wiring (`llm-router wire --all`):** Auto-detect and wire Codex CLI, Claude Code, Cursor, and ADW with reversible snapshots and drift checks.
- [ ] **M33.3 · Transparent Pre-Flight Context Compression Proxy:** Compress oversized tool/log messages on `router/free` when `X-Router-Compress: auto` is set.

## Milestone 34 — Era 16: Fleet Observability, Chaos Testing & Releases

- [ ] **M34.1 · Cross-Repo Savings Ledger & Weekly Digest:** Aggregate savings per repo/project with `llm-router report --weekly`.
- [ ] **M34.2 · Chaos & Fault-Injection Regression Suite:** `httptest` chaos tests for `429` storms, `502`s, stalled SSE streams, and Ollama restarts—asserting zero unauthorized paid fallback.
- [ ] **M34.3 · Single-Binary Release Pipeline & `doctor --strict`:** GitHub Release workflow (Windows/Linux/macOS + SHA256) and strict production readiness gate.

[Eras 14-16 Architecture Blueprint](docs/architecture/LLRP-Blueprint-Eras-14-16.md)

[Implementation blueprint](docs/architecture/LLRP-Blueprint-Free-Cloud-Routing-Expansion.md)
