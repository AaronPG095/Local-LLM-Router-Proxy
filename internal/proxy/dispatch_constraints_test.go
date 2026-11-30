package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestPrivateDispatchAfterBudgetDowngrade(t *testing.T) {
	var remoteCalls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		remoteCalls.Add(1)
		w.WriteHeader(http.StatusPaymentRequired)
	}))
	defer remote.Close()

	for _, redirect := range []bool{false, true} {
		for _, tc := range []struct{ path, body string }{
			{"/v1/chat/completions", `{"model":"cloud-model","messages":[{"role":"user","content":"private input"}],"temperature":0}`},
			{"/v1/responses", `{"model":"cloud-model","input":"private input","temperature":0}`},
			{"/v1/messages", `{"model":"cloud-model","max_tokens":8,"messages":[{"role":"user","content":"private input"}],"temperature":0}`},
			{"/v1beta/models/cloud-model:generateContent", `{"contents":[{"role":"user","parts":[{"text":"private input"}]}],"generationConfig":{"temperature":0}}`},
		} {
			t.Run(fmt.Sprintf("%s redirect=%t", tc.path, redirect), func(t *testing.T) {
				local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if redirect {
						http.Redirect(w, r, remote.URL, http.StatusTemporaryRedirect)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`)
				}))
				defer local.Close()
				srv, store, _ := newTestServer(t, remote.URL, remote.URL, 1)
				srv.cfg.Providers["ollama"] = config.ProviderConfig{
					Type: "openai_compatible", BaseURL: local.URL,
					PricingPer1M: map[string]config.ModelPricing{"local-model": {}},
				}
				srv.cfg.Budgets.Session.HardAction = "downgrade"
				srv.cfg.Budgets.Session.DowngradeTarget = "openai:cloud-model"
				srv.guard = budget.NewGuard(store, srv.cfg.Budgets)
				srv.cfg.Cache.L2Semantic.Enabled = true
				srv.cache = cache.NewEngine(store, srv.cfg.Cache, cache.NewOllamaEmbedder(remote.URL, "remote-embedder"))
				if err := srv.guard.Record(context.Background(), "default", "default", 1, 0); err != nil {
					t.Fatal(err)
				}

				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("X-Router-Privacy", "local")
				req.Header.Set("X-Router-Semantic-Cache", "allow")
				req.Header.Set("X-Router-Cache", "force")
				result := httptest.NewRecorder()
				srv.Handler().ServeHTTP(result, req)
				if redirect {
					if result.Code != http.StatusBadGateway || result.Header().Get("Location") != "" {
						t.Fatalf("expected blocked redirect, got %d %v", result.Code, result.Header())
					}
				} else if result.Code != 200 || result.Header().Get("X-Router-Provider") != "ollama" {
					t.Fatalf("expected local dispatch, got %d %v %s", result.Code, result.Header(), result.Body)
				}
			})
		}
	}
	if calls := remoteCalls.Load(); calls != 0 {
		t.Errorf("private requests made %d remote calls", calls)
	}
}

func TestFallbackLimitsAtDispatch(t *testing.T) {
	var calls atomic.Int32
	var rateLimited atomic.Bool
	rateLimited.Store(true)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		if rateLimited.Load() {
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}))
	defer upstream.Close()
	targets := []router.RouteTarget{{Provider: "cloud", Model: "first"}, {Provider: "cloud", Model: "second"}}
	run := func(tracker *ProviderTracker, limit int) (*http.Response, error) {
		resp, _, _, err := executeWithFallbackTracked(context.Background(), targets, tracker,
			map[string]config.ProviderConfig{"cloud": {MaxRPD: limit}}, func(_ router.RouteTarget) (*http.Request, error) {
				return http.NewRequest(http.MethodGet, upstream.URL, nil)
			}, upstream.Client())
		return resp, err
	}

	t.Run("cooldown within fallback chain", func(t *testing.T) {
		tracker := NewProviderTracker()
		resp, err := run(tracker, 0)
		if err != nil || resp == nil || resp.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("expected original upstream 429, got %v %v", resp, err)
		}
		resp.Body.Close()
		if resp, err := run(tracker, 0); err == nil || resp != nil {
			if resp != nil {
				resp.Body.Close()
			}
			t.Fatal("expected exhausted chain to return an error")
		}
		if got := calls.Swap(0); got != 1 {
			t.Errorf("cooldown dispatched %d calls, want 1", got)
		}
	})

	t.Run("concurrent reservations", func(t *testing.T) {
		rateLimited.Store(false)
		tracker := NewProviderTracker()
		var group sync.WaitGroup
		for range 16 {
			group.Add(1)
			go func() {
				defer group.Done()
				resp, _ := run(tracker, 1)
				if resp != nil {
					resp.Body.Close()
				}
			}()
		}
		group.Wait()
		if got := calls.Load(); got != 1 {
			t.Errorf("concurrent dispatch sent %d calls, want 1", got)
		}
	})
}

func TestVerifiedFreeProfileBlocksGenericCloud(t *testing.T) {
	var remoteCalls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		remoteCalls.Add(1)
		w.WriteHeader(http.StatusPaymentRequired)
	}))
	defer remote.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`)
	}))
	defer local.Close()
	srv, store, _ := newTestServer(t, remote.URL, remote.URL, 10000)
	srv.cfg.Providers["anthropic"] = config.ProviderConfig{Type: "anthropic", BaseURL: remote.URL}
	srv.cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: local.URL}
	srv.cfg.Routing.DefaultTarget = "ollama:local-model"
	srv.cfg.Cache.L2Semantic.Enabled = true
	srv.cache = cache.NewEngine(store, srv.cfg.Cache, cache.NewOllamaEmbedder(remote.URL, "remote"))
	for _, tc := range []struct{ path, body string }{
		{"/v1/chat/completions", `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}],"temperature":0}`},
		{"/v1/responses", `{"model":"gpt-4o","input":"hello","temperature":0}`},
		{"/v1/messages", `{"model":"claude-test","max_tokens":8,"messages":[{"role":"user","content":"hello"}],"temperature":0}`},
		{"/v1beta/models/gemini-test:generateContent", `{"contents":[{"role":"user","parts":[{"text":"hello"}]}]}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			send := func(frontier, private bool) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
				req.Header.Set("X-Router-Semantic-Cache", "allow")
				req.Header.Set("X-Router-Cache", "force")
				if frontier {
					req.Header.Set("X-Router-Tier", "frontier")
				}
				if private {
					req.Header.Set("X-Router-Privacy", "local")
				}
				result := httptest.NewRecorder()
				srv.Handler().ServeHTTP(result, req)
				return result
			}
			srv.cfg.FreeCloud.VerifiedOnly = true
			for _, private := range []bool{false, true} {
				if got := send(true, private); got.Code != http.StatusBadGateway {
					t.Fatalf("protected cloud route should fail closed (private=%t), got %d", private, got.Code)
				}
			}
			if got := send(false, false); got.Code != 200 || got.Header().Get("X-Router-Provider") != "ollama" {
				t.Fatalf("verified-free route should use local default, got %d %v %s", got.Code, got.Header(), got.Body)
			}
			if got := send(false, false); got.Code != 200 || got.Header().Get("X-Router-Provider") != "ollama" {
				t.Fatalf("repeat should still attribute the local result to Ollama, got %d %v", got.Code, got.Header())
			}
			if got := remoteCalls.Swap(0); got != 0 {
				t.Fatalf("verified-free profile dispatched %d remote calls", got)
			}
			srv.cfg.FreeCloud.VerifiedOnly = false
			if got := send(false, false); got.Code != http.StatusPaymentRequired {
				t.Fatalf("ordinary mode should retain configured pass-through, got %d", got.Code)
			}
			remoteCalls.Store(0)
		})
	}
}

func TestVerifiedFreeProfilePartitionsExactCache(t *testing.T) {
	srv, store, _ := newTestServer(t, "", "", 10000)
	srv.cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: "http://127.0.0.1:1"}
	srv.cfg.Cache.L1Exact.Enabled = true
	srv.cache = cache.NewEngine(store, srv.cfg.Cache, nil)
	body := []byte(`{"model":"same-model","temperature":0}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	dec := router.Decision{Primary: router.RouteTarget{Provider: "ollama", Model: "same-model"}}
	lookup := func() cache.LookupRequest {
		return srv.buildCacheLookupReq(r, "project", "openai_chat", dec, false, false, body)
	}
	ctx := context.Background()
	write := func(value string) {
		t.Helper()
		if err := srv.cache.Store(ctx, cache.StoreRequest{Lookup: lookup(), ResponseBody: []byte(value)}); err != nil {
			t.Fatal(err)
		}
	}
	read := func(want string) {
		t.Helper()
		result, err := srv.cache.Lookup(ctx, lookup())
		if err != nil || (want == "" && result.Hit) ||
			(want != "" && (!result.Hit || string(result.Entry.ResponseBody) != want)) {
			t.Fatalf("expected cached %q, got %+v, err %v", want, result, err)
		}
	}

	write("ordinary")
	srv.cfg.FreeCloud.VerifiedOnly = true
	read("")
	write("verified")
	read("verified")
	srv.cfg.FreeCloud.VerifiedOnly = false
	read("ordinary")
}
