# Free provider eligibility

The desktop router uses the verified-free profile. Separate API generation requires positive evidence of zero additional charges.

| Credential | Evidence and status |
| --- | --- |
| OpenRouter | The saved key reported Free tier and a $0 credit cap. The workspace was checked for upstream provider keys. Requests pin a `:free` model and apply a zero price ceiling. The router validates the result, reported cost, and absence of BYOK. |
| Gemini | A free-tier Gemini request previously succeeded. Direct activation requires a Google Cloud identity that can tie the saved key to its project and read that project's billing status. The desktop has no configured application-default Google Cloud identity. [Key lookup](https://docs.cloud.google.com/api-keys/docs/reference/rest/v2/keys/lookupKey) · [Billing status](https://docs.cloud.google.com/billing/docs/reference/rest/v1/projects/getBillingInfo) |
| Groq | A free-tier request previously succeeded. I found no documented request-level price ceiling or key-backed check that establishes the account remains on the Free tier. [Groq billing FAQ](https://console.groq.com/docs/billing-faqs) |
| Mistral | Earlier tests of Codestral and Mistral Small returned HTTP 402 with pay-as-you-go off. Model access and a durable free-only gate remain unverified. [Mistral subscriptions](https://docs.mistral.ai/admin/billing-usage/subscriptions) |
| OpenAI and Anthropic | Direct API routes lack a verified zero-charge path for the saved keys. Subscription chat and API access use separate billing. [OpenAI billing](https://help.openai.com/en/articles/9039756-managing-billing-for-chatgpt-and-the-api-platform) · [Claude billing](https://support.claude.com/en/articles/9876003-why-is-claude-api-usage-billed-separately-from-my-paid-claude-plan) |
| Ollama | The desktop uses the dedicated loopback process started with cloud disabled. It serves ordinary traffic and local fallback. |

## Initial classification order

On November 30, 2026, the canary used three synthetic support tickets labelled shipping, billing, and account. Passing outputs matched the exact label and reported $0 with BYOK off.

| Order | Model | Result | Median generation latency |
| --- | --- | --- | --- |
| 1 | NVIDIA Nemotron 3.5 Super VL `:free` | 3/3 correct | 1.27 s |
| 2 | Recursive Flint v1.0 `:free` | 3/3 correct | 2.67 s |

Baidu ERNIE passed one case, Particle passed two, and Gemma 4 31B returned 429 on its first case. Baidu and Particle also returned 429 during the run. The order uses results from this small canary and can be revisited as provider availability changes. [OpenRouter free models and quotas](https://openrouter.ai/collections/free-models)
