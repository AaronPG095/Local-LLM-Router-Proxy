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

func TestRankedFreeClassifierFallback(t *testing.T) {
	const first = "test/first:free"
	const second = "test/second:free"
	for _, tc := range []struct {
		name, firstUsage, firstLabel string
		firstStatus, wantCalls       int
	}{
		{"provider rate limit", "", "", 429, 2},
		{"invalid label", `{"cost":0,"is_byok":false}`, "other", 200, 2},
		{"first accepted", `{"cost":0,"is_byok":false}`, "shipping", 200, 1},
		{"nonzero receipt stops chain", `{"cost":0.01,"is_byok":false}`, "shipping", 200, 1},
		{"missing receipt stops chain", `{}`, "shipping", 200, 1},
		{"upstream key stops chain", `{"cost":0,"is_byok":true}`, "shipping", 200, 1},
		{"payment required stops chain", "", "", 402, 1},
		{"connection lost after dispatch stops chain", "", "", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("OPENROUTER_API_KEY", "test-key")
			var keys atomic.Int32
			var calls atomic.Int32
			cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/key" {
					keys.Add(1)
					fmt.Fprint(w, `{"data":{"is_free_tier":true,"limit":0}}`)
					return
				}
				var request struct {
					Model string `json:"model"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("could not read inference payload: %v", err)
					return
				}
				if calls.Add(1) == 1 {
					if request.Model != first {
						t.Errorf("first request selected %q", request.Model)
					}
					if tc.firstStatus == 0 {
						conn, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Errorf("could not simulate a dropped response: %v", err)
							return
						}
						_ = conn.Close()
						return
					}
					w.WriteHeader(tc.firstStatus)
					if tc.firstStatus == 200 {
						fmt.Fprintf(w, `{"model":%q,"choices":[{"finish_reason":"stop","message":{"content":%q}}],"usage":%s}`, first, tc.firstLabel, tc.firstUsage)
					}
					return
				}
				if request.Model != second {
					t.Errorf("fallback request selected %q", request.Model)
				}
				fmt.Fprintf(w, `{"model":%q,"choices":[{"finish_reason":"stop","message":{"content":"shipping"}}],"usage":{"cost":0,"is_byok":false}}`, second)
			}))
			defer cloud.Close()
			srv, _, _ := newTestServer(t, "", "", 10000)
			srv.freeCloudURL = cloud.URL
			srv.cfg.FreeCloud.OpenRouterClassifyModels = []string{first, second}
			request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
			resp, winner := srv.runFreeTextTask(request, freeTextTask{kind: "classify", text: "classify", names: []string{"shipping", "billing"}})
			if resp != nil {
				defer resp.Body.Close()
			}
			want := ""
			if tc.wantCalls == 2 {
				want = second
			} else if tc.name == "first accepted" {
				want = first
			}
			if winner.Model != want || (resp != nil) != (want != "") || calls.Load() != int32(tc.wantCalls) || keys.Load() != 1 {
				t.Fatalf("winner=%q requests=%d key checks=%d", winner.Model, calls.Load(), keys.Load())
			}
		})
	}
}

func TestAutomaticFreeTextRouting(t *testing.T) {
	for _, tc := range []struct {
		task, privacy, fields, output, provider string
	}{
		{"summarize", "non-sensitive", "", "The pool was restored.", "openrouter"},
		{"extract", "non-sensitive", `["item","day"]`, `{"item":"bike","day":null}`, "openrouter"},
		{"extract", "non-sensitive", `["item","day"]`, `{"item":"bike","day":null,"day":"Friday"}`, "ollama"},
		{"extract", "non-sensitive", `["item","day"]`, `{"item":"bike","extra":"Friday"}`, "ollama"},
		{"extract", "invalid-local", `["item","day"]`, `{}`, "error"},
		{"summarize", "", "", "The pool was restored.", "ollama"},
		{"summarize", "local", "", "The pool was restored.", "ollama"},
		{"summarize", "frontier", "", "The pool was restored.", "ollama"},
		{"summarize", "local-first", "", "The pool was restored.", "ollama"},
		{"summarize", "local-last", "", "The pool was restored.", "ollama"},
	} {
		t.Run(tc.task+"/"+tc.privacy+"/"+tc.output, func(t *testing.T) {
			t.Setenv("OPENROUTER_API_KEY", "test-key")
			var attempts atomic.Int32
			cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts.Add(1)
				if r.URL.Path == "/key" {
					fmt.Fprint(w, `{"data":{"limit":0,"is_free_tier":true}}`)
					return
				}
				fmt.Fprintf(w, `{"model":"test/model:free","choices":[{"finish_reason":"stop","message":{"content":%q}}],"usage":{"cost":0,"is_byok":false}}`, tc.output)
			}))
			defer cloud.Close()
			local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				content := "local"
				if tc.task == "extract" && tc.privacy != "invalid-local" {
					content = `{"item":"bike","day":null}`
				}
				fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, content)
			}))
			defer local.Close()
			srv, _, _ := newTestServer(t, "", "", 10000)
			srv.cfg.Providers = map[string]config.ProviderConfig{
				"ollama": {Type: "openai_compatible", BaseURL: local.URL},
			}
			srv.cfg.Routing.DefaultTarget = "ollama:test-local"
			srv.cfg.FreeCloud.VerifiedOnly = true
			srv.cfg.FreeCloud.Automatic = true
			srv.cfg.FreeCloud.OpenRouterTaskModels = map[string][]string{
				tc.task: {"test/model:free"},
			}
			srv.freeCloudURL = cloud.URL
			request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(
				`{"model":"router/local","messages":[{"role":"user","content":"Synthetic text."}]}`))
			request.Header.Set("X-Router-Task", tc.task)
			request.Header.Set("X-Router-Privacy", tc.privacy)
			if tc.privacy == "frontier" {
				request.Header.Set("X-Router-Privacy", "non-sensitive")
				request.Header.Set("X-Router-Tier", "frontier")
			}
			if tc.privacy == "local-first" {
				request.Header["X-Router-Privacy"] = []string{"local", "non-sensitive"}
			}
			if tc.privacy == "local-last" {
				request.Header["X-Router-Privacy"] = []string{"non-sensitive", "local"}
			}
			request.Header.Set("X-Router-Extract-Fields", tc.fields)
			response := httptest.NewRecorder()
			srv.Handler().ServeHTTP(response, request)
			if tc.provider == "error" {
				if response.Code != http.StatusBadGateway || !strings.Contains(response.Body.String(), "local extraction") {
					t.Fatalf("invalid local extraction should fail, got %d %s", response.Code, response.Body)
				}
				return
			}
			if response.Code != 200 || response.Header().Get("X-Router-Provider") != tc.provider {
				t.Fatalf("wanted %s, got %d %s", tc.provider, response.Code, response.Body)
			}
			if tc.privacy != "non-sensitive" && attempts.Load() != 0 {
				t.Fatal("unmarked or private request touched cloud")
			}
		})
	}
}
