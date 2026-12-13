package proxy

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestComputePrefixHashDeterministicAndMinLength(t *testing.T) {
	shortBody, _ := json.Marshal(map[string]any{
		"messages": []map[string]string{{"role": "system", "content": "too short"}},
	})
	if h := ComputePrefixHash(shortBody); h != "" {
		t.Fatalf("expected empty hash for short prefix, got %q", h)
	}

	sys := strings.Repeat("You are a helpful coding assistant. ", 4)
	body1, _ := json.Marshal(map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": "first question"},
		},
	})
	body2, _ := json.Marshal(map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": "different follow-up question"},
		},
	})
	h1 := ComputePrefixHash(body1)
	h2 := ComputePrefixHash(body2)
	if h1 == "" || h1 != h2 {
		t.Fatalf("expected identical non-empty hash for shared system prefix, got %q vs %q", h1, h2)
	}
}

func TestComputePrefixHashAnthropicSystem(t *testing.T) {
	system := strings.Repeat("Follow these coding guidelines carefully. ", 3)
	bodies := []string{
		`{"system":"` + system + `"}`,
		`{"system":[{"type":"text","text":"` + system + `"}]}`,
	}
	for _, body := range bodies {
		if got := ComputePrefixHash([]byte(body)); got == "" {
			t.Fatalf("expected hash for Anthropic system prefix %s", body[:min(len(body), 40)])
		}
	}
}

func TestComputePrefixHashResponsesInstructionsAndInput(t *testing.T) {
	prefix := strings.Repeat("You are a careful assistant. ", 4)
	for _, body := range []string{
		`{"instructions":"` + prefix + `"}`,
		`{"input":"` + prefix + `"}`,
	} {
		if got := ComputePrefixHash([]byte(body)); got == "" {
			t.Fatalf("expected hash for Responses prefix %s", body[:min(len(body), 40)])
		}
	}
}

func TestPrefixAffinityPreferWarmAndExpiry(t *testing.T) {
	aff := NewPrefixAffinity(5*time.Minute, 8)
	now := time.Now()
	cands := []router.RouteTarget{
		{Provider: "groq", Model: "llama-3.3-70b"},
		{Provider: "nvidia", Model: "qwen3-coder"},
		{Provider: "ollama", Model: "gemma4:e4b"},
	}

	hash := "abc123"
	aff.Record(hash, router.RouteTarget{Provider: "nvidia", Model: "qwen3-coder"}, now)

	promoted, hit := aff.PreferWarm(cands, hash, now.Add(1*time.Minute))
	if !hit || promoted[0].Provider != "nvidia" {
		t.Fatalf("expected nvidia promoted to index 0, got hit=%v cands=%+v", hit, promoted)
	}

	// Ineligible target must not be injected.
	subset := []router.RouteTarget{cands[0], cands[2]}
	notInjected, hit := aff.PreferWarm(subset, hash, now.Add(1*time.Minute))
	if hit || len(notInjected) != 2 || notInjected[0].Provider != "groq" {
		t.Fatalf("expected no injection for ineligible target, got hit=%v cands=%+v", hit, notInjected)
	}

	// Expired entry must miss.
	expired, hit := aff.PreferWarm(cands, hash, now.Add(6*time.Minute))
	if hit || expired[0].Provider != "groq" {
		t.Fatalf("expected miss after TTL expiry, got hit=%v cands=%+v", hit, expired)
	}
}
