---
title: Plan - Feature: Native OTel OTLP Exporter
ticket: local://LLRP:LLRP-Plan-Native-OTel-OTLP-Exporter-2026-12
status: planned
priority: 
state: 
due: 
appetite: 
version: 
impact: 
devTicketKey: LLRP:LLRP-Plan-Native-OTel-OTLP-Exporter-2026-12
agent: Gemini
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

- [ ] AC1: `TelemetryConfig.OTLPEndpoint` is configurable via YAML.
- [ ] AC2: `OTLPExporter` emits valid OTLP/HTTP JSON `ExportTraceServiceRequest` payloads with `gen_ai.*` attributes and is wired into `Recorder` and `cmd/router/main.go`.
- [ ] AC3: `go test -v ./...` and `go build` pass, and `ROADMAP.md` M17.3 is checked off.

## Steps

- [ ] Add `OTLPEndpoint` to `TelemetryConfig` in `internal/config/config.go` (AC1)
- [ ] Create `internal/telemetry/otlp.go`, wire into `internal/telemetry/recorder.go` and `cmd/router/main.go` (AC2)
- [ ] Add `internal/telemetry/otlp_test.go`, run `go test -v ./...` and `go build`, and check off M17.3 in `ROADMAP.md` (AC3)

## Risks

- Slow or unreachable OTLP collector blocking proxy requests; mitigated by async non-blocking `Emit` with a `2s` HTTP client timeout.

## Out of scope

- gRPC OTLP transport or external OpenTelemetry Go SDK dependencies.

## Notes

<Discoveries and decisions during implementation.>

## Progress log

<!-- One line per session/review, added with `ticket.mjs log` or `ticket.mjs review` -->
