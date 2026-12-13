package proxy

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestRankEligibleShadowScoresHeadroomAndLatency(t *testing.T) {
	tracker := NewProviderTracker()
	tracker.RecordModelSuccess("groq", "llama-3.1-8b-instant", 1800*time.Millisecond)
	tracker.RecordModelSuccess("nvidia", "llama-3.1-8b-instant", 200*time.Millisecond)

	cands := []router.RouteTarget{
		{Provider: "groq", Model: "llama-3.1-8b-instant"},
		{Provider: "nvidia", Model: "llama-3.1-8b-instant"},
	}
	p20, p95 := 20.0, 95.0
	health := map[string]ProviderHealth{
		"groq":   {MaxRPD: 100, DayHeadroomPct: &p20},
		"nvidia": {MaxRPD: 100, DayHeadroomPct: &p95},
	}

	dec := RankEligibleShadow(cands, "classify", 500, health, tracker)
	if !dec.Differs || dec.Top.Provider != "nvidia" {
		t.Fatalf("expected shadow to prefer nvidia, got %+v", dec)
	}
	if dec.PredictedLatencyDeltaMs != 1600 {
		t.Fatalf("expected 1600ms predicted delta, got %d", dec.PredictedLatencyDeltaMs)
	}
}

func TestShadowRouteLogsWithoutDuplicateUpstreamOrPromptText(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	t.Setenv("NVIDIA_API_KEY", "nv_test")

	var upstreamCalls atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":5,"completion_tokens":2}}`)
	}))
	defer up.Close()

	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"groq":   {Type: "openai_compatible", BaseURL: up.URL, APIKeyEnv: "GROQ_API_KEY", MaxRPD: 100},
			"nvidia": {Type: "openai_compatible", BaseURL: up.URL, APIKeyEnv: "NVIDIA_API_KEY", MaxRPD: 100},
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma4:e4b"},
		FreeCloud: config.FreeCloudConfig{
			AttestedProviders: []config.AttestedFreeProviderConfig{
				{Name: "groq", BaseURL: up.URL, APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true, Models: []string{"llama-3.1-8b-instant"}},
				{Name: "nvidia", BaseURL: up.URL, APIKeyEnv: "NVIDIA_API_KEY", NoBillingAttested: true, Models: []string{"llama-3.1-8b-instant"}},
			},
		},
	}
	tmpDir := t.TempDir()
	store, err := storage.Open(filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rec, _ := telemetry.NewRecorder(store, "")
	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	srv.tracker.RecordModelSuccess("groq", "llama-3.1-8b-instant", 2000*time.Millisecond)
	srv.tracker.RecordModelSuccess("nvidia", "llama-3.1-8b-instant", 150*time.Millisecond)

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"router/free-fast","messages":[{"role":"user","content":"SECRET_PROMPT_MARKER"}]}`)))
	req.Header.Set("X-Router-Task", "classify")
	w := httptest.NewRecorder()
	srv.handleOpenAIChat(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d %s", w.Code, w.Body.String())
	}
	if upstreamCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 upstream call (no duplicate shadow call), got %d", upstreamCalls.Load())
	}
	sum, err := store.GetShadowSummary(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if sum.TotalSamples != 1 || sum.DiffCount != 1 {
		t.Fatalf("expected 1 shadow sample with 1 diff, got %+v", sum)
	}
	if strings.Contains(w.Body.String(), "SECRET_PROMPT_MARKER") {
		t.Fatal("unexpected prompt marker in response")
	}
}
