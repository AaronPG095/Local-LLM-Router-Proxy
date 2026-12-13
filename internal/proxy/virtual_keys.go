package proxy

import (
	"net/http"
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func (s *Server) resolveClientScope(r *http.Request) (projectID, sessionID string, vk *config.VirtualKeyConfig) {
	projectID, sessionID = extractScopes(r)

	token := strings.TrimSpace(r.Header.Get("X-Router-Key"))
	if token == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			token = strings.TrimSpace(auth[7:])
		}
	}
	if token == "" {
		return projectID, sessionID, nil
	}

	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	if cfg == nil {
		return projectID, sessionID, nil
	}

	matched, ok := cfg.ResolveVirtualKey(token)
	if !ok {
		return projectID, sessionID, nil
	}
	if matched.ProjectID != "" {
		projectID = matched.ProjectID
	} else if matched.ClientID != "" {
		projectID = matched.ClientID
	}
	if matched.ClientID != "" {
		sessionID = matched.ClientID + ":" + sessionID
	}
	return projectID, sessionID, &matched
}

func (s *Server) budgetGuardForClient(vk *config.VirtualKeyConfig) *budget.Guard {
	s.mu.RLock()
	baseGuard := s.guard
	cfg := s.cfg
	s.mu.RUnlock()
	if vk == nil || cfg == nil {
		return baseGuard
	}
	if vk.MaxSessionTokens <= 0 && vk.MaxDailyTokens <= 0 && vk.MaxDailyCostUSD <= 0 {
		return baseGuard
	}
	budgets := cfg.Budgets
	if vk.MaxSessionTokens > 0 {
		budgets.Session.MaxTokens = vk.MaxSessionTokens
	}
	if vk.MaxDailyTokens > 0 {
		budgets.ProjectDaily.MaxTokens = vk.MaxDailyTokens
	}
	if vk.MaxDailyCostUSD > 0 {
		budgets.ProjectDaily.MaxCostUSD = vk.MaxDailyCostUSD
	}
	return budget.NewGuard(s.store, budgets)
}
