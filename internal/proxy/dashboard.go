package proxy

import (
	"encoding/json"
	"net/http"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

type dashboardAdaptiveStatus struct {
	Enabled          bool     `json:"enabled"`
	ProfileVersion   string   `json:"profile_version"`
	PromotedTasks    []string `json:"promoted_tasks,omitempty"`
	RollbackToStatic bool     `json:"rollback_to_static"`
	ShadowSamples    int64    `json:"shadow_samples"`
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "dashboard is loopback-only")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(dashboardHTML)
}

func (s *Server) handleDashboardAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		writeJSONError(w, http.StatusForbidden, "dashboard is loopback-only")
		return
	}

	sum, err := s.store.GetMetricsSummary(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query metrics summary")
		return
	}
	recent, err := s.store.GetRecentRequests(r.Context(), 50)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query recent requests")
		return
	}
	shadowSum, _ := s.store.GetShadowSummary(r.Context(), 0)

	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	adaptive := dashboardAdaptiveStatus{
		RollbackToStatic: s.adaptiveRollback.Load(),
		ShadowSamples:    shadowSum.TotalSamples,
	}
	var providers map[string]ProviderHealth
	if cfg != nil {
		providers = s.tracker.StatusSnapshot(cfg.Providers)
		adaptive.Enabled = cfg.FreeCloud.AdaptiveRouting.Enabled
		adaptive.ProfileVersion = cfg.FreeCloud.AdaptiveRouting.ProfileVersion
		adaptive.PromotedTasks = cfg.FreeCloud.AdaptiveRouting.PromotedTasks
		if cfg.FreeCloud.AdaptiveRouting.RollbackToStatic {
			adaptive.RollbackToStatic = true
		}
	}

	resp := struct {
		Summary        storage.MetricsSummary    `json:"summary"`
		ProviderHealth map[string]ProviderHealth `json:"provider_health,omitempty"`
		RecentRequests []storage.RequestLog      `json:"recent_requests"`
		Adaptive       dashboardAdaptiveStatus   `json:"adaptive"`
	}{
		Summary:        sum,
		ProviderHealth: providers,
		RecentRequests: recent,
		Adaptive:       adaptive,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
