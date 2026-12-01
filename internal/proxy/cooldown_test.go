package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestProviderTrackerCooldownAndCaps(t *testing.T) {
	tr := NewProviderTracker()
	now := time.Date(2026, 11, 30, 4, 0, 0, 0, time.UTC)
	current := now
	tr.now = func() time.Time { return current }
	pCfg := config.ProviderConfig{MaxRPM: 2, MaxRPD: 3}

	for _, at := range []time.Time{now, now.Add(time.Second)} {
		current = at
		if ok, reason := tr.ReserveAttempt("groq", pCfg); !ok {
			t.Fatalf("expected initial reservation, got %s", reason)
		}
	}

	current = now.Add(2 * time.Second)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); ok || reason != "max_rpm" {
		t.Fatalf("expected max_rpm block, got ok=%v reason=%q", ok, reason)
	}

	// After 61s, RPM resets, 3rd attempt hits max_rpd
	later := now.Add(61 * time.Second)
	current = later
	if ok, _ := tr.ReserveAttempt("groq", pCfg); !ok {
		t.Fatalf("expected groq available after minute window")
	}
	current = later.Add(time.Second)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); ok || reason != "max_rpd" {
		t.Fatalf("expected max_rpd block, got ok=%v reason=%q", ok, reason)
	}

	// MarkCooldown with Retry-After: 10
	tr.MarkCooldown("gemini", "10", now)
	current = now.Add(5 * time.Second)
	if ok, reason := tr.ReserveAttempt("gemini", config.ProviderConfig{}); ok || reason != "cooldown" {
		t.Fatalf("expected cooldown block, got ok=%v reason=%q", ok, reason)
	}
	current = now.Add(11 * time.Second)
	if ok, _ := tr.ReserveAttempt("gemini", config.ProviderConfig{}); !ok {
		t.Fatalf("expected gemini available after cooldown expires")
	}
}

func TestProviderQuotaRolloverClockRunsUnderLock(t *testing.T) {
	tracker := NewProviderTracker()
	now := time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC)
	tracker.now = func() time.Time {
		if tracker.mu.TryLock() {
			tracker.mu.Unlock()
			t.Error("quota clock was read outside the reservation lock")
		}
		return now
	}
	providers := map[string]config.ProviderConfig{"cloud": {MaxRPD: 1}}
	if ok, _ := tracker.ReserveAttempt("cloud", providers["cloud"]); !ok {
		t.Fatal("expected reservation before midnight")
	}
	now = now.Add(time.Second)
	if got := tracker.StatusSnapshot(providers)["cloud"].DayRequests; got != 0 {
		t.Fatalf("new UTC day count = %d, want 0", got)
	}
	if ok, _ := tracker.ReserveAttempt("cloud", providers["cloud"]); !ok {
		t.Fatal("expected first reservation after midnight")
	}
	if ok, _ := tracker.ReserveAttempt("cloud", providers["cloud"]); ok {
		t.Fatal("second reservation after midnight exceeded the provider limit")
	}
}

func TestExecuteWithFallbackSkipsCoolingDownProvider(t *testing.T) {
	var primaryCalls, secondaryCalls atomic.Int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		primaryCalls.Add(1)
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer primary.Close()

	secondary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secondaryCalls.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer secondary.Close()

	tr := NewProviderTracker()
	providers := map[string]config.ProviderConfig{
		"groq":   {Type: "openai_compatible", BaseURL: primary.URL},
		"gemini": {Type: "gemini", BaseURL: secondary.URL},
	}
	candidates := []router.RouteTarget{
		{Provider: "groq", Model: "m1"},
		{Provider: "gemini", Model: "m2"},
	}

	build := func(target router.RouteTarget) (*http.Request, error) {
		return http.NewRequest(http.MethodGet, providers[target.Provider].BaseURL, nil)
	}

	// Call 1: primary returns 429 -> marks cooldown -> secondary succeeds
	resp1, win1, _, err := executeWithFallbackTracked(context.Background(), candidates, tr, providers, build, http.DefaultClient)
	if err != nil || resp1.StatusCode != 200 || win1.Provider != "gemini" {
		t.Fatalf("call 1 failed: win=%+v err=%v", win1, err)
	}
	resp1.Body.Close()

	// Call 2: primary should be skipped completely without even hitting primary server
	resp2, win2, _, err := executeWithFallbackTracked(context.Background(), candidates, tr, providers, build, http.DefaultClient)
	if err != nil || resp2.StatusCode != 200 || win2.Provider != "gemini" {
		t.Fatalf("call 2 failed: win=%+v err=%v", win2, err)
	}
	resp2.Body.Close()

	if primaryCalls.Load() != 1 || secondaryCalls.Load() != 2 {
		t.Fatalf("expected primaryCalls=1, secondaryCalls=2, got %d / %d", primaryCalls.Load(), secondaryCalls.Load())
	}
}

func TestRankModelsPassiveHealth(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tr := NewProviderTracker()
	tr.now = func() time.Time { return now }

	models := []string{"m1", "m2", "m3"}
	// Healthy: preserves configured order.
	got := tr.RankModels("openrouter", models)
	if got[0] != "m1" || got[1] != "m2" || got[2] != "m3" {
		t.Fatalf("expected [m1 m2 m3], got %v", got)
	}

	// m1 hits 429 -> demoted behind m2, m3.
	tr.RecordModelFailure("openrouter", "m1", 429, "30", now)
	got = tr.RankModels("openrouter", models)
	if got[0] != "m2" || got[1] != "m3" || got[2] != "m1" {
		t.Fatalf("expected [m2 m3 m1] after m1 429, got %v", got)
	}

	// m2 hits 500 -> demoted behind m3, but still ahead of cooling-down m1.
	tr.RecordModelFailure("openrouter", "m2", 500, "", now)
	got = tr.RankModels("openrouter", models)
	if got[0] != "m3" || got[1] != "m2" || got[2] != "m1" {
		t.Fatalf("expected [m3 m2 m1] after m2 500, got %v", got)
	}

	// m1 succeeds -> recovers to front.
	tr.RecordModelSuccess("openrouter", "m1", 120*time.Millisecond)
	got = tr.RankModels("openrouter", models)
	if got[0] != "m1" || got[1] != "m3" || got[2] != "m2" {
		t.Fatalf("expected [m1 m3 m2] after m1 recovery, got %v", got)
	}
}
