package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// OTLPExporter emits gen_ai.* spans over OTLP/HTTP JSON without external SDK dependencies.
type OTLPExporter struct {
	endpoint string
	client   *http.Client
}

// NewOTLPExporter creates an OTLP/HTTP JSON exporter for the given endpoint.
// Returns nil when endpoint is empty.
func NewOTLPExporter(endpoint string) *OTLPExporter {
	ep := strings.TrimSpace(endpoint)
	if ep == "" {
		return nil
	}
	return &OTLPExporter{
		endpoint: ep,
		client:   &http.Client{Timeout: 2 * time.Second},
	}
}

// Emit sends a span asynchronously without blocking the request path.
func (e *OTLPExporter) Emit(rec storage.RequestLog) {
	if e == nil || e.endpoint == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = e.EmitSync(ctx, rec)
	}()
}

// EmitSync marshals rec into an OTLP/HTTP JSON ExportTraceServiceRequest and posts it.
func (e *OTLPExporter) EmitSync(ctx context.Context, rec storage.RequestLog) error {
	if e == nil || e.endpoint == "" {
		return nil
	}
	payload := buildOTLPPayload(rec)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal otlp payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build otlp request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("post otlp span: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("otlp endpoint returned status %d", resp.StatusCode)
	}
	return nil
}

type otlpAnyValue struct {
	StringValue *string  `json:"stringValue,omitempty"`
	IntValue    *string  `json:"intValue,omitempty"`
	DoubleValue *float64 `json:"doubleValue,omitempty"`
}

type otlpKeyValue struct {
	Key   string       `json:"key"`
	Value otlpAnyValue `json:"value"`
}

func strAttr(k, v string) otlpKeyValue {
	return otlpKeyValue{Key: k, Value: otlpAnyValue{StringValue: &v}}
}

func intAttr(k string, v int64) otlpKeyValue {
	s := strconv.FormatInt(v, 10)
	return otlpKeyValue{Key: k, Value: otlpAnyValue{IntValue: &s}}
}

func floatAttr(k string, v float64) otlpKeyValue {
	return otlpKeyValue{Key: k, Value: otlpAnyValue{DoubleValue: &v}}
}

func buildOTLPPayload(rec storage.RequestLog) map[string]any {
	traceID := randomHex(16)
	spanID := randomHex(8)
	endNs := rec.TsUTC * 1_000_000
	if endNs <= 0 {
		endNs = time.Now().UTC().UnixNano()
	}
	startNs := endNs - rec.TotalMs*1_000_000
	if startNs > endNs || startNs <= 0 {
		startNs = endNs
	}

	statusCode := 1 // STATUS_CODE_OK
	if rec.StatusCode >= 400 {
		statusCode = 2 // STATUS_CODE_ERROR
	}

	attrs := []otlpKeyValue{
		strAttr("gen_ai.system", rec.RoutedProvider),
		strAttr("gen_ai.request.model", rec.RequestedModel),
		strAttr("gen_ai.response.model", rec.RoutedModel),
		intAttr("gen_ai.usage.input_tokens", rec.PromptTokens),
		intAttr("gen_ai.usage.output_tokens", rec.CompletionTokens),
		intAttr("http.response.status_code", int64(rec.StatusCode)),
		strAttr("llm_router.cache_status", rec.CacheStatus),
		floatAttr("llm_router.saved_cost_usd", rec.SavedCostUSD),
		intAttr("llm_router.fallback_attempts", int64(rec.FallbackAttempts)),
	}

	return map[string]any{
		"resourceSpans": []map[string]any{
			{
				"resource": map[string]any{
					"attributes": []otlpKeyValue{
						strAttr("service.name", "local-llm-router-proxy"),
					},
				},
				"scopeSpans": []map[string]any{
					{
						"scope": map[string]any{
							"name": "local-llm-router-proxy",
						},
						"spans": []map[string]any{
							{
								"traceId":           traceID,
								"spanId":            spanID,
								"name":              "llm.request",
								"kind":              3, // SPAN_KIND_CLIENT
								"startTimeUnixNano": strconv.FormatInt(startNs, 10),
								"endTimeUnixNano":   strconv.FormatInt(endNs, 10),
								"attributes":        attrs,
								"status": map[string]any{
									"code": statusCode,
								},
							},
						},
					},
				},
			},
		},
	}
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
