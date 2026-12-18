package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func TestShadowJudgeEvaluateSync(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "eval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	judge := NewShadowJudge(store, 0.5)

	tests := []struct {
		name, model, taskKind string
		req, resp             []byte
		wantPassed            bool
		wantReason            string
	}{
		{
			name: "valid structured response", model: "test-model", taskKind: "json",
			req:        []byte(`{"response_format":{"type":"json_object"}}`),
			resp:       []byte(`{"choices":[{"message":{"content":"{\"ok\":true}"}}]}`),
			wantPassed: true,
		},
		{
			name: "invalid structured response", model: "test-model", taskKind: "json",
			req:        []byte(`{"response_format":{"type":"json_object"}}`),
			resp:       []byte(`{"choices":[{"message":{"content":"not json"}}]}`),
			wantPassed: false, wantReason: "invalid_json_content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passed, reason := judge.EvaluateSync(context.Background(), tt.model, tt.taskKind, tt.req, tt.resp, 17)
			if passed != tt.wantPassed || reason != tt.wantReason {
				t.Fatalf("EvaluateSync() = (%v, %q), want (%v, %q)", passed, reason, tt.wantPassed, tt.wantReason)
			}
		})
	}

	summaries, err := store.GetEvalSummary(context.Background(), time.Now().Unix()-10)
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 1 || summaries[0].Model != "test-model" || summaries[0].Runs != 2 || summaries[0].Passed != 1 {
		t.Fatalf("GetEvalSummary() = %+v, want one test-model summary with 2 runs and 1 pass", summaries)
	}
}

func TestNewServerInitializesShadowJudge(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "server.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	srv := NewServer(&config.Config{}, store, nil, nil)
	if srv.shadowJudge == nil {
		t.Fatal("NewServer() left shadowJudge uninitialized")
	}
}

func TestOpenAIProxyTriggersShadowJudgeOnFreeResponse(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "eval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"local response"}}]}`))
	}))
	defer upstream.Close()

	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: upstream.URL},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:test-model"},
		Budgets: config.BudgetsConfig{
			Session:      config.BudgetScopeConfig{MaxTokens: 100000},
			ProjectDaily: config.BudgetScopeConfig{MaxTokens: 100000},
		},
	}
	recorder, err := telemetry.NewRecorder(store, filepath.Join(t.TempDir(), "telemetry.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(cfg, store, recorder, budget.NewGuard(store, cfg.Budgets))
	srv.shadowJudge = NewShadowJudge(store, 1.0)
	proxy := httptest.NewServer(srv.Handler())
	defer proxy.Close()

	resp, err := http.Post(proxy.URL+"/v1/chat/completions", "application/json", strings.NewReader(`{"model":"test-model","messages":[{"role":"user","content":"hello"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("proxy status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		summaries, err := store.GetEvalSummary(context.Background(), time.Now().Unix()-10)
		if err != nil {
			t.Fatal(err)
		}
		if len(summaries) == 1 && summaries[0].Model == "test-model" && summaries[0].Runs == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("async shadow EvalRun was not persisted; summaries did not include test-model")
}
