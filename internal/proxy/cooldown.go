package proxy

import (
	"context"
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
	staleCooldown   = 24 * time.Hour
)

// ProviderHealth summarizes a provider's live cooldown and rate-limit state.
type ProviderHealth struct {
	CoolingDown           bool     `json:"cooling_down"`
	CooldownRemainingSec  int      `json:"cooldown_remaining_sec,omitempty"`
	BillingBlocked        bool     `json:"billing_blocked,omitempty"`
	StaleModels           []string `json:"stale_models,omitempty"`
	MinuteRequests        int      `json:"minute_requests"`
	DayRequests           int      `json:"day_requests"`
	MaxRPM                int      `json:"max_rpm,omitempty"`
	MaxRPD                int      `json:"max_rpd,omitempty"`
	MinuteTokens          int      `json:"minute_tokens"`
	DayTokens             int      `json:"day_tokens"`
	MaxTPM                int      `json:"max_tpm,omitempty"`
	MaxTPD                int      `json:"max_tpd,omitempty"`
	RemainingTokensHeader *int     `json:"remaining_tokens_header,omitempty"`
	DayHeadroomPct        *float64 `json:"day_headroom_pct,omitempty"`
}

type tokenHit struct {
	ts     time.Time
	tokens int
}

type providerState struct {
	cooldownUntil       time.Time
	billingBlockedUntil time.Time
	minuteHits          []time.Time
	dayKey              string
	dayHits             int
	minuteTokenHits     []tokenHit
	dayTokens           int
	tokenReservations   map[string]int
	reservedTokens      int
	remainingTokens     *int
	tokenResetAt        time.Time
}

type modelHealth struct {
	cooldownUntil       time.Time
	consecutiveFailures int
	lastFailure         time.Time
	ewmaLatency         time.Duration
	stale               bool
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

func pruneTokenHits(hits []tokenHit, now time.Time) ([]tokenHit, int) {
	cutoff := now.Add(-60 * time.Second)
	idx := 0
	for idx < len(hits) && !hits[idx].ts.After(cutoff) {
		idx++
	}
	if idx > 0 {
		hits = append([]tokenHit(nil), hits[idx:]...)
	}
	total := 0
	for _, h := range hits {
		total += h.tokens
	}
	return hits, total
}

func utcDayString(now time.Time) string {
	return now.UTC().Format("2006-01-02")
}

// ReserveAttempt checks cooldown and rate limits and records the attempt atomically.
func (t *ProviderTracker) ReserveAttempt(provider string, pCfg config.ProviderConfig) (bool, string) {
	return t.ReserveAttemptWithTokens(provider, pCfg, "", 0)
}

// ReserveAttemptWithTokens admits a request and holds its estimated tokens until settlement.
func (t *ProviderTracker) ReserveAttemptWithTokens(provider string, pCfg config.ProviderConfig, attemptID string, estTokens int) (bool, string) {
	if t == nil {
		return true, ""
	}
	if estTokens < 0 || (estTokens > 0 && attemptID == "") {
		return false, "invalid_reservation"
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now().UTC()
	st := t.stateLocked(provider)
	if now.Before(st.billingBlockedUntil) {
		return false, "billing_blocked"
	}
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
		st.dayTokens = 0
	}
	if pCfg.MaxRPD > 0 && st.dayHits >= pCfg.MaxRPD {
		return false, "max_rpd"
	}
	if _, exists := st.tokenReservations[attemptID]; exists {
		return false, "duplicate_attempt"
	}
	if st.remainingTokens != nil && now.Before(st.tokenResetAt) &&
		(*st.remainingTokens <= 0 || estTokens > *st.remainingTokens-st.reservedTokens) {
		return false, "header_token_limit"
	}
	var minuteTokens int
	st.minuteTokenHits, minuteTokens = pruneTokenHits(st.minuteTokenHits, now)
	minuteHeadroom := pCfg.MaxTPM - minuteTokens - st.reservedTokens
	if pCfg.MaxTPM > 0 && (minuteHeadroom <= 0 || estTokens > minuteHeadroom) {
		return false, "max_tpm"
	}
	dayHeadroom := pCfg.MaxTPD - st.dayTokens - st.reservedTokens
	if pCfg.MaxTPD > 0 && (dayHeadroom <= 0 || estTokens > dayHeadroom) {
		return false, "max_tpd"
	}
	st.minuteHits = append(st.minuteHits, now)
	st.dayHits++
	if attemptID != "" {
		if st.tokenReservations == nil {
			st.tokenReservations = make(map[string]int)
		}
		st.tokenReservations[attemptID] = estTokens
		st.reservedTokens += estTokens
	}
	return true, ""
}

// SettleAttemptTokens replaces a pending estimate with actual usage once.
func (t *ProviderTracker) SettleAttemptTokens(provider, attemptID string, actualTokens int) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.states[provider]
	if st == nil {
		return
	}
	estimate, exists := st.tokenReservations[attemptID]
	if !exists {
		return
	}
	delete(st.tokenReservations, attemptID)
	st.reservedTokens -= estimate
	if actualTokens > 0 {
		st.recordTokenUsage(actualTokens, t.now().UTC())
	}
}

