package proxy

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestTokenQuotaTPMAndTPDEnforcement(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tr := NewProviderTracker()
	tr.now = func() time.Time { return now }

	pCfg := config.ProviderConfig{MaxTPM: 100, MaxTPD: 150}
	if ok, reason := tr.ReserveAttempt("groq", pCfg); !ok {
		t.Fatalf("expected initial attempt ok, got %q", reason)
	}
	tr.RecordTokenUsage("groq", 100, now)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); ok || reason != "max_tpm" {
		t.Fatalf("expected max_tpm, got ok=%v reason=%q", ok, reason)
	}

	// Advance 61s -> minute window clears, still under 150 TPD.
	now = now.Add(61 * time.Second)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); !ok {
		t.Fatalf("expected attempt ok after minute window, got %q", reason)
	}
	tr.RecordTokenUsage("groq", 50, now)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); ok || reason != "max_tpd" {
		t.Fatalf("expected max_tpd, got ok=%v reason=%q", ok, reason)
	}

	snap := tr.StatusSnapshot(map[string]config.ProviderConfig{"groq": pCfg})
	if snap["groq"].DayTokens != 150 || snap["groq"].DayHeadroomPct == nil || *snap["groq"].DayHeadroomPct != 0 {
		t.Fatalf("unexpected snapshot: %+v", snap["groq"])
	}
}

func TestRateLimitHeaderProactiveBlockAndRecovery(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tr := NewProviderTracker()
	tr.now = func() time.Time { return now }

	hdr := http.Header{}
	hdr.Set("x-ratelimit-remaining-tokens", "0")
	hdr.Set("x-ratelimit-reset-tokens", "30s")
	tr.UpdateRateLimitHeaders("groq", hdr, now)

	if ok, reason := tr.ReserveAttempt("groq", config.ProviderConfig{}); ok || reason != "header_token_limit" {
		t.Fatalf("expected header_token_limit, got ok=%v reason=%q", ok, reason)
	}
	snap := tr.StatusSnapshot(map[string]config.ProviderConfig{"groq": {}})
	if snap["groq"].RemainingTokensHeader == nil || *snap["groq"].RemainingTokensHeader != 0 {
		t.Fatalf("expected RemainingTokensHeader=0, got %+v", snap["groq"])
	}

	// Advance past reset window -> recovers.
	now = now.Add(31 * time.Second)
	if ok, reason := tr.ReserveAttempt("groq", config.ProviderConfig{}); !ok {
		t.Fatalf("expected recovery after reset, got %q", reason)
	}
}

func TestMetricsSummaryZeroCostTokensPct(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "r1", TsUTC: 100, PromptTokens: 60, CompletionTokens: 20, EstimatedCostUSD: 0,
	})
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "r2", TsUTC: 101, PromptTokens: 15, CompletionTokens: 5, EstimatedCostUSD: 0.01,
	})

	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if sum.ZeroCostTokens != 80 || sum.ZeroCostTokensPct != 80.0 {
		t.Fatalf("expected 80 zero-cost tokens (80%%), got %d (%.2f%%)", sum.ZeroCostTokens, sum.ZeroCostTokensPct)
	}
}

func TestGetProviderStats(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "s1", TsUTC: 100, RoutedProvider: "groq", StatusCode: 200, PromptTokens: 40, CompletionTokens: 10, TotalMs: 300,
	})
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "s2", TsUTC: 101, RoutedProvider: "groq", StatusCode: 429, PromptTokens: 0, CompletionTokens: 0, TotalMs: 100,
	})

	stats, err := store.GetProviderStats(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Provider != "groq" || stats[0].Requests != 2 || stats[0].ErrorRequests != 1 || stats[0].TotalTokens != 50 {
		t.Fatalf("unexpected provider stats: %+v", stats)
	}
}
