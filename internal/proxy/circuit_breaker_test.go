package proxy

import (
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestEvaluateAdaptiveCircuitBreaker(t *testing.T) {
	tests := []struct {
		name         string
		samples      int
		errorRate    float64
		fallbackRate float64
		cfg          config.AdaptiveRoutingConfig
		wantBreak    bool
		wantReason   string
	}{
		{
			name:         "disabled",
			samples:      100,
			errorRate:    0.9,
			fallbackRate: 0.9,
			cfg:          config.AdaptiveRoutingConfig{Enabled: false},
			wantBreak:    false,
			wantReason:   "",
		},
		{
			name:         "already rolled back",
			samples:      100,
			errorRate:    0.9,
			fallbackRate: 0.9,
			cfg:          config.AdaptiveRoutingConfig{Enabled: true, RollbackToStatic: true},
			wantBreak:    false,
			wantReason:   "",
		},
		{
			name:         "samples below min",
			samples:      10,
			errorRate:    0.9,
			fallbackRate: 0.9,
			cfg:          config.AdaptiveRoutingConfig{Enabled: true, MinSamples: 20},
			wantBreak:    false,
			wantReason:   "",
		},
		{
			name:         "error rate breached",
			samples:      100,
			errorRate:    0.9,
			fallbackRate: 0.1,
			cfg:          config.AdaptiveRoutingConfig{Enabled: true, MinSamples: 20, MaxErrorRate: 0.5, MaxFallbackRate: 0.5},
			wantBreak:    true,
			wantReason:   "error_rate_breached",
		},
		{
			name:         "fallback rate breached",
			samples:      100,
			errorRate:    0.1,
			fallbackRate: 0.9,
			cfg:          config.AdaptiveRoutingConfig{Enabled: true, MinSamples: 20, MaxErrorRate: 0.5, MaxFallbackRate: 0.5},
			wantBreak:    true,
			wantReason:   "fallback_rate_breached",
		},
		{
			name:         "healthy rates",
			samples:      100,
			errorRate:    0.1,
			fallbackRate: 0.1,
			cfg:          config.AdaptiveRoutingConfig{Enabled: true, MinSamples: 20, MaxErrorRate: 0.5, MaxFallbackRate: 0.5},
			wantBreak:    false,
			wantReason:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBreak, gotReason := EvaluateAdaptiveCircuitBreaker(tt.samples, tt.errorRate, tt.fallbackRate, tt.cfg)
			if gotBreak != tt.wantBreak || gotReason != tt.wantReason {
				t.Fatalf("got (%v, %q), want (%v, %q)", gotBreak, gotReason, tt.wantBreak, tt.wantReason)
			}
		})
	}
}