// RecordTokenUsage records token consumption for TPM/TPD tracking.
func (t *ProviderTracker) RecordTokenUsage(provider string, tokens int, now time.Time) {
	if t == nil || tokens <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	t.stateLocked(provider).recordTokenUsage(tokens, now.UTC())
}

func (st *providerState) recordTokenUsage(tokens int, now time.Time) {
	day := utcDayString(now)
	if st.dayKey != day {
		st.dayKey = day
		st.dayHits = 0
		st.dayTokens = 0
	}
	st.minuteTokenHits, _ = pruneTokenHits(st.minuteTokenHits, now)
	st.minuteTokenHits = append(st.minuteTokenHits, tokenHit{ts: now, tokens: tokens})
	st.dayTokens += tokens
}

// UpdateRateLimitHeaders parses x-ratelimit-remaining-tokens and x-ratelimit-reset-tokens.
func (t *ProviderTracker) UpdateRateLimitHeaders(provider string, hdr http.Header, now time.Time) {
	if t == nil || hdr == nil {
		return
	}
	remStr := strings.TrimSpace(hdr.Get("x-ratelimit-remaining-tokens"))
	if remStr == "" {
		return
	}
	rem, err := strconv.Atoi(remStr)
	if err != nil {
		return
	}
	resetDur := 15 * time.Second
	if resetStr := strings.TrimSpace(hdr.Get("x-ratelimit-reset-tokens")); resetStr != "" {
		if d, err := time.ParseDuration(resetStr); err == nil {
			resetDur = d
		} else if secs, err := strconv.Atoi(resetStr); err == nil {
			resetDur = time.Duration(secs) * time.Second
		}
	}
	if resetDur < minCooldown {
		resetDur = minCooldown
	}
	if resetDur > maxCooldown {
		resetDur = maxCooldown
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	st := t.stateLocked(provider)
	st.remainingTokens = &rem
	st.tokenResetAt = now.UTC().Add(resetDur)
}

// MarkBillingBlocked quarantines a provider for 24h after HTTP 402 Payment Required.
func (t *ProviderTracker) MarkBillingBlocked(provider string, now time.Time) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.stateLocked(provider)
	until := now.Add(staleCooldown)
	if until.After(st.billingBlockedUntil) {
		st.billingBlockedUntil = until
	}
}

// MarkCooldown puts provider into cooldown based on Retry-After (seconds or HTTP-date), defaulting to 60s.
func (t *ProviderTracker) MarkCooldown(provider string, retryAfterHeader string, now time.Time) {
	t.markCooldown(context.Background(), provider, retryAfterHeader, now)
}

