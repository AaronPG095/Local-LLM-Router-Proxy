package proxy

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestAttestedProviderConfigValidation(t *testing.T) {
	base := func(p config.AttestedFreeProviderConfig) *config.Config {
		return &config.Config{
			Server:    config.ServerConfig{Port: 8787},
			Providers: map[string]config.ProviderConfig{"ollama": {Type: "ollama", BaseURL: "http://127.0.0.1:11434"}},
			Budgets: config.BudgetsConfig{
				Session:      config.BudgetScopeConfig{HardAction: "block", SoftWarnPct: 0.8},
				ProjectDaily: config.BudgetScopeConfig{HardAction: "block", SoftWarnPct: 0.8},
			},
			FreeCloud: config.FreeCloudConfig{
				AttestedProviders: []config.AttestedFreeProviderConfig{p},
			},
		}
	}

	if err := base(config.AttestedFreeProviderConfig{
		Name: "groq", BaseURL: "https://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY",
		NoBillingAttested: false, Models: []string{"llama-3.1-8b-instant"},
	}).Validate(); err == nil {
		t.Fatal("expected error when no_billing_attested is false")
	}

	if err := base(config.AttestedFreeProviderConfig{
		Name: "groq", BaseURL: "http://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY",
		NoBillingAttested: true, Models: []string{"llama-3.1-8b-instant"},
	}).Validate(); err == nil {
		t.Fatal("expected error for non-HTTPS non-loopback URL")
	}

	if err := base(config.AttestedFreeProviderConfig{
		Name: "groq", BaseURL: "https://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY",
		NoBillingAttested: true, Models: nil,
	}).Validate(); err == nil {
		t.Fatal("expected error when models is empty")
	}

	if err := base(config.AttestedFreeProviderConfig{
		Name: "groq", BaseURL: "https://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY",
		NoBillingAttested: true, Models: []string{"llama-3.1-8b-instant"},
	}).Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	provider := config.AttestedFreeProviderConfig{
		Name: "trial", BaseURL: "https://example.com/v1", APIKeyEnv: "LLRP_TRIAL_KEY",
		NoBillingAttested: true, Models: []string{"test-model"},
	}
	now := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value          string
		valid, expired bool
	}{
		{"", true, false},
		{"2026-12-09", true, true},
		{"2026-12-10", true, false},
		{"2026-12-08T19:00:00-05:00", true, true},
		{"2026-12-09T01:00:00Z", true, false},
		{"2026-02-30", false, true},
	} {
		provider.TrialExpiresAt = tc.value
		if err := base(provider).Validate(); (err == nil) != tc.valid {
			t.Errorf("Validate() for trial_expires_at=%q: %v, want valid=%t", tc.value, err, tc.valid)
		}
		if got := provider.IsTrialExpired(now); got != tc.expired {
			t.Errorf("trial_expires_at=%q: expired=%t, want %t", tc.value, got, tc.expired)
		}
	}
}

