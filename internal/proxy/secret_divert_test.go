package proxy

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func TestSecretDivert(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "gsk_test")
	for _, tc := range []struct {
		name       string
		local      bool
		wantStatus int
		wantLocal  bool
	}{
		{name: "cloud only is rejected", wantStatus: http.StatusForbidden},
		{name: "local provider handles secret", local: true, wantStatus: http.StatusOK, wantLocal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cloudHits, localHits atomic.Int32
			cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				cloudHits.Add(1)
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"cloud"}}]}`))
			}))
			defer cloud.Close()
			providers := map[string]config.ProviderConfig{
				"groq": {Type: "openai_compatible", BaseURL: cloud.URL, APIKeyEnv: "GROQ_API_KEY"},
			}
			defaultTarget := "groq:llama-3.3-70b-versatile"
			attested := []config.AttestedFreeProviderConfig{{Name: "groq", BaseURL: cloud.URL, APIKeyEnv: "GROQ_API_KEY", NoBillingAttested: true, Models: []string{"llama-3.3-70b-versatile"}}}
			if tc.local {
				local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					localHits.Add(1)
					_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"local"}}]}`))
				}))
				defer local.Close()
				providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: local.URL}
				defaultTarget = "ollama:gemma3:4b"
			}
			cfg := &config.Config{Providers: providers, Routing: config.RoutingConfig{DefaultTarget: defaultTarget}, FreeCloud: config.FreeCloudConfig{AttestedProviders: attested}}
			store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			rec, err := telemetry.NewRecorder(store, "")
			if err != nil {
				t.Fatal(err)
			}
			srv := NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
			body := []byte(`{"model":"router/free","messages":[{"role":"user","content":"token sk-abcdefghijklmnopqrstuvwxyz1234567890"}]}`)
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
			req.Header.Set("X-Router-Free-Cloud", "allow")
			w := httptest.NewRecorder()
			srv.handleOpenAIChat(w, req)
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", w.Code, tc.wantStatus, w.Body.String())
			}
			if tc.local && (localHits.Load() != 1 || cloudHits.Load() != 0) {
				t.Fatalf("provider hits: local=%d cloud=%d", localHits.Load(), cloudHits.Load())
			}
			if !tc.local && cloudHits.Load() != 0 {
				t.Fatalf("cloud provider received secret; hits=%d", cloudHits.Load())
			}
			if tc.wantLocal && w.Header().Get("X-Router-Provider") != "ollama" {
				t.Fatalf("provider = %q, want ollama", w.Header().Get("X-Router-Provider"))
			}
		})
	}
}
