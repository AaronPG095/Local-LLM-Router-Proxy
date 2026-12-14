package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunCeremonySendsTaskAndWritesCompletion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Router-Task"); got != "pr_summary" {
			t.Errorf("X-Router-Task = %q, want pr_summary", got)
		}
		var body struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if body.Model != "router/free" {
			t.Errorf("model = %q, want router/free", body.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Short PR summary"}}]}`))
	}))
	defer server.Close()

	var output strings.Builder
	if err := RunCeremony(context.Background(), server.URL, server.Client(), "pr_summary", "changes", &output); err != nil {
		t.Fatalf("RunCeremony() error = %v", err)
	}
	if got, want := output.String(), "Short PR summary"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
