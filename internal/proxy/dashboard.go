package proxy

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

type dashboardAdaptiveStatus struct {
	Enabled          bool     `json:"enabled"`
	ProfileVersion   string   `json:"profile_version"`
	PromotedTasks    []string `json:"promoted_tasks,omitempty"`
	RollbackToStatic bool     `json:"rollback_to_static"`
	ShadowSamples    int64    `json:"shadow_samples"`
	BanditExplore    int64    `json:"bandit_explore"`
	BanditExploit    int64    `json:"bandit_exploit"`
	PrivacyDiverts   int64    `json:"privacy_diverts"`
}

type ProviderReadiness struct {
	Enabled         bool `json:"enabled"`
	HasCredentials  bool `json:"has_credentials"`
	BillingAttested bool `json:"billing_attested"`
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
	evalSummary, err := s.store.GetEvalSummary(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query evaluation summary")
		return
	}
	modelSavings, err := s.store.GetModelSavings(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query model savings")
		return
	}
	evalJSON, err := json.Marshal(evalSummary)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to encode evaluation summary")
		return
	}
	savingsJSON, err := json.Marshal(modelSavings)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to encode model savings")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := strings.Replace(string(dashboardHTML), "<script>\n(function () {", "<script>\nwindow.dashboardEvalSummary = "+string(evalJSON)+";\nwindow.dashboardModelSavings = "+string(savingsJSON)+";\n(function () {", 1)
	_, _ = w.Write([]byte(html))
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
	evalSummary, err := s.store.GetEvalSummary(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query evaluation summary")
		return
	}
	modelSavings, err := s.store.GetModelSavings(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query model savings")
		return
	}
	shadowSum, _ := s.store.GetShadowSummary(r.Context(), 0)
	projectStats, _ := s.store.GetProjectStats(r.Context(), 0)
	cacheStatsByRule, err := s.store.GetCacheStatsByRule(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query cache stats by rule")
		return
	}

	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	adaptive := dashboardAdaptiveStatus{
		RollbackToStatic: s.adaptiveRollback.Load(),
		ShadowSamples:    shadowSum.TotalSamples,
		BanditExplore:    s.banditExploreCount.Load(),
		BanditExploit:    s.banditExploitCount.Load(),
		PrivacyDiverts:   s.privacyDivertCount.Load(),
	}
	var providers map[string]ProviderHealth
	readiness := make(map[string]ProviderReadiness)
	effectiveDefaultTarget := ""
	if cfg != nil {
		providers = s.tracker.StatusSnapshot(cfg.Providers)
		effectiveDefaultTarget = cfg.Routing.DefaultTarget
		for name, provider := range cfg.Providers {
			readiness[name] = ProviderReadiness{
				Enabled:        provider.Enabled || name == "ollama",
				HasCredentials: name == "ollama" || provider.APIKeyEnv != "" && os.Getenv(provider.APIKeyEnv) != "",
			}
		}
		for _, provider := range cfg.FreeCloud.AttestedProviders {
			entry := readiness[provider.Name]
			entry.Enabled = true
			entry.HasCredentials = os.Getenv(provider.APIKeyEnv) != ""
			entry.BillingAttested = provider.NoBillingAttested
			readiness[provider.Name] = entry
		}
		adaptive.Enabled = cfg.FreeCloud.AdaptiveRouting.Enabled
		adaptive.ProfileVersion = cfg.FreeCloud.AdaptiveRouting.ProfileVersion
		adaptive.PromotedTasks = cfg.FreeCloud.AdaptiveRouting.PromotedTasks
		if cfg.FreeCloud.AdaptiveRouting.RollbackToStatic {
			adaptive.RollbackToStatic = true
		}
	}

	resp := struct {
		Summary                storage.MetricsSummary       `json:"summary"`
		ProviderHealth         map[string]ProviderHealth    `json:"provider_health,omitempty"`
		ProviderReadiness      map[string]ProviderReadiness `json:"provider_readiness"`
		EffectiveDefaultTarget string                       `json:"effective_default_target"`
		RecentRequests         []storage.RequestLog         `json:"recent_requests"`
		ProjectStats           []storage.ProjectStats       `json:"project_stats,omitempty"`
		CacheStatsByRule       []storage.RuleCacheStats     `json:"cache_stats_by_rule"`
		Adaptive               dashboardAdaptiveStatus      `json:"adaptive"`
		EvalSummary            []storage.EvalModelSummary   `json:"eval_summary"`
		ModelSavings           map[string]float64           `json:"model_savings"`
	}{
		Summary:                sum,
		ProviderHealth:         providers,
		ProviderReadiness:      readiness,
		EffectiveDefaultTarget: effectiveDefaultTarget,
		RecentRequests:         recent,
		ProjectStats:           projectStats,
		CacheStatsByRule:       cacheStatsByRule,
		Adaptive:               adaptive,
		EvalSummary:            evalSummary,
		ModelSavings:           modelSavings,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
