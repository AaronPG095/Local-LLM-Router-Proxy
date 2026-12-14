package proxy

import (
	"encoding/json"
	"net/http"
	"strings"
)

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
	if ok {
		provider.Enabled = req.Enabled
		s.cfg.Providers[req.Provider] = provider
	}
	s.mu.Unlock()
	if !ok {
		writeJSONError(w, http.StatusNotFound, "unknown provider")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"provider": req.Provider, "enabled": req.Enabled})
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
