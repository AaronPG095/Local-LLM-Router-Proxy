package proxy

import (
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

// IsInCooldown reports whether provider is currently in cooldown.
func (t *ProviderTracker) IsInCooldown(provider string) bool {
	if t == nil {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	st := t.states[provider]
	return st != nil && t.now().UTC().Before(st.cooldownUntil)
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