func (t *ProviderTracker) markCooldown(ctx context.Context, provider string, retryAfterHeader string, now time.Time) {
	if t == nil {
		return
	}
	until := cooldownUntil(ctx, retryAfterHeader, now)
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.stateLocked(provider)
	if until.After(st.cooldownUntil) {
		st.cooldownUntil = until
	}
}

func cooldownUntil(ctx context.Context, header string, now time.Time) time.Time {
	until := now.Add(parseRetryAfter(header, now))
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(until) {
		return deadline
	}
	return until
}

func clampRetryAfter(ctx context.Context, header http.Header, now time.Time) {
	deadline, ok := ctx.Deadline()
	value := strings.TrimSpace(header.Get("Retry-After"))
	if !ok || value == "" {
		return
	}
	remaining := int64(max(0, deadline.Sub(now)) / time.Second)
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		if seconds <= remaining {
			return
		}
	} else if date, err := http.ParseTime(value); err != nil || !date.After(deadline) {
		return
	}
	header.Set("Retry-After", strconv.FormatInt(remaining, 10))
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
		var minuteTokens int
		st.minuteTokenHits, minuteTokens = pruneTokenHits(st.minuteTokenHits, now)
		if st.dayKey != day {
			st.dayKey = day
			st.dayHits = 0
			st.dayTokens = 0
		}
		cooling := now.Before(st.cooldownUntil)
		remSec := 0
		if cooling {
			remSec = int(st.cooldownUntil.Sub(now).Seconds()) + 1
		}
		var remHdr *int
		if st.remainingTokens != nil && now.Before(st.tokenResetAt) {
			v := *st.remainingTokens
			remHdr = &v
		}
		var headroom *float64
		if pCfg.MaxTPD > 0 || pCfg.MaxRPD > 0 {
			pct := 100.0
			if pCfg.MaxTPD > 0 {
				tpdPct := float64(pCfg.MaxTPD-st.dayTokens-st.reservedTokens) * 100.0 / float64(pCfg.MaxTPD)
				if tpdPct < pct {
					pct = tpdPct
				}
			}
			if pCfg.MaxRPD > 0 {
				rpdPct := float64(pCfg.MaxRPD-st.dayHits) * 100.0 / float64(pCfg.MaxRPD)
				if rpdPct < pct {
					pct = rpdPct
				}
			}
			if pct < 0 {
				pct = 0
			}
			headroom = &pct
		}
		out[name] = ProviderHealth{
			CoolingDown:           cooling,
			CooldownRemainingSec:  remSec,
			BillingBlocked:        now.Before(st.billingBlockedUntil),
			MinuteRequests:        len(st.minuteHits),
			DayRequests:           st.dayHits,
			MaxRPM:                pCfg.MaxRPM,
			MaxRPD:                pCfg.MaxRPD,
			MinuteTokens:          minuteTokens,
			DayTokens:             st.dayTokens,
			MaxTPM:                pCfg.MaxTPM,
			MaxTPD:                pCfg.MaxTPD,
			RemainingTokensHeader: remHdr,
			DayHeadroomPct:        headroom,
		}
	}
	for key, mh := range t.modelStates {
		if mh != nil && mh.stale && now.Before(mh.cooldownUntil) {
			if prov, model, ok := strings.Cut(key, ":"); ok {
				if h, exists := out[prov]; exists {
					h.StaleModels = append(h.StaleModels, model)
					sort.Strings(h.StaleModels)
					out[prov] = h
				}
			}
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
		dur = time.Duration(min(max(0, secs), int(maxCooldown/time.Second))) * time.Second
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

// ModelAvgLatencyMs returns the observed EWMA latency in ms for provider/model (0 if unknown).
func (t *ProviderTracker) ModelAvgLatencyMs(provider, model string) int64 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.modelStateLocked(provider, model).ewmaLatency.Milliseconds()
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
