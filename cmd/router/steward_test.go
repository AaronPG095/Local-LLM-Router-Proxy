package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestRunStewardHealthAndEval(t *testing.T) {
	answers := []string{"billing", `{"name":"Mira","order_id":"4815"}`, "late and undamaged", "billing", `{"name":"Mira","order_id":"4815"}`, "late and undamaged"}
	var healthCalls, evalCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			healthCalls++
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if evalCalls >= len(answers) {
			t.Errorf("unexpected eval request %d", evalCalls)
			http.Error(w, "too many", http.StatusInternalServerError)
			return
		}
		answer := answers[evalCalls]
		evalCalls++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, answer)
	}))
	defer server.Close()
	store, err := storage.Open(filepath.Join(t.TempDir(), "steward.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var output strings.Builder
	if err := RunSteward(t.Context(), server.URL, server.Client(), store, &output); err != nil {
		t.Fatal(err)
	}
	if healthCalls != 1 || evalCalls != 6 {
		t.Fatalf("got %d health checks and %d eval calls, want 1 and 6", healthCalls, evalCalls)
	}
	summaries, err := store.GetEvalSummary(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 2 {
		t.Fatalf("got %d model summaries, want 2", len(summaries))
	}
	if !strings.Contains(output.String(), "ollama:gemma4:e4b") {
		t.Fatalf("output missing local model: %s", output.String())
	}
}

func TestRunStewardRejectsUnhealthyProxy(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "unhealthy", http.StatusInternalServerError)
	}))
	defer server.Close()
	store, err := storage.Open(filepath.Join(t.TempDir(), "steward.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := RunSteward(t.Context(), server.URL, server.Client(), store, &strings.Builder{}); err == nil {
		t.Fatal("expected unhealthy status error")
	}
	if requests != 1 {
		t.Fatalf("got %d requests, want only the health check", requests)
	}
}
