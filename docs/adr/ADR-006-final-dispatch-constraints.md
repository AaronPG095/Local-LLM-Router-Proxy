# ADR-006 — Final dispatch constraints

## Decision

The proxy filters the complete candidate list after budget downgrade and fallback selection for each generation protocol. Private requests retain loopback OpenAI-compatible targets and local authentication. The client checks the resolved address before connecting and refuses redirects. Private requests disable semantic cache lookups so an embedding server cannot receive private input. Empty private routes fail closed.

Provider cooldown and configured request limits are checked and reserved atomically immediately before each attempt. Transport failures consume a reservation. A provider that returns 429 or 529 is cooled down before evaluating the next candidate, even if the next candidate names a different model from the same provider. If every candidate is blocked, the proxy returns an error without sending a request. If an eligible provider already returned a retryable response and no other candidate can be sent, return that original response.

These rules apply to the shared generation fallback path. Free-cloud eligibility and provider-specific billing enforcement are tracked separately in the expansion blueprint.

## Verified-free profile

When `free_cloud.verified_only` is enabled, all generic generation uses the loopback dispatch boundary. The configured local default can serve a request when no selected route is eligible and the request allows downgrade. An ineligible primary with a never-downgrade decision fails closed. Semantic embedding calls are disabled in this profile. Exact cache remains available for local primaries. Routes with an ineligible primary bypass the cache to keep a fallback result from being attributed to that primary.

Explicit cloud opt-in reaches the guarded OpenRouter classifier independently of the generic handler. The verified-free profile requires a local fallback before dispatching the cloud request. The adapter keeps its fixed official endpoint, pinned free model, router credential, zero-cap and zero-price checks, and workspace prerequisite. New cloud providers require equivalent provider-specific verification before entering the verified-free route.
