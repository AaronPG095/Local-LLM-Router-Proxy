package proxy

import (
	"math"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestComputeSavingsBaselinePricing(t *testing.T) {
	cfg := &config.Config{Providers: map[string]config.ProviderConfig{
		"openai": {PricingPer1M: map[string]config.ModelPricing{"explicit": {Input: 4, Output: 8, CachedInput: 2}}},
	}}
	s := &Server{cfg: cfg}
	for _, tt := range []struct {
		model    string
		override config.ModelPricing
		want     float64
	}{
		{"router/free", config.ModelPricing{}, 2.295},
		{"router/free-fast", config.ModelPricing{}, 2.295},
		{"router/long", config.ModelPricing{}, 2.295},
		{"router/local", config.ModelPricing{Input: 6, Output: 16, CachedInput: 4}, 3.7},
		{"explicit", config.ModelPricing{Input: 6, Output: 16, CachedInput: 4}, 2.1},
		{"unknown", config.ModelPricing{Input: 6, Output: 16, CachedInput: 4}, 0.1},
		{"router/local", config.ModelPricing{}, 2.295},
	} {
		cfg.Telemetry.BaselinePricingPer1M = tt.override
		baseline, saved, _ := s.computeSavings("openai", tt.model, "ollama", "local", 400_000, 100_000, 150_000, 0.1)
		if math.Abs(baseline-tt.want) > 1e-9 || math.Abs(saved-max(0, tt.want-0.1)) > 1e-9 {
			t.Errorf("%s: baseline %g, saved %g, want baseline %g", tt.model, baseline, saved, tt.want)
		}
	}
}
