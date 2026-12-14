package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestRealWorkloadSavingsVerification(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "savings.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer store.Close()

	type workload struct {
		task          string
		target        string
		estimatedCost float64
		savedCost     float64
		fallbackTries int
	}

	workloads := []workload{
		{task: "summarize", target: "openai:gpt-6-luna", savedCost: 0.01},
		{task: "classify", target: "openai:gpt-6-luna", savedCost: 0.01},
		{task: "extract", target: "openai:gpt-6-luna", savedCost: 0.01},
		{task: "commit_msg", target: "openai:gpt-6-luna", savedCost: 0.01},
		{task: "draft_tests", target: "openai:gpt-6-luna", savedCost: 0.01},
		{task: "implement_feature", target: "openai:gpt-6-luna", estimatedCost: 0.02},
	}

	ctx := context.Background()
	now := time.Now().UTC().Unix()
	for i, item := range workloads {
		routedTarget := router.EnforceFreeOnlyPolicy(item.task, item.target, false)
		routedProvider, routedModel := "openai", "gpt-6-luna"
		if routedTarget == "router/free" {
			routedProvider, routedModel = "router/free", "ollama:gemma4:e4b"
		}
		if err := store.InsertRequestLog(ctx, storage.RequestLog{
			ID:               "real-workload-" + item.task,
			TsUTC:            now + int64(i),
			RequestedModel:   item.target,
			RoutedProvider:   routedProvider,
			RoutedModel:      routedModel,
			FallbackAttempts: item.fallbackTries,
			StatusCode:       200,
			EstimatedCostUSD: item.estimatedCost,
			SavedCostUSD:     item.savedCost,
		}); err != nil {
			t.Fatalf("InsertRequestLog(%s): %v", item.task, err)
		}
	}

	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		t.Fatalf("GetMetricsSummary: %v", err)
	}
	if sum.FreePoolUtilizationPct < 80.0 {
		t.Errorf("FreePoolUtilizationPct = %.2f, want >= 80.0", sum.FreePoolUtilizationPct)
	}
	if sum.PaidFallbackCount != 0 {
		t.Errorf("PaidFallbackCount = %d, want 0", sum.PaidFallbackCount)
	}
	if sum.SavedCostUSD < 0.05 {
		t.Errorf("SavedCostUSD = %.4f, want >= 0.05", sum.SavedCostUSD)
	}
}
