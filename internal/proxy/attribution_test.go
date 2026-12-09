package proxy

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func TestSkipReasonsAndCacheProducerHeaders(t *testing.T) {
	var upstreamCalls int
	primaryMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer primaryMock.Close()

	fallbackMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`))
	}))
	defer fallbackMock.Close()

	dir := t.TempDir()
	store, err := storage.Open(filepath.Join(dir, "router.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rec, _ := telemetry.NewRecorder(store, filepath.Join(dir, "telemetry.jsonl"))

	cfg := &config.Config{
		Server: config.ServerConfig{ConnectTimeoutMs: 2000, FirstByteTimeoutMs: 5000},
		Providers: map[string]config.ProviderConfig{
			"primary":  {Type: "openai", BaseURL: primaryMock.URL},
			"fallback": {Type: "openai", BaseURL: fallbackMock.URL},
		},
		Routing: config.RoutingConfig{
			Rules: []config.RoutingRule{
				{
					Name:          "resilient",
					Match:         config.MatchRule{ModelAlias: "gpt-4o"},
					Target:        "primary:gpt-4o",
					FallbackChain: []string{"fallback:gpt-4o-mini"},
				},
			},
		},
		Cache: config.CacheConfig{
			L1Exact: config.L1CacheConfig{Enabled: true, TTLSeconds: 3600, MaxEntries: 100, RequireDeterministic: true},
		},
		Budgets: config.BudgetsConfig{
			Session:      config.BudgetScopeConfig{MaxTokens: 100000, SoftWarnPct: 0.8, HardAction: "block"},
			ProjectDaily: config.BudgetScopeConfig{MaxTokens: 100000, SoftWarnPct: 0.8, HardAction: "block"},
		},
	}

	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	proxyTS := httptest.NewServer(srv.Handler())
	defer proxyTS.Close()

	body := `{"model":"gpt-4o","temperature":0,"messages":[{"role":"user","content":"ping"}]}`
	// 1. Primary 429 -> fallback 200, X-Router-Skip-Reasons: primary:http_429
	r1, err := http.Post(proxyTS.URL+"/v1/chat/completions", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r1.Body.Close()
	if got := r1.Header.Get("X-Router-Skip-Reasons"); !strings.Contains(got, "primary:http_429") {
		t.Fatalf("expected X-Router-Skip-Reasons to contain primary:http_429, got %q", got)
	}

	// 2. Second identical request -> L1 cache hit with X-Router-Cache-Producer
	r2, err := http.Post(proxyTS.URL+"/v1/chat/completions", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r2.Body.Close()
	if r2.Header.Get("X-Router-Cache") != "l1_hit" || r2.Header.Get("X-Router-Cache-Producer") == "" {
		t.Fatalf("expected l1_hit and X-Router-Cache-Producer, got cache=%q producer=%q", r2.Header.Get("X-Router-Cache"), r2.Header.Get("X-Router-Cache-Producer"))
	}
	if upstreamCalls != 1 {
		t.Fatalf("expected 1 upstream call, got %d", upstreamCalls)
	}
}

func TestBoundedCodingFreeCloudAndLocalFallback(t *testing.T) {
	openRouterMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/key":
			_, _ = w.Write([]byte(`{"data":{"is_free_tier":true,"limit":0}}`))
		case "/chat/completions":
			_, _ = w.Write([]byte(`{
				"model":"qwen/qwen3-coder:free",
				"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"func TestAdd(t *testing.T) {}"}}],
				"usage":{"prompt_tokens":12,"completion_tokens":8,"cost":0,"is_byok":false}
			}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer openRouterMock.Close()

	ollamaMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"local-test"}}],"usage":{"prompt_tokens":10,"completion_tokens":4}}`))
	}))
	defer ollamaMock.Close()

	dir := t.TempDir()
	store, _ := storage.Open(filepath.Join(dir, "router.db"))
	defer store.Close()
	rec, _ := telemetry.NewRecorder(store, filepath.Join(dir, "telemetry.jsonl"))

	t.Setenv("OPENROUTER_API_KEY", "or-test-key")
	cfg := &config.Config{
		Server: config.ServerConfig{ConnectTimeoutMs: 2000, FirstByteTimeoutMs: 5000},
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: ollamaMock.URL + "/v1"},
		},
		FreeCloud: config.FreeCloudConfig{
			VerifiedOnly: true,
			Automatic:    true,
			OpenRouterTaskModels: map[string][]string{
				"draft_tests": {"qwen/qwen3-coder:free"},
			},
		},
		Routing: config.RoutingConfig{
			DefaultTarget: "ollama:qwen2.5-coder:14b",
		},
		Budgets: config.BudgetsConfig{
			Session:      config.BudgetScopeConfig{MaxTokens: 100000, SoftWarnPct: 0.8, HardAction: "block"},
			ProjectDaily: config.BudgetScopeConfig{MaxTokens: 100000, SoftWarnPct: 0.8, HardAction: "block"},
		},
	}

	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	srv.freeCloudURL = openRouterMock.URL
	proxyTS := httptest.NewServer(srv.Handler())
	defer proxyTS.Close()

	// 1. Non-sensitive draft_tests -> verified-free OpenRouter
	req1, _ := http.NewRequest(http.MethodPost, proxyTS.URL+"/v1/chat/completions", strings.NewReader(`{"model":"router/local","messages":[{"role":"user","content":"func Add(a,b int) int { return a+b }"}]}`))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("X-Router-Task", "draft_tests")
	req1.Header.Set("X-Router-Privacy", "non-sensitive")
	r1, err := http.DefaultClient.Do(req1)
	if err != nil {
		t.Fatal(err)
	}
	b1, _ := io.ReadAll(r1.Body)
	r1.Body.Close()
	if r1.Header.Get("X-Router-Provider") != "openrouter" || !strings.Contains(string(b1), "TestAdd") {
		t.Fatalf("expected openrouter bounded coding hit, got provider=%q body=%s", r1.Header.Get("X-Router-Provider"), string(b1))
	}

	// 2. Local privacy -> falls back to local Ollama
	req2, _ := http.NewRequest(http.MethodPost, proxyTS.URL+"/v1/chat/completions", strings.NewReader(`{"model":"router/local","messages":[{"role":"user","content":"func Add(a,b int) int { return a+b }"}]}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Router-Task", "draft_tests")
	req2.Header.Set("X-Router-Privacy", "local")
	r2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := io.ReadAll(r2.Body)
	r2.Body.Close()
	if r2.Header.Get("X-Router-Provider") != "ollama" || !strings.Contains(string(b2), "local-test") {
		t.Fatalf("expected ollama local fallback, got provider=%q body=%s", r2.Header.Get("X-Router-Provider"), string(b2))
	}
	var parsed map[string]any
	_ = json.Unmarshal(b2, &parsed)
	summary, err := store.GetMetricsSummary(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(summary.SavedCostUSD-0.000246) > 1e-9 {
		t.Errorf("stats savings = %.6f, want 0.000246", summary.SavedCostUSD)
	}
}
