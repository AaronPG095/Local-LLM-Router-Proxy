package proxy

import (
	"context"
	"math"
	"math/rand"
	"sort"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

const maxBanditExplorePct = 0.25

// BanditArmStats holds observed performance statistics for a candidate provider/model.
type BanditArmStats struct {
	Pulls        int64
	SuccessRate  float64 // [0, 1]
	AvgLatencyMs int64
}

func (s BanditArmStats) meanReward() float64 {
	latencyPenalty := math.Min(1.0, float64(s.AvgLatencyMs)/10000.0) * 0.25
	reward := s.SuccessRate - latencyPenalty
	if reward < 0 {
		return 0
	}
	return reward
}

// ScoreQualityHeadroomLatency combines pass rate and quota headroom, adjusted
// for observed latency. Negative values select their neutral defaults.
func ScoreQualityHeadroomLatency(passRate, headroomPct float64, latencyMs int64) float64 {
	if passRate < 0 {
		passRate = 1.0
	}
	if headroomPct < 0 {
		headroomPct = 100.0
	}
	if latencyMs < 1 {
		latencyMs = 1
	}
	return (passRate * headroomPct) / float64(latencyMs)
}

// RankCandidatesWithQuality returns a stable, quality and latency ranked copy
// of the eligible candidates.
func RankCandidatesWithQuality(candidates []router.RouteTarget, passRates map[string]float64, tracker *ProviderTracker) []router.RouteTarget {
	out := append([]router.RouteTarget(nil), candidates...)
	scores := make([]float64, len(out))
	indices := make([]int, len(out))
	for i, candidate := range out {
		passRate, ok := passRates[candidate.Provider+":"+candidate.Model]
		if !ok {
			passRate, ok = passRates[candidate.Model]
		}
		if !ok {
			passRate = -1
		}
		latencyMs := int64(100)
		if tracker != nil {
			latencyMs = tracker.ModelEWMALatencyMs(candidate.Provider, candidate.Model)
		}
		scores[i] = ScoreQualityHeadroomLatency(passRate, 100.0, latencyMs)
		indices[i] = i
	}
	sort.SliceStable(indices, func(i, j int) bool {
		return scores[indices[i]] > scores[indices[j]]
	})
	ranked := make([]router.RouteTarget, len(out))
	for i, index := range indices {
		ranked[i] = out[index]
	}
	return ranked
}

// RankWithBandit re-ranks already-eligible candidates using a constrained UCB1 bandit.
// explorePct is clamped to [0, 0.25]. Ineligible candidates are never injected.
func RankWithBandit(candidates []router.RouteTarget, stats map[string]BanditArmStats, explorePct float64, rng *rand.Rand) ([]router.RouteTarget, string) {
	if explorePct <= 0 || len(candidates) <= 1 {
		return candidates, "bandit_disabled"
	}
	if explorePct > maxBanditExplorePct {
		explorePct = maxBanditExplorePct
	}

	var totalPulls int64
	for _, c := range candidates {
		if st, ok := stats[c.Provider+":"+c.Model]; ok && st.Pulls > 0 {
			totalPulls += st.Pulls
		}
	}

	explore := rng != nil && rng.Float64() < explorePct
	bestIdx := 0
	bestScore := math.Inf(-1)
	for i, c := range candidates {
		st := stats[c.Provider+":"+c.Model]
		score := st.meanReward()
		if explore {
			score += math.Sqrt(2.0 * math.Log(float64(totalPulls)+1.0) / float64(st.Pulls+1))
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}

	reason := "bandit_exploit"
	if explore {
		reason = "bandit_explore"
	}
	if bestIdx == 0 {
		return candidates, reason
	}
	out := make([]router.RouteTarget, 0, len(candidates))
	out = append(out, candidates[bestIdx])
	out = append(out, candidates[:bestIdx]...)
	out = append(out, candidates[bestIdx+1:]...)
	return out, reason
}

func buildBanditArmStats(candidates []router.RouteTarget, pstats []storage.ProviderStats, tracker *ProviderTracker) map[string]BanditArmStats {
	return buildBanditArmStatsWithEval(candidates, pstats, tracker, nil)
}

func buildBanditArmStatsWithEval(candidates []router.RouteTarget, pstats []storage.ProviderStats, tracker *ProviderTracker, passRates map[string]float64) map[string]BanditArmStats {
	byProvider := make(map[string]storage.ProviderStats, len(pstats))
	for _, ps := range pstats {
		byProvider[ps.Provider] = ps
	}
	out := make(map[string]BanditArmStats, len(candidates))
	for _, c := range candidates {
		ps := byProvider[c.Provider]
		successRate := 1.0
		if ps.Requests > 0 {
			successRate = float64(ps.Requests-ps.ErrorRequests) / float64(ps.Requests)
			if successRate < 0 {
				successRate = 0
			}
		}
		if passRate, ok := passRates[c.Provider+":"+c.Model]; ok {
			successRate *= passRate
		} else if passRate, ok := passRates[c.Model]; ok {
			successRate *= passRate
		}
		avgLat := ps.AvgLatencyMs
		if tracker != nil {
			if mLat := tracker.ModelAvgLatencyMs(c.Provider, c.Model); mLat > 0 {
				avgLat = mLat
			}
		}
		out[c.Provider+":"+c.Model] = BanditArmStats{
			Pulls:        ps.Requests,
			SuccessRate:  successRate,
			AvgLatencyMs: avgLat,
		}
	}
	return out
}

func (s *Server) loadEvalPassRates(ctx context.Context) map[string]float64 {
	if s == nil || s.store == nil {
		return nil
	}
	summaries, err := s.store.GetEvalSummary(ctx, 0)
	if err != nil {
		return nil
	}
	passRates := make(map[string]float64, len(summaries))
	for _, summary := range summaries {
		passRates[summary.Model] = summary.PassRate
	}
	return passRates
}
