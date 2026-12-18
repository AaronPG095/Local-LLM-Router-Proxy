package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

type serverState struct {
	cfg        *config.Config
	engine     *router.Engine
	cache      *cache.Engine
	geminiFree *geminiFreeAdapter
	guard      *budget.Guard
}

func (s *Server) snapshot() serverState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return serverState{cfg: s.cfg, engine: s.engine, cache: s.cache, geminiFree: s.geminiFree, guard: s.guard}
}

// ReloadConfig validates newCfg and atomically swaps router, cache, budget guard,
// and free-cloud adapter state without interrupting in-flight requests.
func (s *Server) ReloadConfig(newCfg *config.Config) error {
	if newCfg == nil {
		return fmt.Errorf("reload config: nil config")
	}
	eng, err := router.NewEngine(newCfg)
	if err != nil {
		return fmt.Errorf("reload config: %w", err)
	}

	var embedder cache.Embedder
	if spec := strings.TrimSpace(newCfg.Cache.L2Semantic.EmbeddingProvider); spec != "" {
		if t, ok := router.ParseTarget(spec); ok {
			if p, exists := newCfg.Providers[t.Provider]; exists {
				embedder = cache.NewOllamaEmbedder(p.BaseURL, t.Model)
			}
		}
	}
	cacheEng := cache.NewEngine(s.store, newCfg.Cache, embedder)
	geminiFree := newGeminiFreeAdapter(newCfg)
	guard := budget.NewGuard(s.store, newCfg.Budgets)

	s.mu.Lock()
	s.cfg = newCfg
	s.engine = eng
	s.cache = cacheEng
	s.geminiFree = geminiFree
	s.guard = guard
	if s.warmOllama != nil {
		s.warmOllama.SetBaseURL(newCfg.Providers["ollama"].BaseURL)
	}
	s.mu.Unlock()
	return nil
}

// SetConfigReloader configures the reload callback used by POST /admin/reload and StartConfigWatcher.
func (s *Server) SetConfigReloader(cfgPath, credStore string) {
	s.mu.Lock()
	s.reloadFn = func() error {
		s.reloadMu.Lock()
		defer s.reloadMu.Unlock()
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return err
		}
		if err := cfg.LoadCredentials(credStore); err != nil {
			return err
		}
		return s.ReloadConfig(cfg)
	}
	s.mu.Unlock()
}

func (s *Server) handleAdminReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "admin endpoints are loopback-only")
		return
	}

	s.mu.RLock()
	fn := s.reloadFn
	s.mu.RUnlock()
	if fn == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "config reloader not configured")
		return
	}
	if err := fn(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "reloaded"})
}

func (s *Server) handleAdminAdaptiveRollback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "admin endpoints are loopback-only")
		return
	}

	s.adaptiveRollback.Store(true)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"rollback_to_static": true})
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	host := strings.TrimSpace(remoteAddr)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// StartConfigWatcher polls cfgPath for modtime/size changes and triggers hot-reload.
// Invalid edits are logged and ignored so the previous valid config remains active.
func (s *Server) StartConfigWatcher(ctx context.Context, cfgPath, credStore string, interval time.Duration) {
	if s.store != nil && s.tracker != nil {
		StartStewardLoop(ctx, 6*time.Hour, s)
	}
	if s.warmOllama != nil {
		s.warmOllama.StartPoller(ctx, 15*time.Second)
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	var lastMod time.Time
	var lastSize int64
	if info, err := os.Stat(cfgPath); err == nil {
		lastMod = info.ModTime()
		lastSize = info.Size()
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			info, err := os.Stat(cfgPath)
			if err != nil {
				continue
			}
			if info.ModTime().Equal(lastMod) && info.Size() == lastSize {
				continue
			}
			lastMod = info.ModTime()
			lastSize = info.Size()

			s.mu.RLock()
			fn := s.reloadFn
			s.mu.RUnlock()
			if fn == nil {
				continue
			}
			if err := fn(); err != nil {
				log.Printf("config watcher reload failed (keeping previous config): %v", err)
			} else {
				log.Printf("config watcher reloaded %s", cfgPath)
			}
		}
	}
}
