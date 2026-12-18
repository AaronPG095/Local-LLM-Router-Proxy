package proxy

import (
	"math/rand"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestScoreQualityHeadroomLatency(t *testing.T) {
	if got := ScoreQualityHeadroomLatency(0.8, 50, 200); got != 0.2 {
		t.Fatalf("expected 0.2, got %v", got)
	}
	if got := ScoreQualityHeadroomLatency(-1, -1, 0); got != 100 {
		t.Fatalf("expected defaults and latency clamp to yield 100, got %v", got)
	}
}

func TestRankCandidatesWithQuality(t *testing.T) {
	candidates := []router.RouteTarget{
		{Provider: "slow", Model: "m"},
		{Provider: "fast", Model: "m"},
		{Provider: "other", Model: "n"},
	}
	tracker := NewProviderTracker()
	tracker.RecordModelSuccess("slow", "m", 200*time.Millisecond)
	tracker.RecordModelSuccess("fast", "m", 100*time.Millisecond)
	tracker.RecordModelSuccess("other", "n", 100*time.Millisecond)
	passRates := map[string]float64{
		"slow:m": 0.99,
		"fast:m": 0.8,
		"n":      0.8,
	}

	got := RankCandidatesWithQuality(candidates, passRates, tracker)
	if got[0].Provider != "fast" || got[1].Provider != "other" || got[2].Provider != "slow" {
		t.Fatalf("unexpected quality ranking: %+v", got)
	}
	if candidates[0].Provider != "slow" {
		t.Fatalf("input candidates were mutated: %+v", candidates)
	}
}

func TestRankWithBandit_Disabled(t *testing.T) {
	candidates := []router.RouteTarget{
		{Provider: "groq", Model: "a"},
		{Provider: "nvidia", Model: "b"},
	}
	stats := map[string]BanditArmStats{
		"groq:a":   {SuccessRate: 0.9, AvgLatencyMs: 100, Pulls: 10},
		"nvidia:b": {SuccessRate: 0.8, AvgLatencyMs: 50, Pulls: 10},
	}
	rng := rand.New(rand.NewSource(1))

	result, mode := RankWithBandit(candidates, stats, 0, rng)
	if mode != "bandit_disabled" {
		t.Fatalf("expected mode bandit_disabled, got %s", mode)
	}
	if len(result) != 2 || result[0].Provider != "groq" || result[1].Provider != "nvidia" {
		t.Fatalf("expected unchanged order, got %+v", result)
	}
}

func TestRankWithBandit_ExploitAndExplore(t *testing.T) {
	candidates := []router.RouteTarget{
		{Provider: "groq", Model: "a"},
		{Provider: "nvidia", Model: "b"},
		{Provider: "cohere", Model: "c"},
	}
	stats := map[string]BanditArmStats{
		"groq:a":   {SuccessRate: 0.95, AvgLatencyMs: 100, Pulls: 1000},
		"nvidia:b": {SuccessRate: 0.99, AvgLatencyMs: 50, Pulls: 1000},
		"cohere:c": {SuccessRate: 0.50, AvgLatencyMs: 100, Pulls: 1},
		"openai:z": {SuccessRate: 1.00, AvgLatencyMs: 1, Pulls: 1}, // ineligible, must not be injected
	}

	// Deterministic exploit (rng.Float64() >= 0.25 with seed 42: first draw is 0.373)
	rngExploit := rand.New(rand.NewSource(42))
	resExploit, mode := RankWithBandit(candidates, stats, 0.25, rngExploit)
	if mode != "bandit_exploit" || resExploit[0].Provider != "nvidia" || len(resExploit) != 3 {
		t.Fatalf("expected bandit_exploit promoting nvidia, got mode=%s res=%+v", mode, resExploit)
	}

	// Deterministic explore (seed 2: first draw is 0.167 < 0.25) with explorePct > 0.25 clamped to 0.25
	rngExplore := rand.New(rand.NewSource(2))
	resExplore, mode := RankWithBandit(candidates, stats, 0.9, rngExplore)
	if mode != "bandit_explore" || resExplore[0].Provider != "cohere" || len(resExplore) != 3 {
		t.Fatalf("expected bandit_explore promoting cohere, got mode=%s res=%+v", mode, resExplore)
	}
}

func TestBuildBanditArmStats(t *testing.T) {
	cands := []router.RouteTarget{
		{Provider: "groq", Model: "m1"},
		{Provider: "nvidia", Model: "m2"},
	}
	pstats := []storage.ProviderStats{
		{Provider: "groq", Requests: 10, ErrorRequests: 1, AvgLatencyMs: 300},
	}
	got := buildBanditArmStats(cands, pstats, nil)
	if got["groq:m1"].Pulls != 10 || got["groq:m1"].SuccessRate != 0.9 || got["groq:m1"].AvgLatencyMs != 300 {
		t.Fatalf("unexpected groq:m1 stats: %+v", got["groq:m1"])
	}
	if got["nvidia:m2"].Pulls != 0 || got["nvidia:m2"].SuccessRate != 1.0 {
		t.Fatalf("unexpected nvidia:m2 stats: %+v", got["nvidia:m2"])
	}
}

func TestBuildBanditArmStatsWithEvalScalesSuccessRate(t *testing.T) {
	cands := []router.RouteTarget{{Provider: "groq", Model: "m1"}}
	pstats := []storage.ProviderStats{{Provider: "groq", Requests: 10, ErrorRequests: 2}}
	got := buildBanditArmStatsWithEval(cands, pstats, nil, map[string]float64{"m1": 0.5})
	if got["groq:m1"].SuccessRate != 0.4 {
		t.Fatalf("expected success rate 0.4 after eval pass rate, got %v", got["groq:m1"].SuccessRate)
	}
}
