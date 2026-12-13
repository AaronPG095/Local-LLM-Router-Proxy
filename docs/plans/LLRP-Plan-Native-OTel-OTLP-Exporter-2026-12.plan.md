---
title: Plan - Feature: Native OTel OTLP Exporter
ticket: local://LLRP:LLRP-Plan-Native-OTel-OTLP-Exporter-2026-12
status: shipped
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Native-OTel-OTLP-Exporter-2026-12
agent: Gemini
branch: feat/m17-3-otel-otlp-exporter
worktree: Local-LLM-Router-Proxy
startedAt: 2026-12-13
reviewedBy: Gemini
reviewVerdict: warn
reviewSession: research-0c124535
reviewProvenance: session-id
baseBranch: main
reviewFingerprint: 31d69dc855bb10f7c350566a26f49db3635e539046e1680060f151c372e63783
pr: https://github.com/AaronPG095/Local-LLM-Router-Proxy/pull/55
---
# Native OTel OTLP Exporter

## Summary

Implement M17.3: add `telemetry.otlp_endpoint` config support and a zero-dependency OTLP/HTTP JSON span exporter (`internal/telemetry/otlp.go`) emitting `gen_ai.*` attributes from `Recorder.Record` without blocking request paths.

## Context

- `internal/config/config.go` defines `TelemetryConfig`.
- `internal/telemetry/recorder.go` already dual-writes `storage.RequestLog` to SQLite and JSONL.

## Open questions

None

## Acceptance criteria

- [x] AC1: `TelemetryConfig.OTLPEndpoint` is configurable via YAML. verified: TelemetryConfig.OTLPEndpoint present in internal/config/config.go
- [x] AC2: `OTLPExporter` emits valid OTLP/HTTP JSON `ExportTraceServiceRequest` payloads with `gen_ai.*` attributes and is wired into `Recorder` and `cmd/router/main.go`. verified: OTLPExporter wired into Recorder and cmd/router/main.go
- [x] AC3: `go test -v ./...` and `go build` pass, and `ROADMAP.md` M17.3 is checked off. verified: go test ./... and go build passed; ROADMAP.md M17.3 checked

## Steps

- [x] Add `OTLPEndpoint` to `TelemetryConfig` in `internal/config/config.go` (AC1)
- [x] Create `internal/telemetry/otlp.go`, wire into `internal/telemetry/recorder.go` and `cmd/router/main.go` (AC2)
- [x] Add `internal/telemetry/otlp_test.go`, run `go test -v ./...` and `go build`, and check off M17.3 in `ROADMAP.md` (AC3)

## Risks

- Slow or unreachable OTLP collector blocking proxy requests; mitigated by async non-blocking `Emit` with a `2s` HTTP client timeout.

## Out of scope

- gRPC OTLP transport or external OpenTelemetry Go SDK dependencies.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
- 2026-12-13 11:54 UTC, Gemini (review: warn): OTLPExporter payload, otlpMu locking, and main.go wiring verified; deeper attribute/status assertions in otlp_test.go noted. [reviewer: research-0c124535]
