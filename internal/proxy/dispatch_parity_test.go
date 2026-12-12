package proxy

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestDispatchPlanParityAcrossHTTPAdapters(t *testing.T) {
	var cloudCalls, localCalls atomic.Int32
	var rejectCloud atomic.Bool
	cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		cloudCalls.Add(1)
		if rejectCloud.Load() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`)
	}))
	defer cloud.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		localCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"local ok"},"finish_reason":"stop"}]}`)
	}))
	defer local.Close()

	type adapter struct{ name, path, body string }
	adapters := []adapter{
		{"openai", "/v1/chat/completions", `{"model":"fixture-model","messages":[{"role":"user","content":"hello"}],"temperature":0}`},
		{"responses", "/v1/responses", `{"model":"fixture-model","input":"hello","temperature":0}`},
		{"anthropic", "/v1/messages", `{"model":"fixture-model","max_tokens":8,"messages":[{"role":"user","content":"hello"}],"temperature":0}`},
		{"gemini", "/v1beta/models/fixture-model:generateContent", `{"contents":[{"role":"user","parts":[{"text":"hello"}]}]}`},
	}
	fixtures := []struct {
		name                                                     string
		privacy                                                  string
		verifiedOnly, frontier, rejectPrimary, attested, expired bool
		wantStatus                                               int
		wantProvider                                             string
		wantCloudCalls, wantLocalCalls                           int32
	}{
		{name: "local privacy", privacy: "local", wantStatus: http.StatusOK, wantProvider: "ollama", wantLocalCalls: 1},
		{name: "verified cloud opt-in", privacy: "non-sensitive", verifiedOnly: true, attested: true, wantStatus: http.StatusOK, wantProvider: "cloud", wantCloudCalls: 1},
		{name: "never downgrade", verifiedOnly: true, frontier: true, wantStatus: http.StatusBadGateway},
		{name: "fallback order", rejectPrimary: true, wantStatus: http.StatusOK, wantProvider: "ollama", wantCloudCalls: 1, wantLocalCalls: 1},
		{name: "expired trial excluded", privacy: "non-sensitive", verifiedOnly: true, attested: true, expired: true, wantStatus: http.StatusOK, wantProvider: "ollama", wantLocalCalls: 1},
	}

	for _, a := range adapters {
		for _, fixture := range fixtures {
			t.Run(a.name+"/"+fixture.name, func(t *testing.T) {
				cloudCalls.Store(0)
				localCalls.Store(0)
				rejectCloud.Store(fixture.rejectPrimary)
				srv, _, _ := newTestServer(t, cloud.URL, cloud.URL, 10000)
				srv.cfg.Providers["cloud"] = config.ProviderConfig{Type: "openai", BaseURL: cloud.URL}
				srv.cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: local.URL, PricingPer1M: map[string]config.ModelPricing{"local": {}}}
				srv.cfg.Routing.DefaultTarget = "ollama:local"
				srv.cfg.Routing.Rules = []config.RoutingRule{{Name: "dispatch-parity", Match: config.MatchRule{ModelAlias: "fixture-model"}, Target: "cloud:primary", FallbackChain: []string{"ollama:local"}}}
				srv.cfg.FreeCloud.VerifiedOnly = fixture.verifiedOnly
				if fixture.attested {
					t.Setenv("LLRP_TEST_ATTESTED_KEY", "test-key")
					expiry := ""
					if fixture.expired {
						expiry = "2000-01-01"
					}
					srv.cfg.FreeCloud.AttestedProviders = []config.AttestedFreeProviderConfig{{Name: "cloud", APIKeyEnv: "LLRP_TEST_ATTESTED_KEY", NoBillingAttested: true, TrialExpiresAt: expiry, Models: []string{"primary"}}}
				}
				var err error
				srv.engine, err = router.NewEngine(srv.cfg)
				if err != nil {
					t.Fatal(err)
				}

				req := httptest.NewRequest(http.MethodPost, a.path, strings.NewReader(a.body))
				if fixture.privacy != "" {
					req.Header.Set("X-Router-Privacy", fixture.privacy)
				}
				if fixture.frontier {
					req.Header.Set("X-Router-Tier", "frontier")
				}
				result := httptest.NewRecorder()
				srv.Handler().ServeHTTP(result, req)
				if result.Code != fixture.wantStatus {
					t.Fatalf("status = %d, want %d; body=%s", result.Code, fixture.wantStatus, result.Body)
				}
				if got := result.Header().Get("X-Router-Provider"); got != fixture.wantProvider {
					t.Fatalf("provider = %q, want %q; body=%s", got, fixture.wantProvider, result.Body)
				}
				if got := cloudCalls.Load(); got != fixture.wantCloudCalls {
					t.Errorf("cloud calls = %d, want %d", got, fixture.wantCloudCalls)
				}
				if got := localCalls.Load(); got != fixture.wantLocalCalls {
					t.Errorf("local calls = %d, want %d", got, fixture.wantLocalCalls)
				}
			})
		}
	}
}
