package proxy

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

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

