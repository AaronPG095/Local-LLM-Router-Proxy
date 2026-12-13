package proxy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestVirtualKeysResolutionAndBudgetIsolation(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compat", BaseURL: "http://127.0.0.1:11434/v1"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma4:e4b"},
		Budgets: config.BudgetsConfig{
			Session:      config.BudgetScopeConfig{MaxTokens: 10000, HardAction: "block"},
			ProjectDaily: config.BudgetScopeConfig{MaxTokens: 10000, HardAction: "block"},
		},
		VirtualKeys: []config.VirtualKeyConfig{
			{
				Key:              "vk-alpha",
				ClientID:         "client-a",
				ProjectID:        "proj-a",
				MaxSessionTokens: 500,
				MaxDailyTokens:   100,
			},
			{
				Key:            "vk-beta",
				ClientID:       "client-b",
				MaxDailyTokens: 5000,
			},
		},
	}
	srv := newTestServerForReload(t, cfg)

	// X-Router-Key matches vk-alpha
	reqA := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	reqA.Header.Set("X-Router-Key", "vk-alpha")
	reqA.Header.Set("X-Router-Session", "s1")
	projA, sessA, vkA := srv.resolveClientScope(reqA)
	if vkA == nil || projA != "proj-a" || sessA != "client-a:s1" {
		t.Fatalf("unexpected scope for vk-alpha: proj=%q sess=%q vk=%+v", projA, sessA, vkA)
	}

	// Authorization: Bearer matches vk-beta
	reqB := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	reqB.Header.Set("Authorization", "Bearer vk-beta")
	projB, sessB, vkB := srv.resolveClientScope(reqB)
	if vkB == nil || projB != "client-b" || sessB != "client-b:default" {
		t.Fatalf("unexpected scope for vk-beta: proj=%q sess=%q vk=%+v", projB, sessB, vkB)
	}

	// Unmatched falls back to headers
	reqU := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	reqU.Header.Set("X-Router-Project", "custom-p")
	projU, sessU, vkU := srv.resolveClientScope(reqU)
	if vkU != nil || projU != "custom-p" || sessU != "default" {
		t.Fatalf("unexpected fallback scope: proj=%q sess=%q vk=%+v", projU, sessU, vkU)
	}

	// Budget isolation: client-a hits its 100-token daily cap while client-b succeeds.
	ctx := context.Background()
	dayStart := time.Now().UTC().Truncate(24 * time.Hour).UnixMilli()
	if err := srv.store.AddBudgetUsage(ctx, "project_daily", projA, dayStart, 150, 0); err != nil {
		t.Fatalf("AddBudgetUsage: %v", err)
	}
	decA, err := srv.budgetGuardForClient(vkA).Check(ctx, projA, sessA, false)
	if err != nil {
		t.Fatalf("Check A: %v", err)
	}
	if decA.Allowed {
		t.Fatalf("expected client-a to be blocked at 150/100 tokens")
	}

	decB, err := srv.budgetGuardForClient(vkB).Check(ctx, projB, sessB, false)
	if err != nil {
		t.Fatalf("Check B: %v", err)
	}
	if !decB.Allowed {
		t.Fatalf("expected client-b to be allowed, got %+v", decB)
	}
}

func TestVirtualKeyScopeBudgetIsolationThroughMessagesAndResponses(t *testing.T) {
	var upstreamRequests int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamRequests++
		if r.Header.Get("X-Router-Key") != "" || r.Header.Get("Authorization") != "" || r.Header.Get("x-api-key") != "" {
			t.Errorf("virtual key headers leaked upstream: X-Router-Key=%q Authorization=%q x-api-key=%q", r.Header.Get("X-Router-Key"), r.Header.Get("Authorization"), r.Header.Get("x-api-key"))
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/messages") {
			_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"ok"}],"usage":{"input_tokens":1,"output_tokens":1}}`)
			return
		}
		_, _ = io.WriteString(w, `{"id":"resp_test","output":[],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}`)
	}))
	defer upstream.Close()

	cfg := &config.Config{
		Server:    config.ServerConfig{ConnectTimeoutMs: 2000, FirstByteTimeoutMs: 5000},
		Providers: map[string]config.ProviderConfig{"anthropic": {Type: "anthropic", BaseURL: upstream.URL + "/v1"}},
		Routing:   config.RoutingConfig{DefaultTarget: "anthropic:test-model"},
		Budgets: config.BudgetsConfig{
			Session:      config.BudgetScopeConfig{MaxTokens: 10000, HardAction: "block"},
			ProjectDaily: config.BudgetScopeConfig{MaxTokens: 10000, HardAction: "block"},
		},
		VirtualKeys: []config.VirtualKeyConfig{
			{Key: "vk-alpha", ClientID: "client-a", ProjectID: "project-a", MaxDailyTokens: 1},
			{Key: "vk-beta", ClientID: "client-b", ProjectID: "project-b", MaxDailyTokens: 100},
		},
	}
	srv := newTestServerForReload(t, cfg)
	proxy := httptest.NewServer(srv.Handler())
	defer proxy.Close()

	dayStart := time.Now().UTC().Truncate(24 * time.Hour).UnixMilli()
	if err := srv.store.AddBudgetUsage(context.Background(), "project_daily", "project-a", dayStart, 2, 0); err != nil {
		t.Fatalf("seed alpha budget: %v", err)
	}

	for _, endpoint := range []struct{ path, body string }{
		{"/v1/messages", `{"model":"test-model","max_tokens":8,"messages":[{"role":"user","content":"hi"}]}`},
		{"/v1/responses", `{"model":"test-model","input":"hi"}`},
	} {
		for _, key := range []struct {
			name string
			want int
		}{
			{"vk-alpha", http.StatusTooManyRequests},
			{"vk-beta", http.StatusOK},
		} {
			req, err := http.NewRequest(http.MethodPost, proxy.URL+endpoint.path, strings.NewReader(endpoint.body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Router-Key", key.name)
			req.Header.Set("Authorization", "Bearer "+key.name)
			req.Header.Set("x-api-key", key.name)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("POST %s with %s: %v", endpoint.path, key.name, err)
			}
			responseBody, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != key.want {
				t.Errorf("POST %s with %s: status=%d, want %d, body=%s", endpoint.path, key.name, resp.StatusCode, key.want, responseBody)
			}
		}
	}
	if upstreamRequests != 2 {
		t.Errorf("upstream received %d requests, want only beta's two requests", upstreamRequests)
	}
}
