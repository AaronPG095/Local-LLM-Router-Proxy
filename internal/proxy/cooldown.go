package proxy

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

const (
	defaultCooldown = 60 * time.Second
	minCooldown     = 5 * time.Second
	maxCooldown     = 15 * time.Minute
)

// ProviderHealth summarizes a provider's live cooldown and rate-limit state.
type ProviderHealth struct {
	CoolingDown          bool `json:"cooling_down"`
	CooldownRemainingSec int  `json:"cooldown_remaining_sec,omitempty"`
	MinuteRequests       int  `json:"minute_requests"`
	DayRequests          int  `json:"day_requests"`
	MaxRPM               int  `json:"max_rpm,omitempty"`
	MaxRPD               int  `json:"max_rpd,omitempty"`
}

type providerState struct {
	cooldownUntil time.Time
	minuteHits    []time.Time
	dayKey        string
	dayHits       int
}

type modelHealth struct {
	cooldownUntil       time.Time
	consecutiveFailures int
	lastFailure         time.Time
	ewmaLatency         time.Duration
}

// ProviderTracker tracks per-provider 429/529 cooldowns and sliding RPM/RPD counters.
type ProviderTracker struct {
	mu          sync.Mutex
	states      map[string]*providerState
	modelStates map[string]*modelHealth
	now         func() time.Time
}

// NewProviderTracker creates a thread-safe ProviderTracker.
func NewProviderTracker() *ProviderTracker {
	return &ProviderTracker{
		states:      make(map[string]*providerState),
		modelStates: make(map[string]*modelHealth),
		now:         time.Now,
	}
}

func (t *ProviderTracker) stateLocked(provider string) *providerState {
	st, ok := t.states[provider]
	if !ok {
		st = &providerState{}
		t.states[provider] = st
	}
	return st
}

func pruneMinuteHits(hits []time.Time, now time.Time) []time.Time {
	cutoff := now.Add(-60 * time.Second)
	idx := 0
	for idx < len(hits) && !hits[idx].After(cutoff) {
		idx++
	}
	if idx == 0 {
		return hits
	}
	return append([]time.Time(nil), hits[idx:]...)
}

func utcDayString(now time.Time) string {
	return now.UTC().Format("2006-01-02")
}

// ReserveAttempt checks cooldown and rate limits and records the attempt atomically.
func (t *ProviderTracker) ReserveAttempt(provider string, pCfg config.ProviderConfig) (bool, string) {
	if t == nil {
		return true, ""
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now().UTC()
	st := t.stateLocked(provider)
	if now.Before(st.cooldownUntil) {
		return false, "cooldown"
	}

	st.minuteHits = pruneMinuteHits(st.minuteHits, now)
	if pCfg.MaxRPM > 0 && len(st.minuteHits) >= pCfg.MaxRPM {
		return false, "max_rpm"
	}

	day := utcDayString(now)
	if st.dayKey != day {
		st.dayKey = day
		st.dayHits = 0
	}
	if pCfg.MaxRPD > 0 && st.dayHits >= pCfg.MaxRPD {
		return false, "max_rpd"
	}
	st.minuteHits = append(st.minuteHits, now)
	st.dayHits++
	return true, ""
}

// MarkCooldown puts provider into cooldown based on Retry-After (seconds or HTTP-date), defaulting to 60s.
func (t *ProviderTracker) MarkCooldown(provider string, retryAfterHeader string, now time.Time) {
	if t == nil {
		return
	}
	dur := parseRetryAfter(retryAfterHeader, now)
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.stateLocked(provider)
	until := now.Add(dur)
	if until.After(st.cooldownUntil) {
		st.cooldownUntil = until
	}
}

// StatusSnapshot returns live health and quota counters for all configured providers.
func (t *ProviderTracker) StatusSnapshot(providers map[string]config.ProviderConfig) map[string]ProviderHealth {
	out := make(map[string]ProviderHealth, len(providers))
	if t == nil {
		return out
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now().UTC()
	day := utcDayString(now)
	for name, pCfg := range providers {
		st := t.stateLocked(name)
		st.minuteHits = pruneMinuteHits(st.minuteHits, now)
		if st.dayKey != day {
			st.dayKey = day
			st.dayHits = 0
		}
		cooling := now.Before(st.cooldownUntil)
		remSec := 0
		if cooling {
			remSec = int(st.cooldownUntil.Sub(now).Seconds()) + 1
		}
		out[name] = ProviderHealth{
			CoolingDown:          cooling,
			CooldownRemainingSec: remSec,
			MinuteRequests:       len(st.minuteHits),
			DayRequests:          st.dayHits,
			MaxRPM:               pCfg.MaxRPM,
			MaxRPD:               pCfg.MaxRPD,
		}
	}
	return out
}

func parseRetryAfter(header string, now time.Time) time.Duration {
	h := strings.TrimSpace(header)
	if h == "" {
		return defaultCooldown
	}
	var dur time.Duration
	if secs, err := strconv.Atoi(h); err == nil {
		dur = time.Duration(secs) * time.Second
	} else if t, err := http.ParseTime(h); err == nil {
		dur = t.Sub(now)
	} else {
		return defaultCooldown
	}
	if dur < minCooldown {
		return minCooldown
	}
	if dur > maxCooldown {
		return maxCooldown
	}
	return dur
}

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

// RecordModelFailure increments failure count and sets a model-level cooldown on 429/529.
func (t *ProviderTracker) RecordModelFailure(provider, model string, status int, retryAfterHeader string, now time.Time) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.modelStateLocked(provider, model)
	st.consecutiveFailures++
	st.lastFailure = now
	if status == http.StatusTooManyRequests || status == 529 {
		until := now.Add(parseRetryAfter(retryAfterHeader, now))
		if until.After(st.cooldownUntil) {
			st.cooldownUntil = until
		}
	}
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