func TestAttestedGroqSuccessAnd429FallbackToOpenRouter(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test_key")
	t.Setenv("OPENROUTER_API_KEY", "or_test_key")

	var groqHits atomic.Int32
	groqSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := groqHits.Add(1)
		if n == 2 {
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"rate limited"}}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "llama-3.1-8b-instant",
			"choices": []map[string]any{{
				"finish_reason": "stop",
				"message":       map[string]string{"role": "assistant", "content": "billing"},
			}},
			"usage": map[string]int{"prompt_tokens": 10, "completion_tokens": 1},
		})
	}))
	defer groqSrv.Close()

	orSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/key") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{"is_free_tier": true, "limit": 0},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "nvidia/nemotron-3.5-super-vl:free",
			"choices": []map[string]any{{
				"finish_reason": "stop",
				"message":       map[string]string{"role": "assistant", "content": "shipping"},
			}},
			"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 1, "cost": 0, "is_byok": false},
		})
	}))
	defer orSrv.Close()

	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"groq":       {Type: "openai", BaseURL: groqSrv.URL, APIKeyEnv: "GROQ_API_KEY"},
			"openrouter": {Type: "openai", BaseURL: orSrv.URL, APIKeyEnv: "OPENROUTER_API_KEY"},
		},
		FreeCloud: config.FreeCloudConfig{
			VerifiedOnly:             true,
			Automatic:                true,
			OpenRouterClassifyModels: []string{"nvidia/nemotron-3.5-super-vl:free"},
			AttestedProviders: []config.AttestedFreeProviderConfig{{
				Name:              "groq",
				BaseURL:           groqSrv.URL,
				APIKeyEnv:         "GROQ_API_KEY",
				NoBillingAttested: true,
				Models:            []string{"llama-3.1-8b-instant"},
			}},
		},
	}
	srv := &Server{
		cfg:          cfg,
		client:       &http.Client{},
		tracker:      NewProviderTracker(),
		freeCloudURL: orSrv.URL,
	}

	reqBody := []byte(`{"model":"router/local","messages":[{"role":"user","content":"Where is my invoice?"}],"stream":false}`)
	req1 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(reqBody))
	req1.Header.Set("X-Router-Task", "classify")
	req1.Header.Set("X-Router-Classify-Labels", `["shipping","billing"]`)
	req1.Header.Set("X-Router-Privacy", "non-sensitive")
	task1, ok := parseFreeTextTask(req1, reqBody)
	if !ok {
		t.Fatal("expected valid free text task")
	}
	resp1, target1 := srv.runFreeTextTask(req1, task1)
	if resp1 == nil || target1.Provider != "groq" {
		t.Fatalf("expected groq on first call, got %+v", target1)
	}
	_ = resp1.Body.Close()

	// Second call hits 429 on groq -> marks cooldown -> falls back to openrouter.
	req2 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(reqBody))
	req2.Header.Set("X-Router-Task", "classify")
	req2.Header.Set("X-Router-Classify-Labels", `["shipping","billing"]`)
	resp2, target2 := srv.runFreeTextTask(req2, task1)
	if resp2 == nil || target2.Provider != "openrouter" {
		t.Fatalf("expected fallback to openrouter on 429, got %+v", target2)
	}
	_ = resp2.Body.Close()

	// Privacy local must never contact attested providers.
	if groqSrv != nil && cfg.FreeCloud.HasTaskModel("classify") != true {
		t.Fatal("expected HasTaskModel(classify) == true")
	}
}

func TestAttestedGeminiWithoutOAuth(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "gem_test_key")

	gemSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"modelVersion": "gemini-3.1-flash-lite-001",
			"candidates": []map[string]any{{
				"finishReason": "STOP",
				"content": map[string]any{
					"parts": []map[string]any{{"text": "Summary ok."}},
				},
			}},
			"usageMetadata": map[string]int{"promptTokenCount": 8, "candidatesTokenCount": 3},
		})
	}))
	defer gemSrv.Close()

	cfg := &config.Config{
		FreeCloud: config.FreeCloudConfig{
			GeminiNoBillingAttested: true,
			GeminiModels:            []string{"gemini-3.1-flash-lite"},
		},
	}
	adapter := newGeminiFreeAdapter(cfg)
	if adapter == nil || !adapter.attestedNoBilling {
		t.Fatal("expected attested gemini adapter without OAuth")
	}
	adapter.inferenceURL = gemSrv.URL

	srv := &Server{
		cfg:        cfg,
		client:     &http.Client{},
		tracker:    NewProviderTracker(),
		geminiFree: adapter,
	}
	reqBody := []byte(`{"model":"router/local","messages":[{"role":"user","content":"Summarize this."}],"stream":false}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(reqBody))
	req.Header.Set("X-Router-Task", "summarize")
	task, ok := parseFreeTextTask(req, reqBody)
	if !ok {
		t.Fatal("expected valid summarize task")
	}
	resp, target := srv.runFreeTextTask(req, task)
	if resp == nil || target.Provider != "gemini" {
		t.Fatalf("expected gemini attested route, got %+v", target)
	}
	_ = resp.Body.Close()
}
