package proxy

import (
	"math"
	"math/rand"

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
