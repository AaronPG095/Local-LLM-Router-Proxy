package storage

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestBudgetReservationConcurrentSettlement(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "router.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	stores := []*Store{first, second}

	var wg sync.WaitGroup
	accepted := make(chan string, 16)
	for i := range cap(accepted) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := fmt.Sprint(i)
			res, err := stores[i%len(stores)].ReserveBudget(ctx, id, "p", "s", 25, .25, 100, 0, 0, 1, false)
			if err != nil {
				t.Error(err)
			} else if res.Reserved {
				accepted <- id
			}
		}()
	}
	wg.Wait()
	close(accepted)
	if len(accepted) != 4 {
		t.Fatalf("admitted %d reservations, want 4", len(accepted))
	}
	for id := range accepted {
		if err := second.SettleBudget(ctx, id, 10, .125); err != nil {
			t.Fatal(err)
		}
		if err := first.SettleBudget(ctx, id, 10, .125); err != nil {
			t.Fatal(err)
		}
	}
	for _, scope := range []BudgetUsage{
		{ScopeType: "session", ScopeKey: "s"},
		{ScopeType: "project_daily", ScopeKey: "p", WindowStartUTC: time.Now().UTC().Truncate(24 * time.Hour).UnixMilli()},
	} {
		usage, err := first.GetBudgetUsage(ctx, scope.ScopeType, scope.ScopeKey, scope.WindowStartUTC)
		if err != nil || usage.TotalTokens != 40 || usage.TotalCostUSD != .5 || usage.RequestCount != 4 {
			t.Fatalf("%s usage %+v, err %v", scope.ScopeType, usage, err)
		}
	}
}

func TestBudgetReservationsExpireOnRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "router.db")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, id := range []string{"stale", "recent"} {
		res, err := store.ReserveBudget(ctx, id, "p", "s", 40, 0, 80, 0, 0, 0, false)
		if err != nil || !res.Reserved {
			t.Fatalf("reserve %s: %+v, %v", id, res, err)
		}
	}
	if _, err := store.DB().Exec("UPDATE budget_reservations SET created_at_ms = ? WHERE attempt_id = 'stale'",
		time.Now().Add(-2*budgetReservationMaxAge).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.SettleBudget(ctx, "stale", 40, 0); err != nil {
		t.Fatal(err)
	}
	res, err := reopened.ReserveBudget(ctx, "next", "p", "s", 40, 0, 80, 0, 0, 0, false)
	if err != nil || !res.Reserved || res.Session.TotalTokens != 80 {
		t.Fatalf("only recent and new estimates should count: %+v, %v", res, err)
	}
	if _, err := reopened.DB().Exec("UPDATE budget_reservations SET created_at_ms = ? WHERE attempt_id = 'recent'",
		time.Now().Add(-2*budgetReservationMaxAge).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	res, err = reopened.ReserveBudget(ctx, "after-ttl", "p", "s", 40, 0, 80, 0, 0, 0, false)
	if err != nil || !res.Reserved || res.Session.TotalTokens != 80 {
		t.Fatalf("expiry should restore headroom without another restart: %+v, %v", res, err)
	}
	if err := reopened.ExpireStaleReservations(ctx, 0); err != nil {
		t.Fatal(err)
	}
	res, err = reopened.ReserveBudget(ctx, "full", "p", "s", 80, 0, 80, 0, 0, 0, false)
	if err != nil || !res.Reserved {
		t.Fatalf("released estimates should restore headroom: %+v, %v", res, err)
	}
}

func TestStoreWALMigrationsBudgetsAndSummary(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "router.db")
	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer store.Close()

	var mode string
	if err := store.DB().QueryRow("PRAGMA journal_mode;").Scan(&mode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Errorf("expected journal_mode=wal, got %q", mode)
	}

	ctx := context.Background()
	if err := store.AddBudgetUsage(ctx, "session", "s1", 0, 500, 0.05); err != nil {
		t.Fatalf("AddBudgetUsage 1: %v", err)
	}
	if err := store.AddBudgetUsage(ctx, "session", "s1", 0, 250, 0.025); err != nil {
		t.Fatalf("AddBudgetUsage 2: %v", err)
	}

	u, err := store.GetBudgetUsage(ctx, "session", "s1", 0)
	if err != nil {
		t.Fatalf("GetBudgetUsage: %v", err)
	}
	if u.TotalTokens != 750 || u.RequestCount != 2 {
		t.Errorf("unexpected budget usage: %+v", u)
	}

	now := time.Now().UTC().UnixMilli()
	logs := []RequestLog{
		{
			ID: "01JTEST1", TsUTC: now, ProjectID: "p1", SessionID: "s1",
			APIFormat: "gemini_native", RequestedModel: "gemini-2.5-flash",
			RoutedProvider: "gemini", RoutedModel: "gemini-2.5-flash",
			StatusCode: 200, CacheStatus: "miss",
			PromptTokens: 100, CompletionTokens: 50, EstimatedCostUSD: 0.001,
			TotalMs: 120, ProxyOverheadMs: 2,
		},
		{
			ID: "01JTEST2", TsUTC: now, ProjectID: "p1", SessionID: "s1",
			APIFormat: "openai_chat", RequestedModel: "gpt-4o",
			RoutedProvider: "ollama", RoutedModel: "qwen2.5-coder:7b",
			StatusCode: 200, CacheStatus: "l1_hit",
			PromptTokens: 200, CompletionTokens: 100, SavedTokens: 300,
			EstimatedCostUSD: 0.0, SavedCostUSD: 0.002,
			TotalMs: 5, ProxyOverheadMs: 1,
		},
	}
	for _, l := range logs {
		if err := store.InsertRequestLog(ctx, l); err != nil {
			t.Fatalf("InsertRequestLog(%s): %v", l.ID, err)
		}
	}

	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		t.Fatalf("GetMetricsSummary: %v", err)
	}
	if sum.TotalRequests != 2 || sum.CacheHits != 1 || sum.SavedTokens != 300 {
		t.Errorf("unexpected summary: %+v", sum)
	}
}

