package proxy

import (
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func cacheEmbedder(cfg *config.Config) cache.Embedder {
	var embedder cache.Embedder
	if spec := strings.TrimSpace(cfg.Cache.L2Semantic.EmbeddingProvider); spec != "" {
		if target, ok := router.ParseTarget(spec); ok {
			if provider, exists := cfg.Providers[target.Provider]; exists {
				embedder = cache.NewOllamaEmbedder(provider.BaseURL, target.Model)
			}
		}
	}
	if cfg.Cache.L2Semantic.Enabled && embedder == nil {
		embedder = cache.NewTrigramEmbedder()
	}
	return embedder
}
