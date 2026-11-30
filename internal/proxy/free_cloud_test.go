package proxy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestLocalPrivacyStillAcceptsNamedLocalProvider(t *testing.T) {
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"local reply"}}]}`)
	}))
	defer local.Close()
	srv, _, _ := newTestServer(t, "http://127.0.0.1:1", "http://127.0.0.1:1", 10000)
	delete(srv.cfg.Providers, "openai")
	srv.cfg.Providers["local-backend"] = config.ProviderConfig{
		BaseURL:      strings.Replace(local.URL, "127.0.0.1", "localhost", 1),
		Type:         "openai_compatible",
		PricingPer1M: map[string]config.ModelPricing{"local-model": {}},
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(
		`{"model":"gpt-4o","messages":[{"role":"user","content":"local request"}]}`))
	req.Header.Set("X-Router-Privacy", "local")
	result := httptest.NewRecorder()
	srv.Handler().ServeHTTP(result, req)
	if result.Code != 200 || result.Header().Get("X-Router-Provider") != "local-backend" {
		t.Fatalf("status=%d provider=%s", result.Code, result.Header().Get("X-Router-Provider"))
	}
}

func TestGuardedFreeClassification(t *testing.T) {
	const model = "test/model:free"
	const body = `{"model":"router/local","messages":[{"role":"user","content":"The parcel arrived."}],"stream":false}`
	const success = `{"model":"test/model:free","choices":[{"finish_reason":"stop","message":{"content":"shipping"}}],"usage":{"cost":0,"is_byok":false}}`
	for _, tc := range []struct {
		name, privacy, key, response string
		status, attempts             int
		wantCloud                    bool
	}{
		{"zero cost beyond five calls", "", `{"limit":0,"is_free_tier":true}`, success, 200, 6, true},
		{"paid account", "", `{"limit":0,"is_free_tier":false}`, "", 0, 0, false},
		{"uncapped key", "", `{"limit":null,"is_free_tier":true}`, "", 0, 0, false},
		{"local privacy", "local", `{"limit":0,"is_free_tier":true}`, "", 0, 0, false},
		{"rate limited", "", `{"limit":0,"is_free_tier":true}`, "", 429, 1, false},
		{"unverified cost", "", `{"limit":0,"is_free_tier":true}`, strings.Replace(success, `"cost":0`, `"cost":null`, 1), 200, 1, false},
		{"BYOK result", "", `{"limit":0,"is_free_tier":true}`, strings.Replace(success, `"is_byok":false`, `"is_byok":true`, 1), 200, 1, false},
		{"wrong label", "", `{"limit":0,"is_free_tier":true}`, strings.Replace(success, "shipping", "other", 1), 200, 1, false},
		{"wrong model", "", `{"limit":0,"is_free_tier":true}`, strings.Replace(success, model, "test/other:free", 1), 200, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("OPENROUTER_API_KEY", "server-test-key")
			var generations atomic.Int32
			var keyChecks atomic.Int32
			cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer server-test-key" || r.Header.Get("X-Custom") != "" {
					t.Error("unexpected outbound headers")
				}
				switch r.URL.Path {
				case "/key":
					keyChecks.Add(1)
					fmt.Fprintf(w, `{"data":%s}`, tc.key)
				case "/chat/completions":
					generations.Add(1)
					var payload struct {
						Model    string `json:"model"`
						Provider struct {
							MaxPrice map[string]float64 `json:"max_price"`
						} `json:"provider"`
					}
					if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Model != model {
						t.Error("unexpected outbound model or body")
					}
					prices := payload.Provider.MaxPrice
					for _, field := range []string{"prompt", "completion", "request"} {
						if price, ok := prices[field]; !ok || price != 0 {
							t.Errorf("missing zero price for %s", field)
						}
					}
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.response)
				default:
					t.Errorf("unexpected cloud path %q", r.URL.Path)
				}
			}))
			defer cloud.Close()
			local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" {
					t.Error("caller credential was forwarded to fallback")
				}
				var payload struct {
					Model string `json:"model"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Model != "local-model" {
					t.Errorf("local fallback must resolve router/local to a concrete model, got %q", payload.Model)
				}
				fmt.Fprint(w, `{"choices":[{"message":{"content":"local reply"}}]}`)
			}))
			defer local.Close()

			srv, _, _ := newTestServer(t, "http://127.0.0.1:1", cloud.URL, 10000)
			srv.cfg.Providers["ollama"] = config.ProviderConfig{BaseURL: local.URL, Type: "openai_compatible"}
			if tc.privacy == "local" {
				delete(srv.cfg.Providers, "openai")
			}
			srv.cfg.Routing.DefaultTarget = "ollama:local-model"
			srv.cfg.FreeCloud.OpenRouterModel = model
			srv.cfg.FreeCloud.VerifiedOnly = true
			srv.freeCloudURL = cloud.URL
			wantProvider := "ollama"
			if tc.wantCloud {
				wantProvider = "openrouter"
			}
			for range max(1, tc.attempts) {
				req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
				req.Header.Set("X-Router-Task", "classify")
				req.Header.Set("X-Router-Free-Cloud", "allow")
				req.Header.Set("X-Router-Classify-Labels", `["billing","shipping"]`)
				req.Header.Set("X-Router-Privacy", tc.privacy)
				req.Header.Set("Authorization", "Bearer caller-secret")
				req.Header.Set("X-Custom", "caller-header")
				result := httptest.NewRecorder()
				srv.Handler().ServeHTTP(result, req)
				if result.Code != 200 || result.Header().Get("X-Router-Provider") != wantProvider {
					t.Fatalf("status=%d headers=%v body=%s", result.Code, result.Header(), result.Body)
				}
			}
			if got := int(generations.Load()); got != tc.attempts {
				t.Errorf("generation requests = %d, want %d", got, tc.attempts)
			}
			if tc.privacy == "local" && keyChecks.Load() != 0 {
				t.Error("local privacy made a cloud key check")
			}
		})
	}
}
