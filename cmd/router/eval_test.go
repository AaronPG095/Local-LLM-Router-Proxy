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

func TestRunEvalPersistsPassingGoldenTasks(t *testing.T) {
	answers := []string{"billing", `{"name":"Mira","order_id":"4815"}`, "The parcel arrived late, but its contents were undamaged."}
	call := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if call >= len(answers) {
			t.Errorf("unexpected request %d", call)
			http.Error(w, "too many", http.StatusInternalServerError)
			return
		}
		answer := answers[call]
		call++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, answer)
	}))
	defer server.Close()
	store, err := storage.Open(filepath.Join(t.TempDir(), "eval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var output strings.Builder
	if err := runEvalWithDeps([]string{"--url", server.URL}, server.Client(), store, &output); err != nil {
		t.Fatal(err)
	}
	if call != 3 {
		t.Fatalf("got %d requests, want 3", call)
	}
	summaries, err := store.GetEvalSummary(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 1 {
		t.Fatalf("got %d model summaries, want 1", len(summaries))
	}
	got := summaries[0]
	if got.Model != "router/free" || got.Runs != 3 || got.Passed != 3 || got.PassRate != 1 {
		t.Fatalf("unexpected summary: %+v", got)
	}
	for _, kind := range []string{"classify", "extract", "summarize"} {
		if !strings.Contains(output.String(), "| "+kind+" | true |") {
			t.Errorf("output missing passing %s row: %s", kind, output.String())
		}
	}
}
