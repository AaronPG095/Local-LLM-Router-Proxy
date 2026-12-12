# Client Integration Matrix

This document records verified MCP and native proxy protocol support for `Local-LLM-Router-Proxy`, along with privacy/fallback guarantees and live synthetic benchmark results.

## Supported Clients & Protocols

| Client | Integration Mode | Endpoint / Transport | Key Features Verified | Privacy & Fallback Notes |
| :--- | :--- | :--- | :--- | :--- |
| **Antigravity IDE** | stdio MCP (`bin/llm-router-mcp.exe`) | `offload_llm`, `router_metrics`, `router_cache_purge`, `codex_exec` | Auto-starts `llm-router.exe` detached (`CREATE_NO_WINDOW`) on startup/tool calls; supports `privacy="local"`, `privacy="non_sensitive"` + `allow_free_cloud=true`, and `codex_exec` (read-only default, strips `OPENAI_BASE_URL`) | `privacy="local"` is fail-closed (never leaves loopback); `non_sensitive` routes through verified `$0` cloud models and falls back to local Ollama on cooldown/error |
| **Codex CLI** | Native Proxy + Native ChatGPT Login | `/v1/responses` (proxy) or `codex exec` (native login) | OpenAI Responses API SSE adapter for mechanical offload; native `codex login` (ChatGPT) works when `OPENAI_BASE_URL` is stripped | Native subscription sign-ins remain isolated; proxy never extracts or replays ChatGPT OAuth tokens |
| **Claude Code** | Native Proxy | `/v1/messages` | Anthropic Messages API with SSE framing, `cache_control: {"type": "ephemeral"}` prefix booster, and rune-safe old-tool-output trimming | Respects `X-Router-Privacy: local`, `never_downgrade`, and pre-first-byte `429`/`529` fallback chains |
| **Gemini CLI / Google GenAI SDK** | Native Proxy | `/v1beta/models/{model}:generateContent` & `:streamGenerateContent?alt=sse` | Zero-buffering SSE, `usageMetadata` extraction, `thinkingConfig` detection, and ADR-007 guarded free-tier classification | Free-tier Gemini routing requires explicit opt-in and uncached OAuth billing verification |

## Codex Astra escalation

For a demanding review, call `codex_exec` with `model` set to `gpt-6.3-astra` and `reasoning_effort` set to `medium`.

```json
{
  "prompt": "Review the current changes for correctness regressions.",
  "model": "gpt-6.3-astra",
  "reasoning_effort": "medium"
}
```

Each omitted field inherits its setting from `~/.codex/config.toml`.

## Privacy & Attribution Guarantees

- **Fail-closed local privacy:** `X-Router-Privacy: local` (or MCP `privacy="local"`) blocks all non-loopback dispatch, including after budget downgrades and fallback selection.
- **Route skip attribution:** `X-Router-Skip-Reasons` explains why higher-priority routes or providers were skipped (e.g., cooldown, privacy, ineligible model).
- **Cache producer attribution:** `X-Router-Cache-Producer` identifies the provider/model that originally produced a cached response on L1/L2 cache hits.

## Live Synthetic Benchmark (`go run ./bench -live`)

Observed against `http://127.0.0.1:8787` with local Ollama (`127.0.0.1:11434`) and OpenRouter `:free` enabled:

| Case | Status | Provider | Model | Cache | Producer | Skip Reasons | Latency |
| :--- | ---: | :--- | :--- | :--- | :--- | :--- | ---: |
| `classify-shipping` | 200 | `openrouter` | `nvidia/nemotron-3.5-super-vl:free` | | | | 1251ms |
| `classify-billing` | 200 | `openrouter` | `nvidia/nemotron-3.5-super-vl:free` | | | | 1001ms |
| `classify-account` | 200 | `openrouter` | `nvidia/nemotron-3.5-super-vl:free` | | | | 956ms |
| `summarize-non-sensitive` | 200 | `openrouter` | `nvidia/nemotron-3.5-super-vl:free` | | | | 1882ms |
