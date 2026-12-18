package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestDashboardAndDashboardAPI(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compat", BaseURL: "http://127.0.0.1:11434/v1"},
			"groq":   {Type: "openai_compat", APIKeyEnv: "DASH_TEST_GROQ_KEY"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma4:e4b"},
	}
	t.Setenv("DASH_TEST_GROQ_KEY", "secret-dashboard-test")
	srv := newTestServerForReload(t, cfg)

	if err := srv.store.InsertRequestLog(context.Background(), storage.RequestLog{
		ID:             "dash-1",
		TsUTC:          time.Now().Unix(),
		RequestedModel: "router/free",
		RoutedProvider: "ollama",
		RoutedModel:    "gemma4:e4b",
		RouteRule:      "dashboard-rule",
		CacheStatus:    "l1_hit",
		StatusCode:     200,
	}); err != nil {
		t.Fatalf("InsertRequestLog: %v", err)
	}
	if err := srv.store.InsertEvalRun(context.Background(), storage.EvalRun{
		TsUTC: time.Now().Unix(), Model: "gemma4:e4b", TaskKind: "smoke", Passed: true, LatencyMs: 125,
	}); err != nil {
		t.Fatalf("InsertEvalRun: %v", err)
	}

	// GET /dashboard loopback -> 200 HTML
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for /dashboard, got %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"Local LLM Router", "/admin/reload", "/cache", "/admin/adaptive/rollback", "Model Quality vs. Cost Leaderboard", "gemma4:e4b", "Request Trace Drawer", "trace-drawer", "showTrace(r)", `document.getElementById("trace-close").addEventListener("click"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("dashboard HTML missing %q", want)
		}
	}

	// Non-loopback -> 403
	req = httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback /dashboard, got %d", w.Code)
	}

	// POST -> 405
	req = httptest.NewRequest(http.MethodPost, "/dashboard", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST /dashboard, got %d", w.Code)
	}

	// GET /api/dashboard loopback -> 200 JSON
	req = httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/dashboard, got %d", w.Code)
	}
	var payload struct {
		Summary                storage.MetricsSummary       `json:"summary"`
		ProviderHealth         map[string]ProviderHealth    `json:"provider_health"`
		ProviderReadiness      map[string]ProviderReadiness `json:"provider_readiness"`
		EffectiveDefaultTarget string                       `json:"effective_default_target"`
		RecentRequests         []storage.RequestLog         `json:"recent_requests"`
		ProjectStats           []storage.ProjectStats       `json:"project_stats"`
		CacheStatsByRule       []storage.RuleCacheStats     `json:"cache_stats_by_rule"`
		Adaptive               dashboardAdaptiveStatus      `json:"adaptive"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode /api/dashboard: %v", err)
	}
	if len(payload.RecentRequests) != 1 || payload.RecentRequests[0].ID != "dash-1" {
		t.Fatalf("unexpected recent_requests: %+v", payload.RecentRequests)
	}
	if len(payload.ProjectStats) != 1 || payload.ProjectStats[0].Requests != 1 {
		t.Fatalf("unexpected project_stats: %+v", payload.ProjectStats)
	}
	if len(payload.CacheStatsByRule) != 1 || payload.CacheStatsByRule[0].Rule != "dashboard-rule" || payload.CacheStatsByRule[0].CacheHits != 1 {
		t.Fatalf("unexpected cache_stats_by_rule: %+v", payload.CacheStatsByRule)
	}
	if got := payload.EffectiveDefaultTarget; got != "ollama:gemma4:e4b" {
		t.Errorf("effective_default_target = %q, want ollama:gemma4:e4b", got)
	}
	if readiness := payload.ProviderReadiness["ollama"]; !readiness.Enabled || !readiness.HasCredentials {
		t.Errorf("ollama readiness = %+v, want enabled and credentials present", readiness)
	}
	if readiness := payload.ProviderReadiness["groq"]; !readiness.HasCredentials {
		t.Errorf("groq readiness = %+v, want credentials present", readiness)
	}
	if strings.Contains(w.Body.String(), "secret-dashboard-test") {
		t.Error("dashboard API exposed a credential value")
	}

	// Non-loopback /api/dashboard -> 403
	req = httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback /api/dashboard, got %d", w.Code)
	}
}
