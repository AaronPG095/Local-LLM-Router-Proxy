package proxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func TestQuarantine404And402InTrackerAndFallback(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tr := NewProviderTracker()
	tr.now = func() time.Time { return now }

	tr.RecordModelFailure("groq", "old-model", http.StatusGone, "", now)
	if !tr.IsModelStale("groq", "old-model") {
		t.Fatal("expected old-model to be in 24h stale quarantine")
	}

	tr.MarkBillingBlocked("sambanova", now)
	if ok, reason := tr.ReserveAttempt("sambanova", config.ProviderConfig{}); ok || reason != "billing_blocked" {
		t.Fatalf("expected billing_blocked, got ok=%v reason=%q", ok, reason)
	}

	snap := tr.StatusSnapshot(map[string]config.ProviderConfig{
		"groq":      {},
		"sambanova": {},
	})
	if !snap["sambanova"].BillingBlocked {
		t.Fatal("expected sambanova BillingBlocked=true in StatusSnapshot")
	}
	if len(snap["groq"].StaleModels) != 1 || snap["groq"].StaleModels[0] != "old-model" {
		t.Fatalf("expected groq StaleModels=[old-model], got %v", snap["groq"].StaleModels)
	}
}

func TestRouterFreeStreamingPoolAndPrivacyFailClosed(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	t.Setenv("NVIDIA_API_KEY", "nvapi_test")

	var groqHits atomic.Int32
	groqSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		groqHits.Add(1)
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"model_not_found"}`))
	}))
	defer groqSrv.Close()

	var nvHits atomic.Int32
	nvSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nvHits.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\ndata: [DONE]\n\n"))
	}))
	defer nvSrv.Close()

	var ollamaHits atomic.Int32
	olSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ollamaHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"local-ok"}}]}`))
	}))
	defer olSrv.Close()

	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"groq":   {Type: "openai_compatible", BaseURL: groqSrv.URL, APIKeyEnv: "GROQ_API_KEY"},
			"nvidia": {Type: "openai_compatible", BaseURL: nvSrv.URL, APIKeyEnv: "NVIDIA_API_KEY"},
			"ollama": {Type: "openai_compatible", BaseURL: olSrv.URL},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma3:4b"},
		FreeCloud: config.FreeCloudConfig{
			AttestedProviders: []config.AttestedFreeProviderConfig{
				{Name: "groq", BaseURL: groqSrv.URL, APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true, Models: []string{"deprecated-m"}},
				{Name: "nvidia", BaseURL: nvSrv.URL, APIKeyEnv: "NVIDIA_API_KEY", NoBillingAttested: true, Models: []string{"live-m"}},
			},
		},
	}
	tmpDir := t.TempDir()
	store, err := storage.Open(filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rec, err := telemetry.NewRecorder(store, filepath.Join(tmpDir, "test.jsonl"))
	if err != nil {
		t.Fatal(err)
	}

	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	_ = router.NewEngine

	// 1. Streaming router/free with >8KB prompt: groq 404s -> quarantined, fails over to nvidia SSE.
	bigPrompt := strings.Repeat("a", 9000)
	body := []byte(`{"model":"router/free","stream":true,"messages":[{"role":"user","content":"` + bigPrompt + `"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
	w := httptest.NewRecorder()
	srv.handleOpenAIChat(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "hello") {
		t.Fatalf("expected 200 SSE from nvidia, got %d %s", w.Code, w.Body.String())
	}
	if !srv.tracker.IsModelStale("groq", "deprecated-m") {
		t.Fatal("expected groq deprecated-m to be quarantined after 404")
	}

	// 2. X-Router-Privacy: local must fail closed to ollama only.
	privReq := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"router/free","stream":false,"messages":[{"role":"user","content":"secret"}]}`)))
	privReq.Header.Set("X-Router-Privacy", "local")
	pw := httptest.NewRecorder()
	srv.handleOpenAIChat(pw, privReq)
	if pw.Code != http.StatusOK || !strings.Contains(pw.Body.String(), "local-ok") {
		t.Fatalf("expected 200 from ollama on local privacy, got %d %s", pw.Code, pw.Body.String())
	}
	if ollamaHits.Load() != 1 || nvHits.Load() != 1 {
		t.Fatalf("expected ollamaHits=1 nvHits=1, got %d / %d", ollamaHits.Load(), nvHits.Load())
	}
	_ = io.Discard
}

