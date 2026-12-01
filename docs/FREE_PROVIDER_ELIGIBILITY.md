# Free provider eligibility

The desktop router uses the verified-free profile by default. Separate API generation requires positive evidence of zero additional charges, or explicit user attestation of a no-billing-account free tier per [ADR-008](adr/ADR-008-user-attested-free-providers.md).

| Credential | Evidence and status |
| --- | --- |
| OpenRouter | The saved key reported Free tier and a $0 credit cap. The workspace was checked for upstream provider keys. Requests pin a `:free` model and apply a zero price ceiling. The router validates the result, reported cost, and absence of BYOK. |
| Gemini | The dedicated project shows Free tier and Set up billing. The newly saved key matched that project and Gemini 3.1 Flash-Lite returned HTTP 200 on a synthetic task. Persistent activation requires a read-only Google Cloud identity to check project/key ownership and billing state. [AI Studio projects](https://aistudio.google.com/projects) · [Key lookup](https://docs.cloud.google.com/api-keys/docs/reference/rest/v2/keys/lookupKey) · [Billing status](https://docs.cloud.google.com/billing/docs/reference/rest/v1/projects/getBillingInfo) |
| Groq | A free-tier request previously succeeded. I found no documented request-level price ceiling or key-backed check that establishes the account remains on the Free tier. [Groq billing FAQ](https://console.groq.com/docs/billing-faqs) |
| Mistral | Codestral and Mistral Small returned HTTP 402 with pay-as-you-go off. Current Free mode includes Vibe and Studio usage. Direct API access requires billing activation and pay-as-you-go. [Mistral usage and limits](https://docs.mistral.ai/admin/billing-usage/usage-limits/) |
| OpenAI | Direct API is eligible only if the exact organization has a verified promotional grant and cannot charge when the grant is exhausted. Confirm in Credit grants without adding an API payment method or enabling recharge. Current project spending limits are insufficient on their own because enforcement can lag. [API credit eligibility](https://help.openai.com/en/articles/20001626-api-credits-benefit-for-eligible-chatgpt-subscriptions) · [Project limits](https://help.openai.com/en/articles/9186755-managing-projects-in-the-api-platform) |
| Anthropic | Direct API remains ineligible until Console shows a grant that can run without top-ups or another billing path. Claude subscription usage is separate. [Claude billing](https://support.claude.com/en/articles/9876003-why-is-claude-api-usage-billed-separately-from-my-paid-claude-plan) |
| NVIDIA NIM | Permanently free prototyping tier (~40 RPM, no credit card required) via `https://integrate.api.nvidia.com/v1` when attested in `attested_providers` (`NVIDIA_API_KEY`). |
| SambaNova Cloud | Permanent Free Tier when no payment method is linked (~200K TPD / ~20 RPD) via `https://api.sambanova.ai/v1` when attested in `attested_providers` (`SAMBANOVA_API_KEY`). |
| Cloudflare Workers AI | Permanent 10,000 neurons/day free tier (no credit card required) via `https://api.cloudflare.com/client/v4/accounts/<ACCOUNT_ID>/ai/v1` when attested in `attested_providers` (`CLOUDFLARE_API_TOKEN`). |
| Cohere Trial | Permanently free Trial key (~1,000 calls/month, ~20 RPM, no credit card required) via `https://api.cohere.ai/compatibility/v1` when attested in `attested_providers` (`COHERE_API_KEY`). |
| Cerebras | **Excluded:** Discontinued its permanent free tier; now requires a credit card for a 30-day $5 trial. |
| Ollama | The desktop uses the dedicated loopback process started with cloud disabled. It serves ordinary traffic and local fallback. |

## Initial classification order

On November 30, 2026, the canary used three synthetic support tickets labelled shipping, billing, and account. Passing outputs matched the exact label and reported $0 with BYOK off.

| Order | Model | Result | Median generation latency |
| --- | --- | --- | --- |
| 1 | NVIDIA Nemotron 3.5 Super VL `:free` | 3/3 correct | 1.27 s |
| 2 | Recursive Flint v1.0 `:free` | 3/3 correct | 2.67 s |

Baidu ERNIE passed one case, Particle passed two, and Gemma 4 31B returned 429 on its first case. Baidu and Particle also returned 429 during the run. The order uses results from this small canary and can be revisited as provider availability changes. [OpenRouter free models and quotas](https://openrouter.ai/collections/free-models)
