package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestQueryOllamaWarmModels(t *testing.T) {
	t.Run("parses models and strips v1", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/api/ps" {
				t.Errorf("request = %s %s, want GET /api/ps", r.Method, r.URL.Path)
			}
			_, _ = w.Write([]byte(`{"models":[{"name":"gemma4:e4b"}]}`))
		}))
		defer srv.Close()

		got := QueryOllamaWarmModels(context.Background(), srv.URL+"/v1", srv.Client())
		if !reflect.DeepEqual(got, map[string]bool{"gemma4:e4b": true}) {
			t.Fatalf("got %#v", got)
		}
	})

	for _, tc := range []struct {
		name string
		code int
		body string
	}{{"http 500", http.StatusInternalServerError, `{"models":[]}`}, {"invalid json", http.StatusOK, `{`}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			if got := QueryOllamaWarmModels(context.Background(), srv.URL, srv.Client()); len(got) != 0 {
				t.Fatalf("expected empty map, got %#v", got)
			}
		})
	}
}

func TestPreferWarmOllamaModels(t *testing.T) {
	models := []string{"cold-a", "warm-a", "cold-b", "warm-b"}
	warm := map[string]bool{"warm-a": true, "warm-b": true}
	want := []string{"warm-a", "warm-b", "cold-a", "cold-b"}
	got := PreferWarmOllamaModels(models, warm)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if reflect.DeepEqual(got, models) {
		t.Fatal("expected a new reordered slice")
	}
}

func TestWarmOllamaCacheRefreshAndSnapshot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"models":[{"name":"gemma4:e4b"}]}`))
	}))
	defer srv.Close()

	cache := NewWarmOllamaCache(srv.URL, srv.Client())
	cache.Refresh(context.Background())
	want := map[string]bool{"gemma4:e4b": true}
	if got := cache.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %#v, want %#v", got, want)
	}
	snapshot := cache.Snapshot()
	snapshot["mutated"] = true
	if got := cache.Snapshot(); reflect.DeepEqual(got, snapshot) {
		t.Fatal("Snapshot() returned the cache's mutable map")
	}
	var nilCache *WarmOllamaCache
	if nilCache.Snapshot() != nil {
		t.Fatal("nil cache Snapshot() should return nil")
	}
}

func TestFreePoolPrefersWarmOllamaModels(t *testing.T) {
	t.Setenv("OLLAMA_TEST_KEY", "configured")
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"}},
		Routing:   config.RoutingConfig{DefaultTarget: "ollama:cold-a"},
		FreeCloud: config.FreeCloudConfig{AttestedProviders: []config.AttestedFreeProviderConfig{{
			Name: "ollama", APIKeyEnv: "OLLAMA_TEST_KEY", NoBillingAttested: true, Models: []string{"cold-a", "warm-a"},
		}}},
	}
	srv := &Server{cfg: cfg, tracker: NewProviderTracker(), warmOllama: NewWarmOllamaCache("", nil)}
	srv.warmOllama.mu.Lock()
	srv.warmOllama.warm = map[string]bool{"warm-a": true}
	srv.warmOllama.mu.Unlock()

	candidates, ok := srv.expandFreePoolCandidates("router/free-fast", false, 500, "classify")
	if !ok || len(candidates) < 2 || candidates[0].Model != "warm-a" || candidates[1].Model != "cold-a" {
		t.Fatalf("warm model should lead Ollama candidates, got %+v", candidates)
	}
}
