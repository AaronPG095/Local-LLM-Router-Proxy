package proxy

import (
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func isFreePoolAlias(model string) bool {
	return model == "router/free" || model == "router/free-fast"
}

// expandFreePoolCandidates expands router/free or router/free-fast into an ordered list
// of attested free cloud candidates followed by local Ollama fallback.
// When private is true (X-Router-Privacy: local), it fails closed to local Ollama only.
func (s *Server) expandFreePoolCandidates(requestedModel string, private bool) ([]router.RouteTarget, bool) {
	if !isFreePoolAlias(requestedModel) {
		return nil, false
	}

	var out []router.RouteTarget
	if !private {
		for _, p := range s.cfg.FreeCloud.AttestedProviders {
			if !p.NoBillingAttested || s.cfg.ResolveProviderKey(p.APIKeyEnv) == "" {
				continue
			}
			ranked := s.tracker.RankModels(p.Name, p.Models)
			for _, m := range ranked {
				if s.tracker.IsModelStale(p.Name, m) {
					continue
				}
				out = append(out, router.RouteTarget{Provider: p.Name, Model: m})
			}
		}
	}

	if def, ok := router.ParseTarget(s.cfg.Routing.DefaultTarget); ok && router.IsLocalProvider(s.cfg.Providers[def.Provider]) {
		out = append(out, def)
	} else if ol, exists := s.cfg.Providers["ollama"]; exists && router.IsLocalProvider(ol) {
		out = append(out, router.RouteTarget{Provider: "ollama", Model: "gemma3:4b"})
	}
	return out, true
}

func (s *Server) resolveAttestedKey(provider string) string {
	for _, p := range s.cfg.FreeCloud.AttestedProviders {
		if p.Name == provider {
			return s.cfg.ResolveProviderKey(p.APIKeyEnv)
		}
	}
	return ""
}
