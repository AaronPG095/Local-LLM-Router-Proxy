package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestRetryBudgetSharedByGuardedAndGenericDispatch(t *testing.T) {
	t.Setenv("LLRP_TRIAL_KEY", "fixture")
	var cloudCalls, localCalls atomic.Int32
	cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		cloudCalls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer cloud.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		localCalls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer local.Close()

	srv, _, _ := newTestServer(t, cloud.URL, cloud.URL, 100000)
	srv.cfg.Server.MaxFallbackAttempts = 2
	srv.cfg.FreeCloud.AttestedProviders = []config.AttestedFreeProviderConfig{{
		Name: "trial", BaseURL: cloud.URL, APIKeyEnv: "LLRP_TRIAL_KEY",
		NoBillingAttested: true, Models: []string{"cloud"},
	}}
	srv.cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: local.URL}
	srv.engine, _ = router.NewEngine(&config.Config{
		Providers: srv.cfg.Providers,
		Routing: config.RoutingConfig{DefaultTarget: "ollama:first", Rules: []config.RoutingRule{{
			Name: "local", Match: config.MatchRule{ModelAlias: "router/local"},
			Target: "ollama:first", FallbackChain: []string{"ollama:second"},
		}}},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(
		`{"model":"router/local","messages":[{"role":"user","content":"Hello"}]}`))
	req.Header.Set("X-Router-Task", "summarize")
	req.Header.Set("X-Router-Free-Cloud", "allow")
	result := httptest.NewRecorder()
	srv.Handler().ServeHTTP(result, req)
	if cloudCalls.Load() != 1 || localCalls.Load() != 1 || result.Code != http.StatusServiceUnavailable {
		t.Fatalf("cloud calls=%d, local calls=%d, response=%d %s", cloudCalls.Load(), localCalls.Load(), result.Code, result.Body)
	}
}

func TestIneligibleTrialsAreNeverDispatched(t *testing.T) {
	t.Setenv("LLRP_TRIAL_KEY", "fixture")
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer upstream.Close()
	srv, _, _ := newTestServer(t, upstream.URL, upstream.URL, 100000)
	srv.cfg.Providers["expired"] = config.ProviderConfig{Type: "openai", BaseURL: upstream.URL}
	srv.cfg.Providers["unverified"] = config.ProviderConfig{Type: "openai", BaseURL: upstream.URL}
	srv.cfg.FreeCloud.AttestedProviders = []config.AttestedFreeProviderConfig{
		{Name: "expired", BaseURL: upstream.URL, APIKeyEnv: "LLRP_TRIAL_KEY", NoBillingAttested: true, TrialExpiresAt: "2000-01-01", Models: []string{"trial"}},
		{Name: "unverified", BaseURL: upstream.URL, APIKeyEnv: "LLRP_TRIAL_KEY", Models: []string{"trial"}},
	}
	candidates, _ := srv.expandFreePoolCandidates("router/free", false, 0, "")
	for _, target := range candidates {
		if target.Provider == "expired" || target.Provider == "unverified" {
			t.Fatalf("ineligible pool target: %+v", target)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	if resp, _ := srv.runFreeTextTask(req, freeTextTask{kind: "summarize", text: "Hello"}); resp != nil {
		resp.Body.Close()
		t.Fatal("ineligible trial produced a response")
	}
	resp, _, _, reasons, err := executeWithFallbackReport(req.Context(),
		[]router.RouteTarget{{Provider: "expired", Model: "trial"}, {Provider: "unverified", Model: "trial"}},
		srv.tracker, srv.cfg.Providers, func(router.RouteTarget) (*http.Request, error) {
			return http.NewRequest(http.MethodPost, upstream.URL, strings.NewReader(`{"model":"trial"}`))
		}, upstream.Client(), srv.newDispatchBudget(req, nil, router.Decision{}))
	if resp != nil {
		resp.Body.Close()
	}
	if calls.Load() != 0 || err == nil || strings.Join(reasons, ",") != "expired:trial_expired,unverified:not_attested" {
		t.Fatalf("upstream calls=%d, skip reasons=%v, error=%v", calls.Load(), reasons, err)
	}
}

func TestUpstreamRedirectDoesNotDispatchAnotherAttempt(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/redirected" {
			http.Redirect(w, r, "/redirected", http.StatusTemporaryRedirect)
		}
	}))
	defer upstream.Close()
	srv, _, _ := newTestServer(t, upstream.URL, upstream.URL, 100000)
	srv.cfg.Server.MaxFallbackAttempts = 1
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(
		`{"model":"gpt-4o","messages":[{"role":"user","content":"Hello"}]}`))
	result := httptest.NewRecorder()
	srv.Handler().ServeHTTP(result, req)
	if calls.Load() != 1 || result.Code != http.StatusTemporaryRedirect {
		t.Fatalf("upstream calls=%d, response=%d %s", calls.Load(), result.Code, result.Body)
	}
}

func TestRetryAfterClampedToCallerDeadline(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "900")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer upstream.Close()
	tracker := NewProviderTracker()
	deadline := time.Now().Add(2 * time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	resp, _, _, err := executeWithFallbackTracked(ctx, []router.RouteTarget{{Provider: "cloud"}},
		tracker, nil, func(router.RouteTarget) (*http.Request, error) {
			return http.NewRequest(http.MethodGet, upstream.URL, nil)
		}, upstream.Client())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if until := tracker.states["cloud"].cooldownUntil; !until.Equal(deadline) {
		t.Errorf("cooldown until %s, want %s", until, deadline)
	}
	if got := resp.Header.Get("Retry-After"); got != "2" && got != "1" && got != "0" {
		t.Errorf("Retry-After = %q, want 0, 1, or 2 remaining whole seconds", got)
	}
}

func TestNoFallbackAfterStreamingByteCommits(t *testing.T) {
	const chunk = "data: {\"choices\":[{\"delta\":{\"content\":\"first\"}}]}\n\n"
	var fallbackCalls atomic.Int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Content-Length", fmt.Sprint(len(chunk)+10))
		_, _ = fmt.Fprint(w, chunk)
		w.(http.Flusher).Flush()
	}))
	defer primary.Close()
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fallbackCalls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer fallback.Close()
	srv, _, _ := newTestServer(t, fallback.URL, primary.URL, 100000)
	srv.cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: fallback.URL}
	srv.engine, _ = router.NewEngine(&config.Config{
		Providers: srv.cfg.Providers,
		Routing: config.RoutingConfig{DefaultTarget: "openai:primary", Rules: []config.RoutingRule{{
			Name: "stream", Match: config.MatchRule{ModelAlias: "test-stream"},
			Target: "openai:primary", FallbackChain: []string{"ollama:backup"},
		}}},
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(
		`{"model":"test-stream","stream":true,"messages":[{"role":"user","content":"Hello"}]}`))
	result := httptest.NewRecorder()
	srv.Handler().ServeHTTP(result, req)
	if result.Code != http.StatusOK || result.Body.String() != chunk || fallbackCalls.Load() != 0 {
		t.Fatalf("response=%d %q, fallback calls=%d", result.Code, result.Body, fallbackCalls.Load())
	}
}
