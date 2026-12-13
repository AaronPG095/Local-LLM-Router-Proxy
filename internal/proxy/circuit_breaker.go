package proxy

import "github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"

// EvaluateAdaptiveCircuitBreaker checks whether rolling error or fallback rates
// have breached configured thresholds after MinSamples, tripping auto-rollback.
func EvaluateAdaptiveCircuitBreaker(samples int, errorRate, fallbackRate float64, cfg config.AdaptiveRoutingConfig) (bool, string) {
	if !cfg.Enabled || cfg.RollbackToStatic {
		return false, ""
	}
	minSamples := cfg.MinSamples
	if minSamples <= 0 {
		minSamples = 20
	}
	if samples < minSamples {
		return false, ""
	}
	if cfg.MaxErrorRate > 0 && errorRate > cfg.MaxErrorRate {
		return true, "error_rate_breached"
	}
	if cfg.MaxFallbackRate > 0 && fallbackRate > cfg.MaxFallbackRate {
		return true, "fallback_rate_breached"
	}
	return false, ""
}