func TestGetFallbackRate(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "fallback.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	rate, err := store.GetFallbackRate(ctx, 0)
	if err != nil || rate != 0 {
		t.Fatalf("expected 0 on empty store, got %v (err=%v)", rate, err)
	}

	now := time.Now().Unix()
	for i, fb := range []int{0, 1, 0, 2} {
		if err := store.InsertRequestLog(ctx, RequestLog{
			ID:               fmt.Sprintf("fb-%d", i),
			TsUTC:            now,
			FallbackAttempts: fb,
			StatusCode:       200,
		}); err != nil {
			t.Fatalf("InsertRequestLog: %v", err)
		}
	}
	rate, err = store.GetFallbackRate(ctx, 0)
	if err != nil {
		t.Fatalf("GetFallbackRate: %v", err)
	}
	if rate != 0.5 {
		t.Fatalf("expected fallback rate 0.5, got %v", rate)
	}
}

func TestMetricsSummaryFreePoolAndPaidFallbacks(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	rows := []RequestLog{
		{ID: "free", TsUTC: 1, EstimatedCostUSD: 0, CacheStatus: "l1_hit"},
		{ID: "paid-fallback", TsUTC: 1, EstimatedCostUSD: 0.01, FallbackAttempts: 1, CacheStatus: "bypass"},
		{ID: "paid", TsUTC: 1, EstimatedCostUSD: 0.02},
		{ID: "free-fallback", TsUTC: 1, EstimatedCostUSD: 0, FallbackAttempts: 1},
	}
	for _, row := range rows {
		if err := store.InsertRequestLog(ctx, row); err != nil {
			t.Fatalf("InsertRequestLog(%s): %v", row.ID, err)
		}
	}

	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		t.Fatalf("GetMetricsSummary: %v", err)
	}
	if sum.FreePoolUtilizationPct != 50 {
		t.Errorf("FreePoolUtilizationPct = %v, want 50", sum.FreePoolUtilizationPct)
	}
	if sum.PaidFallbackCount != 1 {
		t.Errorf("PaidFallbackCount = %d, want 1", sum.PaidFallbackCount)
	}
	if sum.CacheEligibleRequests != 3 || sum.EligibleCacheHitRate != 1.0/3.0 {
		t.Errorf("eligible cache metrics = (%d, %v), want (3, 1/3)", sum.CacheEligibleRequests, sum.EligibleCacheHitRate)
	}
}

