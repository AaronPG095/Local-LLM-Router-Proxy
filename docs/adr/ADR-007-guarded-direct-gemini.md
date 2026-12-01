# ADR-007 — Guarded direct Gemini

The verified-free profile can prefer Gemini 3.1 Flash-Lite for eligible classification. The dedicated project must remain on the Gemini API Free tier with billing unlinked.

The router uses read-only Google OAuth for key lookup, project-number resolution, and billing status. It verifies all three against the configured project before every generation, and requires an explicit false billing flag and an empty billing account. Billing state is never cached. The generation request uses only the saved Gemini API key with a fixed Google endpoint. OAuth tokens and API keys are withheld from logs and redirects.

The request uses bounded synthetic-compatible plain text without tools, retrieval, or streaming. Model and exact label validation precede returning a result. Ineligible credentials, provider rate limits, and invalid labels fall through to already verified alternatives. An ambiguous generation transport failure stops cloud retries. Provider-side billing remains the enforcement point, so keep billing unlinked on this dedicated project.
