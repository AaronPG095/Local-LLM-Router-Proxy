package proxy

import (
	"context"
	"net/http"
	"sort"
	"time"
)

func (t *ProviderTracker) modelStateLocked(provider, model string) *modelHealth {
	if t.modelStates == nil {
		t.modelStates = make(map[string]*modelHealth)
	}
	key := provider + ":" + model
	st, ok := t.modelStates[key]
	if !ok {
		st = &modelHealth{}
		t.modelStates[key] = st
	}
	return st
}

// RecordModelSuccess resets consecutive failures for provider/model and updates EWMA latency.
func (t *ProviderTracker) RecordModelSuccess(provider, model string, latency time.Duration) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.modelStateLocked(provider, model)
	st.consecutiveFailures = 0
	st.cooldownUntil = time.Time{}
	if st.ewmaLatency == 0 {
		st.ewmaLatency = latency
	} else {
		st.ewmaLatency = (st.ewmaLatency*3 + latency) / 4
	}
}

// ModelAvgLatencyMs returns the observed EWMA latency in ms for provider/model (0 if unknown).
func (t *ProviderTracker) ModelAvgLatencyMs(provider, model string) int64 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	st, ok := t.modelStates[provider+":"+model]
	if !ok || st == nil {
		return 0
	}
	return st.ewmaLatency.Milliseconds()
}

// ModelEWMALatencyMs returns the observed EWMA latency in ms for provider/model (0 if unknown).
func (t *ProviderTracker) ModelEWMALatencyMs(provider, model string) int64 {
	return t.ModelAvgLatencyMs(provider, model)
}

// RecordModelFailure increments failure count and sets a model-level cooldown on 429/529 or 24h quarantine on 404/410.
func (t *ProviderTracker) RecordModelFailure(provider, model string, status int, retryAfterHeader string, now time.Time) {
	t.recordModelFailure(context.Background(), provider, model, status, retryAfterHeader, now)
}

func (t *ProviderTracker) recordModelFailure(ctx context.Context, provider, model string, status int, retryAfterHeader string, now time.Time) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.modelStateLocked(provider, model)
	st.consecutiveFailures++
	st.lastFailure = now
	if status == http.StatusNotFound || status == http.StatusGone {
		st.stale = true
		until := now.Add(staleCooldown)
		if until.After(st.cooldownUntil) {
			st.cooldownUntil = until
		}
		return
	}
	if status == http.StatusTooManyRequests || status == 529 {
		until := cooldownUntil(ctx, retryAfterHeader, now)
		if until.After(st.cooldownUntil) {
			st.cooldownUntil = until
		}
	}
}

// IsModelStale reports whether provider/model is currently in 24h stale quarantine.
func (t *ProviderTracker) IsModelStale(provider, model string) bool {
	if t == nil {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	mh := t.modelStates[provider+":"+model]
	return mh != nil && mh.stale && t.now().UTC().Before(mh.cooldownUntil)
}

// RankModels returns a copy of models stably ordered by passive health:
// non-cooling-down models first, then lower recent failure score (decays after 5m),
// preserving configured order as tiebreaker.
func (t *ProviderTracker) RankModels(provider string, models []string) []string {
	out := append([]string(nil), models...)
	if t == nil || len(out) <= 1 {
		return out
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now().UTC()
	type candidate struct {
		model   string
		origIdx int
		cooling bool
		score   int
	}
	items := make([]candidate, len(out))
	for i, m := range out {
		st := t.modelStates[provider+":"+m]
		cooling := false
		score := 0
		if st != nil {
			cooling = now.Before(st.cooldownUntil)
			if st.consecutiveFailures > 0 && now.Sub(st.lastFailure) < 5*time.Minute {
				score = st.consecutiveFailures
			}
		}
		items[i] = candidate{model: m, origIdx: i, cooling: cooling, score: score}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].cooling != items[j].cooling {
			return !items[i].cooling
		}
		if items[i].score != items[j].score {
			return items[i].score < items[j].score
		}
		return items[i].origIdx < items[j].origIdx
	})
	for i, item := range items {
		out[i] = item.model
	}
	return out
}
