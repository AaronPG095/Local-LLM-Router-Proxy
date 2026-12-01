# Provider Onboarding Playbook

This playbook captures the operational lessons from onboarding **Groq**, **NVIDIA NIM**, **Cloudflare Workers AI**, **Cohere Trial**, **Gemini Direct**, and **OpenRouter `:free`**.

## 1. Eligibility & Billing Guardrails (`ADR-008`)
- **No-card rule:** Only add providers to `free_cloud.attested_providers` when the account has **no credit card / no pay-as-you-go billing** enabled.
- **HTTP `402` (Payment Required):** Treat `402` as a hard billing block. `ProviderTracker` quarantines `402` providers for **24 hours** (`billing_blocked`) and fails over to the next candidate.
- **HTTP `404` / `410` (Deprecated / EOL Model):** Providers frequently retire model IDs. `ProviderTracker` quarantines `404`/`410` models for **24 hours** (`stale_models`) and fails over automatically.

## 2. 1-Command Onboarding (Windows)
Run the onboarding wizard for any OpenAI-compatible free provider:
```powershell
.\scripts\add-provider.ps1 -Name "<provider>" -BaseURL "https://<endpoint>/v1" -APIKeyEnv "<ENV_NAME>"
```
Or store any key directly in Windows DPAPI without editing scripts:
```powershell
.\scripts\setup-credentials.ps1 -KeyName "<ENV_NAME>"
```

## 3. Model Intelligence & Quality Tiers
- **Filter non-chat models:** Always exclude `embed`, `whisper`, `guard`, `safety`, `orpheus`, `tts`, `rerank`, `moderation`, `audio`, and `image` when syncing `/models`.
- **Tier A (`router/free-fast`):** Fast mechanical tasks (`commit_msg`, `classify`, `log_trim`, `extract`).
- **Tier B (`router/free`):** Heavy coding/synthesis (`120B`/`70B`/`49B`/`32B`/`27B`/`command-a`/`flash`).
- **Tier C (`never_downgrade`):** Frontier planning and multi-file agent loops stay on your subscription.

## 4. Verification
- Probe every configured provider individually: `go run ./bench -probe-providers`
- Discover live models & run the 3-prompt `$0` canary: `go run ./bench -discover`
