package proxy

import (
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func isFreePoolAlias(model string) bool {
	return model == "router/free" || model == "router/free-fast"
}

func isHeavyFreeModel(model string) bool {
	low := strings.ToLower(model)
	for _, heavy := range []string{"120b", "70b", "49b", "32b", "27b", "command-a", "large", "pro", "ultra"} {
		if strings.Contains(low, heavy) {
			return true
		}
	}
	return strings.Contains(low, "flash") && !strings.Contains(low, "flash-lite")
}

// expandFreePoolCandidates expands router/free or router/free-fast into an ordered list
// of attested free cloud candidates followed by local Ollama fallback.
// When private is true (X-Router-Privacy: local), it fails closed to local Ollama only.
func (s *Server) expandFreePoolCandidates(requestedModel string, private bool, estimatedTokens int, taskKind string) ([]router.RouteTarget, bool) {
	if !isFreePoolAlias(requestedModel) {
		return nil, false
	}

	var cloud []router.RouteTarget
	if !private {
		for _, p := range s.cfg.FreeCloud.AttestedProviders {
			if p.ExcludeFromFreePool || !p.NoBillingAttested || s.cfg.ResolveProviderKey(p.APIKeyEnv) == "" {
				continue
			}
			ranked := s.tracker.RankModels(p.Name, p.Models)
			for _, m := range ranked {
				if s.tracker.IsModelStale(p.Name, m) {
					continue
				}
				cloud = append(cloud, router.RouteTarget{Provider: p.Name, Model: m})
			}
		}
	}

	var heavy, fast []router.RouteTarget
	for _, t := range cloud {
		if isHeavyFreeModel(t.Model) {
			heavy = append(heavy, t)
		} else {
			fast = append(fast, t)
		}
	}

	var out []router.RouteTarget
	if estimatedTokens > 32000 || requestedModel == "router/free" || isBoundedCodingTask(taskKind) {
		out = append(out, heavy...)
		out = append(out, fast...)
	} else {
		out = append(out, fast...)
		out = append(out, heavy...)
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

func (s *Server) isAttestedProvider(name string) bool {
	for _, p := range s.cfg.FreeCloud.AttestedProviders {
		if p.Name == name && p.NoBillingAttested && s.cfg.ResolveProviderKey(p.APIKeyEnv) != "" {
			return true
		}
	}
	return false
}
