package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunSmokePassesAllEndpoints(t *testing.T) {
	hits := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		switch r.URL.Path {
		case "/healthz", "/api/dashboard":
			w.WriteHeader(http.StatusOK)
		case "/v1/chat/completions":
			var body struct { Model string `json:"model"` }
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode completion request: %v", err)
			}
			if body.Model != "router/free" {
				t.Errorf("model = %q, want router/free", body.Model)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	var output strings.Builder
	if err := RunSmoke(context.Background(), server.URL, server.Client(), true, &output); err != nil {
		t.Fatalf("RunSmoke() error = %v", err)
	}
	for _, path := range []string{"/healthz", "/api/dashboard", "/v1/chat/completions"} {
		if hits[path] != 1 {
			t.Errorf("%s hits = %d, want 1", path, hits[path])
		}
	}
	if !strings.HasSuffix(output.String(), "smoke: ok\n") {
		t.Errorf("output = %q, want smoke completion", output.String())
	}
}

func TestRunSmokeFailsOnDashboardError(t *testing.T) {
	hits := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		if r.URL.Path == "/api/dashboard" {
			http.Error(w, "dashboard unavailable", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	err := RunSmoke(context.Background(), server.URL, server.Client(), true, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "/api/dashboard") {
		t.Fatalf("RunSmoke() error = %v, want dashboard failure", err)
	}
	if hits["/healthz"] != 1 || hits["/api/dashboard"] != 1 || hits["/v1/chat/completions"] != 0 {
		t.Errorf("request hits = %#v, want health and dashboard only", hits)
	}
}