func TestContextAndCapabilityAwareFreePoolOrdering(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma3:4b"},
		FreeCloud: config.FreeCloudConfig{
			AttestedProviders: []config.AttestedFreeProviderConfig{{
				Name: "groq", BaseURL: "https://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true,
				Models: []string{"llama-3.1-8b-instant", "qwen/qwen3.8-27b"},
			}},
		},
	}
	srv := &Server{cfg: cfg, tracker: NewProviderTracker()}

	// router/free -> heavy 27b first.
	cands, ok := srv.expandFreePoolCandidates("router/free", false, 500, "")
	if !ok || len(cands) < 2 || cands[0].Model != "qwen/qwen3.8-27b" {
		t.Fatalf("expected heavy 27b first for router/free, got %+v", cands)
	}

	// router/free-fast with short prompt -> fast 8b first.
	candsFast, ok := srv.expandFreePoolCandidates("router/free-fast", false, 500, "classify")
	if !ok || len(candsFast) < 2 || candsFast[0].Model != "llama-3.1-8b-instant" {
		t.Fatalf("expected fast 8b first for router/free-fast, got %+v", candsFast)
	}

	// router/free-fast with >32K context -> heavy 27b first.
	candsLong, ok := srv.expandFreePoolCandidates("router/free-fast", false, 40000, "summarize")
	if !ok || len(candsLong) < 2 || candsLong[0].Model != "qwen/qwen3.8-27b" {
		t.Fatalf("expected heavy 27b first for >32K context, got %+v", candsLong)
	}
}

func TestFreePoolRebalancesCoolingProviderBehindHealthy(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	t.Setenv("NVIDIA_API_KEY", "nvapi_test")
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma3:4b"},
		FreeCloud: config.FreeCloudConfig{AttestedProviders: []config.AttestedFreeProviderConfig{
			{Name: "groq", APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true, Models: []string{"llama-3.1-8b-instant"}},
			{Name: "nvidia", APIKeyEnv: "NVIDIA_API_KEY", NoBillingAttested: true, Models: []string{"llama-3.1-8b-instant"}},
		}},
	}
	tracker := NewProviderTracker()
	tracker.MarkCooldown("groq", "30", time.Now())
	srv := &Server{cfg: cfg, tracker: tracker}

	candidates, ok := srv.expandFreePoolCandidates("router/free-fast", false, 500, "classify")
	if !ok || len(candidates) < 3 {
		t.Fatalf("expected cloud candidates and local fallback, got %+v", candidates)
	}
	if candidates[0].Provider != "nvidia" || candidates[1].Provider != "groq" {
		t.Fatalf("expected healthy nvidia before cooling groq, got %+v", candidates)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFreePoolUsesPublicClientUnderVerifiedOnly(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"},
			"groq":   {Type: "openai_compatible", BaseURL: "https://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:gemma3:4b"},
		FreeCloud: config.FreeCloudConfig{
			VerifiedOnly: true,
			AttestedProviders: []config.AttestedFreeProviderConfig{{
				Name: "groq", BaseURL: "https://api.groq.com/openai/v1", APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true,
				Models: []string{"qwen/qwen3.8-27b"},
			}},
		},
	}
	tmpDir := t.TempDir()
	store, err := storage.Open(filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rec, err := telemetry.NewRecorder(store, filepath.Join(tmpDir, "test.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	srv.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"public-ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))}, nil
	})}
	srv.privateClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"private-ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))}, nil
	})}

	// 1. Public router/free without local privacy must use srv.client (groq).
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"router/free","messages":[{"role":"user","content":"hi"}]}`)))
	w := httptest.NewRecorder()
	srv.handleOpenAIChat(w, req)
	if w.Code != http.StatusOK || w.Header().Get("X-Router-Provider") != "groq" {
		t.Fatalf("expected 200 from groq via public client, got %d provider=%q body=%s", w.Code, w.Header().Get("X-Router-Provider"), w.Body.String())
	}

	// 2. X-Router-Privacy: local must use srv.privateClient (ollama).
	privReq := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"router/free","messages":[{"role":"user","content":"secret"}]}`)))
	privReq.Header.Set("X-Router-Privacy", "local")
	pw := httptest.NewRecorder()
	srv.handleOpenAIChat(pw, privReq)
	if pw.Code != http.StatusOK || pw.Header().Get("X-Router-Provider") != "ollama" {
		t.Fatalf("expected 200 from ollama via private client, got %d provider=%q body=%s", pw.Code, pw.Header().Get("X-Router-Provider"), pw.Body.String())
	}
}

