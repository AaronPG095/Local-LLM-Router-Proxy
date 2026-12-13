package proxy

import (
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestApplyAdaptiveCanaryGatesAndRollback(t *testing.T) {
	cands := []router.RouteTarget{
		{Provider: "groq", Model: "llama-3.1-8b-instant"},
		{Provider: "nvidia", Model: "llama-3.1-8b-instant"},
	}
	shadow := ShadowDecision{
		Top:     router.RouteTarget{Provider: "nvidia", Model: "llama-3.1-8b-instant"},
		Differs: true,
	}
	cfg := config.AdaptiveRoutingConfig{
		Enabled:         true,
		CanaryTasks:     []string{"classify"},
		MinSamples:      10,
		MaxFallbackRate: 0.25,
		MaxErrorRate:    0.10,
	}

	// 1. Sparse evidence -> static order preserved.
	got, reason := ApplyAdaptiveCanary("classify", cands, shadow, 5, 0, 0, cfg)
	if reason != "sparse_evidence" || got[0].Provider != "groq" {
		t.Fatalf("expected sparse_evidence / groq, got %s / %+v", reason, got)
	}

	// 2. Non-opted-in task -> static order preserved.
	got, reason = ApplyAdaptiveCanary("summarize", cands, shadow, 20, 0, 0, cfg)
	if reason != "task_not_opted_in" || got[0].Provider != "groq" {
		t.Fatalf("expected task_not_opted_in / groq, got %s / %+v", reason, got)
	}

	// 3. Breached gate -> static order preserved.
	got, reason = ApplyAdaptiveCanary("classify", cands, shadow, 20, 0.20, 0, cfg)
	if reason != "gate_breached" || got[0].Provider != "groq" {
		t.Fatalf("expected gate_breached / groq, got %s / %+v", reason, got)
	}

	// 4. Clean canary -> promoted.
	got, reason = ApplyAdaptiveCanary("classify", cands, shadow, 20, 0.02, 0.05, cfg)
	if reason != "canary_promoted" || got[0].Provider != "nvidia" {
		t.Fatalf("expected canary_promoted / nvidia, got %s / %+v", reason, got)
	}

	// 5. Rollback drill -> disabling restores static order immediately.
	cfg.Enabled = false
	got, reason = ApplyAdaptiveCanary("classify", cands, shadow, 20, 0.02, 0.05, cfg)
	if reason != "disabled" || got[0].Provider != "groq" {
		t.Fatalf("expected disabled / groq, got %s / %+v", reason, got)
	}
}