func TestGetCacheStatsByRule(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "cache_stats.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()
	ctx := context.Background()
	for _, row := range []RequestLog{
		{ID: "rule-a-hit", TsUTC: 10, RouteRule: "rule-a", CacheStatus: "l1_hit"},
		{ID: "rule-a-miss", TsUTC: 11, RouteRule: "rule-a", CacheStatus: "miss"},
		{ID: "rule-b-hit", TsUTC: 12, RouteRule: "rule-b", CacheStatus: "l2_hit"},
		{ID: "old-hit", TsUTC: 2, RouteRule: "rule-a", CacheStatus: "l1_hit"},
	} {
		if err := store.InsertRequestLog(ctx, row); err != nil {
			t.Fatalf("InsertRequestLog(%s): %v", row.ID, err)
		}
	}
	stats, err := store.GetCacheStatsByRule(ctx, 10)
	if err != nil {
		t.Fatalf("GetCacheStatsByRule: %v", err)
	}
	if len(stats) != 2 || stats[0].Rule != "rule-a" || stats[0].Requests != 2 || stats[0].CacheHits != 1 || stats[0].HitRate != 0.5 {
		t.Fatalf("unexpected rule-a stats: %+v", stats)
	}
	if stats[1].Rule != "rule-b" || stats[1].Requests != 1 || stats[1].CacheHits != 1 || stats[1].HitRate != 1 {
		t.Fatalf("unexpected rule-b stats: %+v", stats[1])
	}
}

func TestGetRecentRequests(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "recent.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	now := time.Now().Unix()
	for i := 0; i < 3; i++ {
		if err := store.InsertRequestLog(ctx, RequestLog{
			ID:             fmt.Sprintf("req-%d", i),
			TsUTC:          now + int64(i),
			RequestedModel: "router/free",
			RoutedProvider: "groq",
			RoutedModel:    "llama-3.3-70b",
			StatusCode:     200,
		}); err != nil {
			t.Fatalf("InsertRequestLog: %v", err)
		}
	}

	got, err := store.GetRecentRequests(ctx, 2)
	if err != nil {
		t.Fatalf("GetRecentRequests: %v", err)
	}
	if len(got) != 2 || got[0].ID != "req-2" || got[1].ID != "req-1" {
		t.Fatalf("unexpected recent requests order/len: %+v", got)
	}
}

func TestGetProjectStats(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "proj.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	now := time.Now().UnixMilli()
	_ = store.InsertRequestLog(ctx, RequestLog{ID: "p1", TsUTC: now, ProjectID: "alpha", PromptTokens: 100, SavedCostUSD: 0.01, StatusCode: 200})
	_ = store.InsertRequestLog(ctx, RequestLog{ID: "p2", TsUTC: now, ProjectID: "alpha", PromptTokens: 50, SavedCostUSD: 0.02, StatusCode: 200})
	_ = store.InsertRequestLog(ctx, RequestLog{ID: "p3", TsUTC: now, ProjectID: "beta", PromptTokens: 40, SavedCostUSD: 0.005, StatusCode: 200})

	got, err := store.GetProjectStats(ctx, 0)
	if err != nil {
		t.Fatalf("GetProjectStats: %v", err)
	}
	if len(got) != 2 || got[0].ProjectID != "alpha" || got[0].Requests != 2 || got[0].TotalTokens != 150 {
		t.Fatalf("unexpected project stats: %+v", got)
	}
	ranged, err := store.GetProjectStatsRange(ctx, now-1, now)
	if err != nil {
		t.Fatalf("GetProjectStatsRange: %v", err)
	}
	if len(ranged) != 2 {
		t.Fatalf("range stats = %+v, want both in-range projects", ranged)
	}
}
