package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

const chaosFreeKeyEnv = "LLRP_CHAOS_FREE_KEY"

func chaosServer(t *testing.T, freeURL, ollamaURL string, paidHits *atomic.Int32) *Server {
	t.Helper()
	t.Setenv(chaosFreeKeyEnv, "chaos-test-key")
	paid := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		paidHits.Add(1)
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"paid"}}]}`)
	}))
	t.Cleanup(paid.Close)
	srv, _, _ := newTestServer(t, "http://127.0.0.1:1", "http://127.0.0.1:1", 100000)
	srv.cfg.Providers["free"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: freeURL, APIKeyEnv: chaosFreeKeyEnv}
	srv.cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: ollamaURL}
	srv.cfg.Providers["paid"] = config.ProviderConfig{Type: "openai", BaseURL: paid.URL}
	srv.cfg.Routing.DefaultTarget = "ollama:gemma3:4b"
	srv.cfg.FreeCloud.AttestedProviders = []config.AttestedFreeProviderConfig{{
		Name: "free", BaseURL: freeURL, APIKeyEnv: chaosFreeKeyEnv,
		NoBillingAttested: true, Models: []string{"chaos-free-a", "chaos-free-b"},
	}}
	srv.cfg.Server.MaxFallbackAttempts = 4
	return srv
}

func chaosRequest(ctx context.Context, stream bool) *http.Request {
	body := `{"model":"router/free","stream":` + fmt.Sprint(stream) + `,"messages":[{"role":"user","content":"ping"}]}`
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
	return req
}

func TestChaos429StormNoUnauthorizedPaidFallback(t *testing.T) {
	var freeHits, paidHits atomic.Int32
	free := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		freeHits.Add(1)
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer free.Close()
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer ollama.Close()
	srv := chaosServer(t, free.URL, ollama.URL, &paidHits)
	for i := 0; i < 3; i++ {
		result := httptest.NewRecorder()
		srv.Handler().ServeHTTP(result, chaosRequest(context.Background(), false))
		if result.Code == http.StatusOK || freeHits.Load() == 0 {
			t.Fatalf("attempt %d: expected free upstream failure, got status=%d free hits=%d body=%s", i, result.Code, freeHits.Load(), result.Body)
		}
	}
	if paidHits.Load() != 0 {
		t.Fatalf("paid upstream hits=%d", paidHits.Load())
	}
}

func TestChaos502ErrorsNoUnauthorizedPaidFallback(t *testing.T) {
	var freeHits, paidHits atomic.Int32
	free := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		freeHits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer free.Close()
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer ollama.Close()
	srv := chaosServer(t, free.URL, ollama.URL, &paidHits)
	result := httptest.NewRecorder()
	srv.Handler().ServeHTTP(result, chaosRequest(context.Background(), false))
	if result.Code == http.StatusOK || freeHits.Load() < 2 {
		t.Fatalf("expected clean upstream failure, got status=%d free hits=%d body=%s", result.Code, freeHits.Load(), result.Body)
	}
	if paidHits.Load() != 0 {
		t.Fatalf("paid upstream hits=%d", paidHits.Load())
	}
}

func TestChaosStalledSSEStreamTimeout(t *testing.T) {
	var paidHits atomic.Int32
	free := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer free.Close()
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer ollama.Close()
	srv := chaosServer(t, free.URL, ollama.URL, &paidHits)
	proxy := httptest.NewServer(srv.Handler())
	defer proxy.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, proxy.URL+"/v1/chat/completions", strings.NewReader(
		`{"model":"router/free","stream":true,"messages":[{"role":"user","content":"ping"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("expected partial SSE response before timeout, got error: %v", err)
	}
	body, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(body), "partial") {
		t.Fatalf("expected partial SSE chunk before timeout, got %q", string(body))
	}
	if readErr == nil {
		t.Fatal("expected stream timeout error while reading stalled SSE body")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("stalled stream did not terminate promptly")
	}
	if paidHits.Load() != 0 {
		t.Fatalf("paid upstream hits=%d", paidHits.Load())
	}
}

func TestChaosOllamaRestartRecovery(t *testing.T) {
	var ollamaHits, paidHits atomic.Int32
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if ollamaHits.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"recovered"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	defer ollama.Close()
	srv := chaosServer(t, "http://127.0.0.1:1", ollama.URL, &paidHits)
	srv.cfg.FreeCloud.AttestedProviders = nil
	first := httptest.NewRecorder()
	srv.Handler().ServeHTTP(first, chaosRequest(context.Background(), false))
	if first.Code == http.StatusOK || paidHits.Load() != 0 {
		t.Fatalf("first response=%d paid hits=%d body=%s", first.Code, paidHits.Load(), first.Body)
	}
	second := httptest.NewRecorder()
	srv.Handler().ServeHTTP(second, chaosRequest(context.Background(), false))
	if second.Code != http.StatusOK || !strings.Contains(second.Body.String(), "recovered") {
		t.Fatalf("recovery response=%d body=%s", second.Code, second.Body)
	}
	if paidHits.Load() != 0 {
		t.Fatalf("paid upstream hits=%d", paidHits.Load())
	}
}
