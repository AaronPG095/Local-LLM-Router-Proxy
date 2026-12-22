package proxy

import (
	"context"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestReloadPreservesTrigramEmbedder(t *testing.T) {
	cfg := &config.Config{Cache: config.CacheConfig{
		L2Semantic: config.L2CacheConfig{Enabled: true},
	}}
	srv := newTestServerForReload(t, cfg)
	if err := srv.ReloadConfig(cfg); err != nil {
		t.Fatalf("ReloadConfig: %v", err)
	}
	state := srv.snapshot()
	if state.cache == nil {
		t.Fatal("reloaded cache is nil")
	}
	result, err := state.cache.Lookup(context.Background(), cache.LookupRequest{
		RouteSemanticCache: true,
		PromptText:         "draft-aware reload test",
	})
	if err != nil {
		t.Fatalf("cache Lookup: %v", err)
	}
	if len(result.QueryVec) == 0 {
		t.Fatal("reloaded cache did not produce a semantic query vector")
	}
}
