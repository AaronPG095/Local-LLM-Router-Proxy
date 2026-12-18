package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func applyControlOverrides(ctx context.Context, cfgProviders map[string]config.ProviderConfig, store *storage.Store) {
	if store == nil {
		return
	}
	overrides, err := store.ListControlOverrides(ctx)
	if err != nil {
		return
	}
	for key, value := range overrides {
		const prefix = "provider:"
		const suffix = ":enabled"
		if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, suffix) {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(key, prefix), suffix)
		provider, ok := cfgProviders[name]
		if !ok {
			continue
		}
		enabled, err := strconv.ParseBool(value)
		if err == nil {
			provider.Enabled = enabled
			cfgProviders[name] = provider
		}
	}
}

func (s *Server) handleAdminProviderToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "admin endpoints are loopback-only")
		return
	}
	var req struct {
		Provider string `json:"provider"`
		Enabled  bool   `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Provider) == "" {
		writeJSONError(w, http.StatusBadRequest, "invalid provider toggle request")
		return
	}
	req.Provider = strings.TrimSpace(req.Provider)
	s.mu.Lock()
	provider, ok := s.cfg.Providers[req.Provider]
	if !ok {
		s.mu.Unlock()
		writeJSONError(w, http.StatusNotFound, "unknown provider")
		return
	}
	if s.store != nil {
		if err := s.store.SetControlOverride(r.Context(), "provider:"+req.Provider+":enabled", strconv.FormatBool(req.Enabled)); err != nil {
			s.mu.Unlock()
			writeJSONError(w, http.StatusInternalServerError, "failed to persist provider override")
			return
		}
	}
	provider.Enabled = req.Enabled
	s.cfg.Providers[req.Provider] = provider
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"provider": req.Provider, "enabled": req.Enabled})
}

func (s *Server) handleAdminConfigDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "admin endpoints are loopback-only")
		return
	}
	var overrides map[string]string
	var err error
	if s.store != nil {
		overrides, err = s.store.ListControlOverrides(r.Context())
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load control overrides")
		return
	}
	if overrides == nil {
		overrides = map[string]string{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"overrides": overrides})
}

func (s *Server) handleAdminBudgetReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "admin endpoints are loopback-only")
		return
	}
	var req struct {
		Scope string `json:"scope"`
		Key   string `json:"key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid budget reset request")
		return
	}
	req.Scope = strings.TrimSpace(req.Scope)
	req.Key = strings.TrimSpace(req.Key)
	if err := s.store.ResetBudgetUsage(r.Context(), req.Scope, req.Key); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to reset budget usage")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"reset": true})
}
