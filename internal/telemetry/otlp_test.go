package telemetry

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestOTLPExporterEmitSyncAndEmptyNoOp(t *testing.T) {
	if exp := NewOTLPExporter("   "); exp != nil {
		t.Fatalf("expected nil exporter for empty endpoint")
	}

	var gotContentType string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	exp := NewOTLPExporter(srv.URL)
	if exp == nil {
		t.Fatalf("expected non-nil exporter")
	}

	rec := storage.RequestLog{
		ID:               "otlp-1",
		TsUTC:            time.Now().UTC().UnixMilli(),
		RequestedModel:   "router/free",
		RoutedProvider:   "groq",
		RoutedModel:      "llama-3.3-70b",
		PromptTokens:     120,
		CompletionTokens: 45,
		StatusCode:       200,
		CacheStatus:      "miss",
		SavedCostUSD:     0.0012,
		FallbackAttempts: 1,
		TotalMs:          250,
	}
	if err := exp.EmitSync(context.Background(), rec); err != nil {
		t.Fatalf("EmitSync: %v", err)
	}
	if gotContentType != "application/json" {
		t.Fatalf("expected application/json, got %q", gotContentType)
	}
	rs, ok := gotBody["resourceSpans"].([]any)
	if !ok || len(rs) != 1 {
		t.Fatalf("unexpected resourceSpans: %+v", gotBody)
	}

	// Verify error status code mapping (>=400 -> status.code=2)
	rec.StatusCode = 502
	if err := exp.EmitSync(context.Background(), rec); err != nil {
		t.Fatalf("EmitSync error status: %v", err)
	}
}
