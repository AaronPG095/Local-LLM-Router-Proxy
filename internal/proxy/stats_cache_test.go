package proxy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestStatsCache(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	now := time.Unix(100, 0)
	cache := newStatsCache(15 * time.Second)
	cache.now = func() time.Time { return now }
	insert := func(id, provider string) {
		t.Helper()
		if err := store.InsertRequestLog(ctx, storage.RequestLog{ID: id, TsUTC: now.Unix(), RoutedProvider: provider, StatusCode: 200, TotalMs: 20}); err != nil {
			t.Fatal(err)
		}
	}
	insert("first", "alpha")
	if err := store.InsertShadowRoute(ctx, storage.ShadowRoute{TsUTC: now.Unix(), TaskKind: "test"}); err != nil {
		t.Fatal(err)
	}
	samples, providers, _, _, _ := cache.get(ctx, store)
	if samples != 1 || len(providers) != 1 || providers[0].Provider != "alpha" {
		t.Fatalf("initial routing stats: samples=%d providers=%+v", samples, providers)
	}
	sum, err := cache.getMetricsSummary(ctx, store)
	if err != nil || sum.TotalRequests != 1 {
		t.Fatalf("initial metrics summary: sum=%+v err=%v", sum, err)
	}
	insert("second", "beta")
	if err := store.InsertShadowRoute(ctx, storage.ShadowRoute{TsUTC: now.Unix(), TaskKind: "test"}); err != nil {
		t.Fatal(err)
	}
	samples, providers, _, _, _ = cache.get(ctx, store)
	if samples != 1 || len(providers) != 1 {
		t.Fatalf("routing cache missed within TTL: samples=%d providers=%+v", samples, providers)
	}
	sum, err = cache.getMetricsSummary(ctx, store)
	if err != nil || sum.TotalRequests != 1 {
		t.Fatalf("metrics cache missed within TTL: sum=%+v err=%v", sum, err)
	}
	now = now.Add(15*time.Second + time.Nanosecond)
	samples, providers, _, _, _ = cache.get(ctx, store)
	if samples != 2 || len(providers) != 2 {
		t.Fatalf("routing cache did not refresh: samples=%d providers=%+v", samples, providers)
	}
	sum, err = cache.getMetricsSummary(ctx, store)
	if err != nil || sum.TotalRequests != 2 {
		t.Fatalf("metrics cache did not refresh: sum=%+v err=%v", sum, err)
	}
}
