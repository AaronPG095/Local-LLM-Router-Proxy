# ADR-003: Budget Guardrails and the `never_downgrade` Invariant

## Status
Accepted

## Context
Hard token/cost caps protect limited frontier quotas, but silently downgrading a complex reasoning or architecture request to a small local model can cause subtle bugs or wasted agent loops.

## Decision
1. **Two-Tier Budget Thresholds:** Each scope (`session`, `project_daily`) tracks tokens and estimated USD cost in SQLite `budget_usage`.
   - At `soft_warn_pct` (default `0.80`), the proxy injects `X-Router-Budget-Warning` without blocking.
   - At `100%`, `hard_action` triggers either `"block"` (HTTP `429`) or `"downgrade"` (reroute to `downgrade_target`).
2. **`never_downgrade` Invariant:** Any request marked `X-Router-Tier: frontier`, using a frontier model alias, or carrying reasoning parameters (`generationConfig.thinkingConfig` in Gemini, `reasoning_effort` in OpenAI) MUST NEVER be silently downgraded. If a budget with `hard_action: "downgrade"` is exceeded for such a request, the proxy MUST fail closed with HTTP `429`.
3. **Per-attempt admission:** Before dispatch, SQLite checks settled usage and outstanding estimates atomically. Provider TPM and TPD also include outstanding estimates. The configured downgrade target can bypass its own downgrade threshold, while any blocking threshold still applies. Estimates use the outbound payload and its output limit, with a bounded default when the request omits a limit.
4. **Settlement:** Successful attempts replace the estimate with reported usage, or charge the estimate if usage is absent. Failed and cancelled attempts release estimates and charge any reported usage. After one hour, SQLite admission excludes the estimate. A still-open attempt can settle its actuals while its row remains. Startup clears expired rows, and project-day settlement uses the UTC day of admission.

## Consequences
- Routine mechanical requests degrade gracefully to local Ollama when budgets are exhausted.
- High-reasoning requests fail loudly rather than silently producing degraded output.
