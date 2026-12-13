package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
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
