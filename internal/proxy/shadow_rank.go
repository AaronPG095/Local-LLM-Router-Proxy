package proxy

import (
	"context"
	"sort"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// ShadowDecision captures the top-ranked candidate proposed by shadow scoring.
type ShadowDecision struct {
	Top                     router.RouteTarget
	Reason                  string
	Differs                 bool
	PredictedLatencyDeltaMs int64
}

// RankEligibleShadow scores eligible candidates by task quality tier, context fit,
// quota headroom, and observed EWMA latency without mutating the static slice.
func RankEligibleShadow(
	candidates []router.RouteTarget,
	taskKind string,
	estimatedTokens int,
	health map[string]ProviderHealth,
	tracker *ProviderTracker,
) ShadowDecision {
	if len(candidates) == 0 {
		return ShadowDecision{}
	}
	staticTop := candidates[0]
	type scored struct {
		target router.RouteTarget
		score  float64
		latMs  int64
		idx    int
	}
	needsHeavy := estimatedTokens > 32000 || isBoundedCodingTask(taskKind)
	items := make([]scored, 0, len(candidates))
	for i, c := range candidates {
		h, hasH := health[c.Provider]
		if hasH && (h.CoolingDown || h.BillingBlocked) {
			continue
		}
		sc := 0.0
		heavy := isHeavyFreeModel(c.Model)
		if needsHeavy && heavy {
			sc += 40
		} else if !needsHeavy && !heavy {
			sc += 25
		}
		headroom := 100.0
		if hasH && h.DayHeadroomPct != nil {
			headroom = *h.DayHeadroomPct
		}
		sc += headroom * 0.3
		lat := tracker.ModelAvgLatencyMs(c.Provider, c.Model)
		if lat > 0 {
			// Prefer faster observed models; cap penalty at 30 points.
			pen := float64(lat) / 200.0
			if pen > 30 {
				pen = 30
			}
			sc -= pen
		}
		items = append(items, scored{target: c, score: sc, latMs: lat, idx: i})
	}
	if len(items) == 0 {
		return ShadowDecision{Top: staticTop, Reason: "no_healthy_candidates"}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].score != items[j].score {
			return items[i].score > items[j].score
		}
		return items[i].idx < items[j].idx
	})
	best := items[0]
	differs := best.target != staticTop
	var delta int64
	staticLat := tracker.ModelAvgLatencyMs(staticTop.Provider, staticTop.Model)
	if staticLat > 0 && best.latMs > 0 {
		delta = staticLat - best.latMs
	}
	reason := "aligned"
	if differs {
		reason = "headroom_latency_rank"
	}
	return ShadowDecision{
		Top:                     best.target,
		Reason:                  reason,
		Differs:                 differs,
		PredictedLatencyDeltaMs: delta,
	}
}

func (s *Server) recordShadowRank(ctx context.Context, requestedModel, taskKind string, estimatedTokens int, candidates []router.RouteTarget) ShadowDecision {
	if len(candidates) == 0 {
		return ShadowDecision{}
	}
	var health map[string]ProviderHealth
	if s.tracker != nil && s.cfg != nil {
		health = s.tracker.StatusSnapshot(s.cfg.Providers)
	}
	dec := RankEligibleShadow(candidates, taskKind, estimatedTokens, health, s.tracker)
	if s.store != nil {
		_ = s.store.InsertShadowRoute(ctx, storage.ShadowRoute{
			TsUTC:                   time.Now().UTC().UnixMilli(),
			TaskKind:                taskKind,
			RequestedModel:          requestedModel,
			EstimatedTokens:         estimatedTokens,
			StaticProvider:          candidates[0].Provider,
			StaticModel:             candidates[0].Model,
			ShadowProvider:          dec.Top.Provider,
			ShadowModel:             dec.Top.Model,
			Differs:                 dec.Differs,
			Reason:                  dec.Reason,
			PredictedLatencyDeltaMs: dec.PredictedLatencyDeltaMs,
		})
	}
	return dec
}
