# Local LLM Router & Semantic Cache Proxy

A standalone, local-first **Smart Model Router & Semantic Cache Proxy** written in Go (`modernc.org/sqlite` pure-Go SQLite, zero CGO). It sits between local dev tools / coding agents and LLM providers to reduce frontier token consumption via rule-based routing, exact + opt-in semantic caching, fallback chains, and per-session/per-project budget guardrails — while keeping SSE streaming fast and transparent.

## Upstream API Priority
1. **Gemini Native API:** `/v1beta/models/{model}:generateContent` & `:streamGenerateContent?alt=sse`
2. **OpenAI / Codex:** `/v1/chat/completions` (OpenAI + local Ollama) and `/v1/responses` *(Milestone 2)*
3. **Anthropic / Claude:** `/v1/messages` *(Milestone 2)*
4. **Local Ollama:** `http://127.0.0.1:11434/v1` for mechanical sub-tasks and local embeddings

## Quickstart

```powershell
# 1. Copy example config and set your API keys
cp router.config.example.yaml router.config.yaml
$env:GEMINI_API_KEY = "your-key"

# 2. Build and run
go build -o bin/llm-router.exe ./cmd/router
go build -o bin/llm-router-mcp.exe ./cmd/router-mcp
.\scripts\start-proxy.ps1
```

On Windows, run `.\scripts\setup-credentials.ps1` to store provider keys with Windows DPAPI.
The router loads saved keys at startup, and environment variables take precedence.
Run setup again to rotate one key. Press Enter at every other prompt to keep those keys.

Run `bin/llm-router.exe doctor` for free-pool eligibility, credential presence, and local fallback readiness. Use `--strict` to exit non-zero when a check warns or fails, `--json` for machine-readable output, `--config` to select a YAML file, and `--credential-store` to override the Windows credential store. Doctor reads cooldowns and quota headroom from the running router's loopback metrics endpoint when available.

`server.max_fallback_attempts` caps inference attempts per request, including the first attempt. It defaults to four. Attested free providers can set `trial_expires_at` to an RFC3339 timestamp or a date (`YYYY-MM-DD`, midnight UTC at the start of that date). Doctor reports expired entries as `trial_expired`.

`bin/llm-router.exe stats` shows estimated savings. For virtual aliases without explicit model pricing, `telemetry.baseline_pricing_per_1m` sets the comparison rates in USD per million tokens. An omitted or all-zero setting uses `input: 3.00`, `output: 15.00`, and `cached_input: 0.30`.

- Health check: `GET http://127.0.0.1:8787/healthz`
- Live metrics (`TokenHUD`-compatible): `GET http://127.0.0.1:8787/metrics/summary`
- Cache invalidation: `DELETE http://127.0.0.1:8787/cache` (optional `?namespace=...`)
- Cache control headers: `X-Router-Cache: bypass | force`, `X-Router-Semantic-Cache: allow`
- Universal Antigravity MCP + Codex/Claude/Gemini CLI setup: [docs/WORKFLOW_INTEGRATION.md](./docs/WORKFLOW_INTEGRATION.md)
- Verified client matrix & live benchmark results: [docs/CLIENT_MATRIX.md](./docs/CLIENT_MATRIX.md)
- Optional Windows user-logon startup task: `.\scripts\install-startup.ps1` (remove with `-Uninstall`)
- Adding new free providers: [docs/PROVIDER_ONBOARDING_PLAYBOOK.md](./docs/PROVIDER_ONBOARDING_PLAYBOOK.md) & `.\scripts\add-provider.ps1`

## Free cloud classification

Set `free_cloud.openrouter_classify_models` to an ordered list of pinned OpenRouter `:free` models. Existing single-model configurations can continue using `free_cloud.openrouter_model`. The router tries the configured candidates in order within one time limit. Use a Free-tier OpenRouter key with a $0 credit cap and a workspace without custom upstream provider keys. The router loads `OPENROUTER_API_KEY` from the environment or the encrypted Windows store. Keep loopback, cloud-disabled Ollama as the default route. See the [provider eligibility and model checks](docs/FREE_PROVIDER_ELIGIBILITY.md).

For short, non-sensitive text, call `offload_llm` with:

```json
{"task":"classify","prompt":"The parcel arrived.","labels":["billing","shipping"],"allow_free_cloud":true}
```

HTTP clients can send `X-Router-Free-Cloud: allow`, `X-Router-Task: classify`, and `X-Router-Classify-Labels: ["billing","shipping"]` with a non-streaming `router/local` chat request containing one user message. `X-Router-Privacy: local` takes priority. The router checks the key's $0 cap and requires zero upstream prices for each cloud request. If OpenRouter rejects the request, reaches its own quota, or returns an unverifiable classification, the router uses Ollama. Check `X-Router-Provider` or the MCP result to see which one answered.

Set `free_cloud.verified_only: true` to restrict generic generation to loopback across all protocols, even if a remote provider appears in a route or budget downgrade. With automatic routing disabled, cloud tasks require explicit opt-in. This profile uses a separate exact cache namespace and disables semantic embedding requests.

Set `free_cloud.automatic: true` with the verified-only profile to use eligible free models for tasks marked `privacy: "non_sensitive"` in MCP. There is no separate cloud toggle for these requests. Configure ordered model lists in `free_cloud.openrouter_task_models` for `summarize` and `extract`. Classification uses the existing ordered classifier list. Use `fields` for extraction and `labels` for classification. Mark private work `privacy: "local"`. Automatic routing is an offload call by the host client. The router leaves protected frontier work on the host's normal workflow.

```json
{"task":"extract","privacy":"non_sensitive","prompt":"The green bicycle arrives Friday.","fields":["item","delivery_day"]}
```

For short non-sensitive classification, set `free_cloud.gemini_project` to a dedicated Gemini API Free-tier
project ID whose Cloud Billing account is unlinked. Authorize a dedicated [Desktop app OAuth client](https://developers.google.com/identity/protocols/oauth2/native-app)
with only `https://www.googleapis.com/auth/cloud-platform.read-only` and
`https://www.googleapis.com/auth/cloud-billing.readonly`. On Windows, import the resulting `authorized_user` credentials locally with
`scripts/setup-credentials.ps1 -GeminiOAuthFile <adc-json>` and remove the temporary ADC file after the encrypted
import succeeds. The existing Gemini API key is used for generation. The router checks the key's project and
billing state before each classification and falls back when it cannot verify both. Keep billing unlinked on that
project so Google enforces free-tier use.

## Benchmark & Proof Harness
Run the reproducible benchmark comparing Direct frontier calls vs. Proxied (Routed + L1/L2 Cached) calls:

```powershell
go run ./bench
```

Run the deterministic versioned synthetic workload ratchet gate used in CI:

```powershell
go run ./bench -replay-gate
```

## Documentation
- [ROADMAP.md](./ROADMAP.md) — Phased milestones (M0 → M3) and current progress
- [ARCHITECTURE.md](./ARCHITECTURE.md) — Streaming mechanics, cache invariants, and telemetry contract
- [AGENTS.md](./AGENTS.md) — AI development process and verification gates
- [docs/adr/](./docs/adr/) — Architecture Decision Records
