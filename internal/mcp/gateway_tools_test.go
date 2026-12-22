package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGatewayToolsAreListed(t *testing.T) {
	want := map[string]bool{"offload_llm": false, "draft_and_verify": false, "ceremony": false, "router_metrics": false, "router_cache_purge": false, "codex_exec": false}
	response := NewServer("").handleRequest(context.Background(), rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "tools/list"})
	result, ok := response.Result.(map[string]any)
	if !ok {
		t.Fatal("tools/list returned no result")
	}
	tools, ok := result["tools"].([]map[string]any)
	if !ok {
		t.Fatalf("tools/list returned unexpected tools value: %T", result["tools"])
	}
	for _, tool := range tools {
		if name, ok := tool["name"].(string); ok {
			if _, exists := want[name]; exists {
				want[name] = true
			}
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("tools/list is missing %q", name)
		}
	}
}

func TestDraftAndVerifyIncludesVerificationAndSavings(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/chat/completions":
			if r.Header.Get("X-Router-Task") != "draft_tests" || r.Header.Get("X-Router-Privacy") != "non-sensitive" {
				t.Errorf("unexpected gateway headers: %v", r.Header)
			}
			var payload map[string]any
			if json.NewDecoder(r.Body).Decode(&payload) != nil || payload["model"] != "router/free" {
				t.Errorf("unexpected gateway payload: %#v", payload)
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"draft"}}]}`))
		case "/metrics/summary":
			_, _ = w.Write([]byte(`{"zero_cost_tokens":120,"saved_tokens":80,"saved_cost_usd":0.12,"zero_cost_tokens_pct":75}`))
		}
	}))
	defer mock.Close()
	for _, tc := range []struct {
		name      string
		verifyErr error
		want      string
	}{{"passed", nil, "verified"}, {"failed", context.DeadlineExceeded, "escalated"}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := NewServer(mock.URL)
			srv.verifyFn = func(context.Context, string) (string, error) { return "check output", tc.verifyErr }
			got := encodeToolResult(srv.callDraftAndVerify(context.Background(), json.RawMessage(`{"prompt":"write tests","verify_cmd":"go test ./..."}`)))
			for _, part := range []string{tc.want, "draft", "frontier_saved=80", "free_share=75.0%"} {
				if !strings.Contains(got, part) {
					t.Errorf("response missing %q: %s", part, got)
				}
			}
			if tc.verifyErr != nil && !strings.Contains(got, "check output") {
				t.Errorf("failure omitted verification output: %s", got)
			}
		})
	}
}

func TestVerifyCommandAllowlist(t *testing.T) {
	accepted := []string{"go test ./...", "go vet ./...", "npm test", "cargo test", "echo ok"}
	for _, command := range accepted {
		if err := validateVerifyCommand(strings.Fields(command)); err != nil {
			t.Errorf("validateVerifyCommand(%q) rejected safe command: %v", command, err)
		}
	}
	rejected := []string{"node -e \"1\"", "go run main.go", "go test -exec sh ./...", "npm exec foo", "sh -c id", "pytest -c x"}
	for _, command := range rejected {
		if err := validateVerifyCommand(strings.Fields(command)); err == nil {
			t.Errorf("validateVerifyCommand(%q) accepted unsafe command", command)
		}
	}
}

func TestCeremonyActionsAndSavings(t *testing.T) {
	var tasks []string
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/chat/completions" {
			tasks = append(tasks, r.Header.Get("X-Router-Task"))
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ceremony result"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"zero_cost_tokens":12,"saved_tokens":9,"saved_cost_usd":0.01,"zero_cost_tokens_pct":50}`))
	}))
	defer mock.Close()
	srv := NewServer(mock.URL)
	for _, args := range []string{`{"action":"commit_msg","context":"changes"}`, `{"action":"pr_summary","context":"changes"}`} {
		got := encodeToolResult(srv.callCeremony(context.Background(), json.RawMessage(args)))
		if strings.Contains(got, `"isError":true`) || !strings.Contains(got, "frontier_saved=9") {
			t.Errorf("ceremony failed or omitted savings: %s", got)
		}
	}
	if strings.Join(tasks, ",") != "commit_msg,pr_summary" {
		t.Fatalf("tasks = %v", tasks)
	}
}

func TestGatewayMetricsFailureIsNonFatal(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics/summary" {
			http.Error(w, "unavailable", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer mock.Close()
	srv := NewServer(mock.URL)
	if got := encodeToolResult(srv.callDraftAndVerify(context.Background(), json.RawMessage(`{"prompt":"draft"}`))); strings.Contains(got, `"isError":true`) {
		t.Fatalf("draft failed when metrics were unavailable: %s", got)
	}
	if got := encodeToolResult(srv.callCeremony(context.Background(), json.RawMessage(`{"action":"pr_summary","context":"changes"}`))); strings.Contains(got, `"isError":true`) {
		t.Fatalf("ceremony failed when metrics were unavailable: %s", got)
	}
}

func encodeToolResult(result map[string]any) string {
	raw, _ := json.Marshal(result)
	return string(raw)
}
