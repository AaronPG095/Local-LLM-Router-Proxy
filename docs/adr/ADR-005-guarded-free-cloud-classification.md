# ADR-005 — Guarded free cloud classification

## Status

Accepted for the classification pilot.

## Decision

- The route is disabled by default. An explicit per-request opt-in allows short, non-sensitive text classification against a bounded list of labels. A local privacy requirement always takes precedence.
- The router constructs a fresh request for one pinned OpenRouter `:free` model. It uses its own locally loaded credential and the official OpenRouter API endpoint. It verifies the exact credential's free-tier status and zero key cap before submitting generation with a zero maximum prompt, completion, and request price.
- Use a workspace without upstream provider keys. Those keys can create charges at the upstream provider outside OpenRouter's credit cap. The activation check includes inspecting the workspace's provider key settings.
- The provider enforces its free-tier quota. An unverifiable key, rate limits, and unverified results bypass or end the cloud attempt.
- The router accepts a cloud result only when the model, reported zero cost, no upstream key usage, and exact classification label pass validation. Failed pilot requests can fall back only to loopback Ollama. Pilot calls bypass the shared cache so it cannot stand in for validation or attribute an old result to the current provider.
- Live activation requires a synthetic classification pass on the pinned model. Existing subscription clients continue to use their native sign-in.

## Ranked classifiers

An operator can configure a ranked list of pinned free classifiers. The proxy checks the same zero-capped credential once for the chain and sends the same zero-price constraints for each model. A provider error such as 429 or an invalid label can fall through. An ambiguous transport failure, a missing or nonzero cost on a successful response, a BYOK result, or a different model ends cloud dispatch. One deadline covers the key check and all attempts. Ollama handles failure of the eligible chain.

## Automatic bounded text tasks

Automatic routing requires a configured task and an unambiguous non-sensitive data designation. Task names alone do not establish data sensitivity. Local privacy takes precedence over conflicting header values and frontier-protected work bypasses cloud offload. Classification keeps its label contract, summarization uses bounded plain text, and extraction requires exactly the requested named fields with string or null values. All supported tasks use the ranked zero-price dispatcher. Invalid cloud output falls through to the next eligible model or Ollama. An invalid local extraction returns a task error.
