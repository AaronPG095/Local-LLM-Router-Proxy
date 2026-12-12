package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestOffloadFreeCloudOptIn(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			return
		}
		if r.Header.Get("X-Router-Free-Cloud") != "allow" ||
			r.Header.Get("X-Router-Task") != "classify" ||
			r.Header.Get("X-Router-Classify-Labels") != `["billing","shipping"]` {
			t.Errorf("missing classification request headers: %v", r.Header)
		}
		w.Header().Set("X-Router-Provider", "openrouter")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"shipping"}}]}`))
	}))
	defer mock.Close()
	result := NewServer(mock.URL).callOffloadLLM(context.Background(),
		json.RawMessage(`{"task":"classify","prompt":"The parcel arrived.","allow_free_cloud":true,"labels":["billing","shipping"]}`))
	encoded, _ := json.Marshal(result)
	if !strings.Contains(string(encoded), "provider=openrouter") || !strings.Contains(string(encoded), "shipping") {
		t.Fatalf("unexpected offload result: %s", encoded)
	}
}

func TestMCPServerInitializeListAndToolCalls(t *testing.T) {
	proxyMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/chat/completions":
			if r.Header.Get("X-Router-Task") != "commit_msg" {
				t.Errorf("expected X-Router-Task=commit_msg, got %q", r.Header.Get("X-Router-Task"))
			}
			w.Header().Set("X-Router-Provider", "ollama")
			w.Header().Set("X-Router-Model", "gemma3:4b")
			w.Header().Set("X-Router-Cache", "miss")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"feat: add mcp offload"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/metrics/summary":
			_, _ = w.Write([]byte(`{"total_requests":5,"saved_tokens":420}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/cache":
			_, _ = w.Write([]byte(`{"deleted":3}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer proxyMock.Close()

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"offload_llm","arguments":{"task":"commit_msg","prompt":"diff --git a/x"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"router_metrics","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"router_cache_purge","arguments":{"namespace":"p1"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	srv := NewServer(proxyMock.URL)
	if err := srv.Serve(strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 JSON-RPC responses (notification skipped), got %d:\n%s", len(lines), out.String())
	}

	var listResp struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &listResp); err != nil || len(listResp.Result.Tools) != 4 {
		t.Fatalf("expected 4 tools in tools/list, got %s", lines[1])
	}

	if !strings.Contains(lines[2], "feat: add mcp offload") || !strings.Contains(lines[2], "provider=ollama") {
		t.Fatalf("unexpected offload_llm response: %s", lines[2])
	}
	if !strings.Contains(lines[3], "420") {
		t.Fatalf("unexpected router_metrics response: %s", lines[3])
	}
	if !strings.Contains(lines[4], "deleted") || !strings.Contains(lines[4], "3") {
		t.Fatalf("unexpected router_cache_purge response: %s", lines[4])
	}
}

func TestSelectOffloadModel(t *testing.T) {
	if got := selectOffloadModel("draft_tests", "non_sensitive"); got != "router/free" {
		t.Fatalf("expected router/free for non_sensitive draft_tests, got %q", got)
	}
	if got := selectOffloadModel("classify", "non_sensitive"); got != "router/free-fast" {
		t.Fatalf("expected router/free-fast for non_sensitive classify, got %q", got)
	}
	if got := selectOffloadModel("draft_tests", "local"); got != "router/local" {
		t.Fatalf("expected router/local for local privacy, got %q", got)
	}
	if got := selectOffloadModel("draft_tests", ""); got != "router/local" {
		t.Fatalf("expected router/local for default privacy, got %q", got)
	}
}

func TestMCPServerCodexExecOverrides(t *testing.T) {
	srv := NewServer("http://127.0.0.1:8787")
	var requests []codexExecRequest
	srv.runCodexFn = func(_ context.Context, req codexExecRequest) (codexExecResult, error) {
		requests = append(requests, req)
		return codexExecResult{Output: "ok"}, nil
	}
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"codex_exec","arguments":{"prompt":"check"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"codex_exec","arguments":{"prompt":"check","model":"gpt-6.3-astra","reasoning_effort":"medium"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"codex_exec","arguments":{"prompt":"check","reasoning_effort":"invalid"}}}`,
	}, "\n")
	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	var overrides [][2]string
	for _, req := range requests {
		overrides = append(overrides, [2]string{req.Model, req.ReasoningEffort})
	}
	if want := [][2]string{{"", ""}, {"gpt-6.3-astra", "medium"}}; !slices.Equal(overrides, want) {
		t.Fatalf("runner overrides = %q, want %q", overrides, want)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[2], `"isError":true`) || !strings.Contains(lines[2], "reasoning_effort") {
		t.Fatalf("expected a reasoning_effort error for the third call, got %s", out.String())
	}
}
