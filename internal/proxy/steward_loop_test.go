package proxy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestEvaluateAndDemoteModels(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "eval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	now := time.Now().Unix()
	for i := 0; i < 6; i++ {
		if err := store.InsertEvalRun(ctx, storage.EvalRun{TsUTC: now, Model: "provider:degraded", Passed: i == 0}); err != nil {
			t.Fatal(err)
		}
		if err := store.InsertEvalRun(ctx, storage.EvalRun{TsUTC: now, Model: "provider:healthy", Passed: true}); err != nil {
			t.Fatal(err)
		}
		if err := store.InsertEvalRun(ctx, storage.EvalRun{TsUTC: now, Model: "llama-degraded", Passed: i == 0}); err != nil {
			t.Fatal(err)
		}
	}

	tracker := NewProviderTracker()
	cfg := &config.Config{FreeCloud: config.FreeCloudConfig{AttestedProviders: []config.AttestedFreeProviderConfig{{
		Name: "attested", Models: []string{"llama-degraded"},
	}}}}
	demoted, err := EvaluateAndDemoteModels(ctx, store, tracker, cfg, 5, 0.50)
	if err != nil {
		t.Fatal(err)
	}
	if len(demoted) != 2 || !containsString(demoted, "provider:degraded") || !containsString(demoted, "llama-degraded") {
		t.Fatalf("EvaluateAndDemoteModels() = %v, want provider:degraded and llama-degraded", demoted)
	}
	if !tracker.IsModelStale("provider", "degraded") {
		t.Fatal("degraded model was not marked stale")
	}
	if tracker.IsModelStale("provider", "healthy") {
		t.Fatal("healthy model was marked stale")
	}
	if !tracker.IsModelStale("", "llama-degraded") {
		t.Fatal("bare degraded model was not marked stale")
	}
	if !tracker.IsModelStale("attested", "llama-degraded") {
		t.Fatal("bare degraded model was not marked stale for its attested provider")
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