func TestCopyRequestHeadersStripsAcceptEncodingAndExtractsGzipUsage(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write([]byte(`{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":123,"completion_tokens":45}}`))
		_ = gz.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(buf.Bytes())
	}))
	defer up.Close()

	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"groq": {Type: "openai_compatible", BaseURL: up.URL, APIKeyEnv: "GROQ_API_KEY"},
		},
		FreeCloud: config.FreeCloudConfig{
			AttestedProviders: []config.AttestedFreeProviderConfig{{
				Name: "groq", BaseURL: up.URL, APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true, Models: []string{"m1"},
			}},
		},
	}
	tmpDir := t.TempDir()
	store, err := storage.Open(filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rec, err := telemetry.NewRecorder(store, filepath.Join(tmpDir, "test.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"router/free","messages":[{"role":"user","content":"hi"}]}`)))
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	srv.handleOpenAIChat(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d %s", w.Code, w.Body.String())
	}
	sum, err := store.GetMetricsSummary(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if sum.PromptTokens != 123 || sum.CompletionTokens != 45 {
		t.Fatalf("expected 123/45 tokens, got %d/%d", sum.PromptTokens, sum.CompletionTokens)
	}
}

func TestExcludeFromFreePoolAllowsExplicitRuleUnderVerifiedOnly(t *testing.T) {
	t.Setenv("SUBQ_API_KEY", "sq_test")
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"},
			"subq":   {Type: "openai_compatible", BaseURL: "https://api.subq.ai/v1", APIKeyEnv: "SUBQ_API_KEY"},
		},
		Routing: config.RoutingConfig{
			DefaultTarget: "ollama:gemma4:e4b",
			Rules: []config.RoutingRule{{
				Name: "subq-long-context", Match: config.MatchRule{ModelAlias: "router/long"}, Target: "subq:subq-savant-1.4",
			}},
		},
		FreeCloud: config.FreeCloudConfig{
			VerifiedOnly: true,
			AttestedProviders: []config.AttestedFreeProviderConfig{{
				Name: "subq", BaseURL: "https://api.subq.ai/v1", APIKeyEnv: "SUBQ_API_KEY", NoBillingAttested: true, ExcludeFromFreePool: true, Models: []string{"subq-savant-1.4"},
			}},
		},
	}
	store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	rec, _ := telemetry.NewRecorder(store, "")
	srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	if cands, ok := srv.expandFreePoolCandidates("router/free", false, 100, ""); !ok || len(cands) != 1 || cands[0].Provider != "ollama" {
		t.Fatalf("expected subq excluded from router/free, got %+v", cands)
	}
	srv.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"subq-ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))}, nil
	})}
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader([]byte(`{"model":"router/long","messages":[{"role":"user","content":"hi"}]}`)))
	w := httptest.NewRecorder()
	srv.handleOpenAIChat(w, req)
	if w.Code != http.StatusOK || w.Header().Get("X-Router-Provider") != "subq" {
		t.Fatalf("expected 200 from subq via router/long, got %d provider=%q body=%s", w.Code, w.Header().Get("X-Router-Provider"), w.Body.String())
	}
}
