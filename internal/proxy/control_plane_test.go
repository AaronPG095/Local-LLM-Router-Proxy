package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestDashboardSimulate(t *testing.T) {
	localCfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openai": {Type: "openai", BaseURL: "https://api.openai.com/v1"},
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1", PricingPer1M: map[string]config.ModelPricing{"local-model": {}}},
		},
		Routing: config.RoutingConfig{DefaultTarget: "openai:gpt-4o"},
	}
	srv := NewServer(localCfg, nil, nil, nil)
	w := serveAdmin(srv, "/api/dashboard/simulate", `{"model":"gpt-4o","task":"summarize","privacy":"","has_tools":false}`, "127.0.0.1:1234")
	var got struct {
		Target   string `json:"target"`
		CostTier string `json:"cost_tier"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || got.Target != "router:free" || got.CostTier != "free" {
		t.Fatalf("expected bounded task to route free, got %d: %s", w.Code, w.Body.String())
	}

	noLocalProviderSrv := NewServer(&config.Config{
		Providers: map[string]config.ProviderConfig{
			"openai": {Type: "openai", BaseURL: "https://api.openai.com/v1"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "openai:gpt-4o"},
	}, nil, nil, nil)
	w = serveAdmin(noLocalProviderSrv, "/api/dashboard/simulate", `{"model":"gpt-4o","task":"summarize","privacy":"local","has_tools":false}`, "127.0.0.1:1234")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"target":"openai:`) || strings.Contains(w.Body.String(), `"openai:`) {
		t.Fatalf("privacy=local must strip cloud targets, got %d: %s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.CostTier != "blocked" {
		t.Fatalf("expected privacy=local without an eligible local provider to be blocked, got %q: %s", got.CostTier, w.Body.String())
	}

	w = serveAdmin(srv, "/api/dashboard/simulate", `{"model":"gpt-4o","task":"summarize","privacy":"","has_tools":false}`, "203.0.113.8:1234")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback request, got %d", w.Code)
	}
}

func TestAdminProviderToggle(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{"groq": {Enabled: true}}}
	srv := NewServer(cfg, store, nil, nil)

	w := serveAdmin(srv, "/admin/provider/toggle", `{"provider":"groq","enabled":false}`, "127.0.0.1:1234")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"provider":"groq"`) || !strings.Contains(w.Body.String(), `"enabled":false`) {
		t.Fatalf("expected successful provider toggle, got %d: %s", w.Code, w.Body.String())
	}
	if cfg.Providers["groq"].Enabled {
		t.Fatal("provider was not disabled")
	}
	// A fresh server must load the persisted state rather than the original config.
	freshCfg := &config.Config{Providers: map[string]config.ProviderConfig{"groq": {Enabled: true}}}
	freshServer := NewServer(freshCfg, store, nil, nil)
	if freshCfg.Providers["groq"].Enabled {
		t.Fatal("persisted provider state was not applied to fresh server")
	}
	diffReq := httptest.NewRequest(http.MethodGet, "/admin/config/diff", nil)
	diffReq.RemoteAddr = "127.0.0.1:1234"
	diff := httptest.NewRecorder()
	freshServer.Handler().ServeHTTP(diff, diffReq)
	if diff.Code != http.StatusOK || !strings.Contains(diff.Body.String(), `"provider:groq:enabled":"false"`) {
		t.Fatalf("expected active provider override in config diff, got %d: %s", diff.Code, diff.Body.String())
	}
	w = serveAdmin(srv, "/admin/provider/toggle", `{"provider":"missing","enabled":true}`, "127.0.0.1:1234")
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown provider, got %d", w.Code)
	}
}

func TestAdminConfigDiffLoopbackOnly(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	srv := NewServer(&config.Config{Providers: map[string]config.ProviderConfig{}}, store, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/admin/config/diff", nil)
	req.RemoteAddr = "203.0.113.8:1234"
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback request, got %d", w.Code)
	}
}

func TestAdminBudgetReset(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.AddBudgetUsage(context.Background(), "session", "default", 0, 10, 0.1); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(&config.Config{Providers: map[string]config.ProviderConfig{}}, store, nil, nil)
	w := serveAdmin(srv, "/admin/budget/reset", `{"scope":"session","key":"default"}`, "127.0.0.1:1234")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"reset":true`) {
		t.Fatalf("expected successful reset, got %d: %s", w.Code, w.Body.String())
	}
	usage, err := store.GetBudgetUsage(context.Background(), "session", "default", 0)
	if err != nil {
		t.Fatal(err)
	}
	if usage.TotalTokens != 0 {
		t.Fatalf("expected cleared usage, got %d tokens", usage.TotalTokens)
	}
}

func TestAdminControlPlaneLoopbackOnly(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	srv := NewServer(&config.Config{Providers: map[string]config.ProviderConfig{"groq": {}}}, store, nil, nil)
	for _, endpoint := range []struct{ path, body string }{
		{"/admin/provider/toggle", `{"provider":"groq","enabled":false}`},
		{"/admin/budget/reset", `{"scope":"session","key":"default"}`},
	} {
		w := serveAdmin(srv, endpoint.path, endpoint.body, "203.0.113.8:1234")
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: expected 403, got %d", endpoint.path, w.Code)
		}
	}
}

func serveAdmin(srv *Server, path, body, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.RemoteAddr = remoteAddr
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	return w
}
