package cache

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestTrigramEmbedderSimilarity(t *testing.T) {
	e := NewTrigramEmbedder()
	ctx := context.Background()
	nearA, _ := e.Embed(ctx, "Summarize the Go test and build output for CI please")
	nearB, _ := e.Embed(ctx, "Summarize the Go test and build output for CI now")
	if similarity := CosineSimilarity(nearA, nearB); similarity <= 0.85 {
		t.Fatalf("near-duplicate similarity = %.3f, want > 0.85", similarity)
	}
	fara, _ := e.Embed(ctx, "Summarize the build output please")
	farb, _ := e.Embed(ctx, "What is the capital of France?")
	if similarity := CosineSimilarity(fara, farb); similarity >= 0.50 {
		t.Fatalf("dissimilar similarity = %.3f, want < 0.50", similarity)
	}
}

func TestTrigramEmbedderEngineL2Hit(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "trigram.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	eng := NewEngine(store, config.CacheConfig{
		L2Semantic: config.L2CacheConfig{Enabled: true, SimilarityThreshold: 0.70, TTLSeconds: 3600, MaxCandidates: 50},
	}, NewTrigramEmbedder())
	ctx := context.Background()
	base := LookupRequest{APIFormat: "openai_chat", TargetModel: "model", RouteNamespace: "project:route", RouteSemanticCache: true, Headers: http.Header{}, PromptText: "Summarize the build output please", Body: []byte(`{"temperature":0.5}`)}
	miss, err := eng.Lookup(ctx, base)
	if err != nil || miss.Hit || len(miss.QueryVec) == 0 {
		t.Fatalf("initial lookup = %+v, err=%v", miss, err)
	}
	if err := eng.Store(ctx, StoreRequest{Lookup: base, LookupRes: miss, ResponseBody: []byte(`{"answer":"summary"}`)}); err != nil {
		t.Fatal(err)
	}
	query := base
	query.PromptText = "  SUMMARIZE the build output please  "
	query.Body = []byte(`{"temperature":0.6}`)
	hit, err := eng.Lookup(ctx, query)
	if err != nil || !hit.Hit || hit.Status != "l2_hit" {
		t.Fatalf("expected l2_hit, got %+v, err=%v", hit, err)
	}
}
