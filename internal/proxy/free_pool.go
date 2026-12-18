package proxy

import (
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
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
		now := time.Now()
		for _, p := range s.cfg.FreeCloud.AttestedProviders {
			if freePoolReason(p, s.cfg.ResolveProviderKey(p.APIKeyEnv) != "", now) != "eligible" {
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

	candidateSpecs := make([]string, len(out))
	for i, candidate := range out {
		candidateSpecs[i] = candidate.Provider + ":" + candidate.Model
	}
	rebalanced := RebalanceFreeCandidates(candidateSpecs, s.tracker)
	for i, spec := range rebalanced {
		out[i], _ = router.ParseTarget(spec)
	}

	if fallback, ok := freePoolLocalFallback(s.cfg); ok {
		out = append(out, fallback)
	}
	if s.warmOllama != nil {
		var indexes []int
		var models []string
		for i, candidate := range out {
			if candidate.Provider == "ollama" {
				indexes = append(indexes, i)
				models = append(models, candidate.Model)
			}
		}
		ordered := PreferWarmOllamaModels(models, s.warmOllama.Snapshot())
		for i, index := range indexes {
			out[index].Model = ordered[i]
		}
	}
	return out, true
}

func freePoolReason(p config.AttestedFreeProviderConfig, credentialPresent bool, now time.Time) string {
	reason := attestedDispatchReason(p, credentialPresent, now)
	if p.ExcludeFromFreePool && reason != "trial_expired" {
		return "excluded_from_free_pool"
	}
	if reason != "" {
		return reason
	}
	return "eligible"
}

func attestedDispatchReason(p config.AttestedFreeProviderConfig, credentialPresent bool, now time.Time) string {
	switch {
	case p.IsTrialExpired(now):
		return "trial_expired"
	case !p.NoBillingAttested:
		return "not_attested"
	case !credentialPresent:
		return "missing_key"
	default:
		return ""
	}
}

func freePoolLocalFallback(cfg *config.Config) (router.RouteTarget, bool) {
	if def, ok := router.ParseTarget(cfg.Routing.DefaultTarget); ok && router.IsLocalProvider(cfg.Providers[def.Provider]) {
		return def, true
	}
	if router.IsLocalProvider(cfg.Providers["ollama"]) {
		return router.RouteTarget{Provider: "ollama", Model: "gemma3:4b"}, true
	}
	return router.RouteTarget{}, false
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
		if p.Name == name && p.NoBillingAttested && !p.IsTrialExpired(time.Now()) && s.cfg.ResolveProviderKey(p.APIKeyEnv) != "" {
			return true
		}
	}
	return false
}
