package proxy

import (
	"slices"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

// ApplyAdaptiveCanary promotes shadow.Top to position 0 only when adaptive routing
// is enabled, taskKind is in CanaryTasks, evidence meets MinSamples, and error/fallback
// rates are within configured thresholds. Otherwise it returns candidates unchanged.
func ApplyAdaptiveCanary(
	taskKind string,
	candidates []router.RouteTarget,
	shadow ShadowDecision,
	sampleCount int,
	errorRate float64,
	fallbackRate float64,
	cfg config.AdaptiveRoutingConfig,
) ([]router.RouteTarget, string) {
	if cfg.RollbackToStatic {
		return candidates, "rolled_back"
	}
	if !cfg.Enabled {
		return candidates, "disabled"
	}
	isPromoted := taskKind != "" && slices.Contains(cfg.PromotedTasks, taskKind)
	isCanary := taskKind != "" && slices.Contains(cfg.CanaryTasks, taskKind)
	if !isPromoted && !isCanary {
		return candidates, "task_not_opted_in"
	}
	minSamples := cfg.MinSamples
	if minSamples <= 0 {
		minSamples = 10
	}
	if sampleCount < minSamples {
		return candidates, "sparse_evidence"
	}
	maxErr := cfg.MaxErrorRate
	if maxErr <= 0 {
		maxErr = 0.10
	}
	maxFB := cfg.MaxFallbackRate
	if maxFB <= 0 {
		maxFB = 0.25
	}
	if errorRate > maxErr || fallbackRate > maxFB {
		return candidates, "gate_breached"
	}
	if !shadow.Differs || shadow.Top.Provider == "" {
		return candidates, "aligned"
	}
	out := make([]router.RouteTarget, 0, len(candidates))
	out = append(out, shadow.Top)
	for _, c := range candidates {
		if c != shadow.Top {
			out = append(out, c)
		}
	}
	if isPromoted {
		return out, "promoted"
	}
	return out, "canary_promoted"
}
