package proxy

import (
	"context"
	"sync"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// statsCache amortizes historical routing and metrics queries.
type statsCache struct {
	mu               sync.RWMutex
	ttl              time.Duration
	updatedAt        time.Time
	now              func() time.Time
	shadowSamples    int
	providerStats    []storage.ProviderStats
	errorRate        float64
	fallbackRate     float64
	evalPassRates    map[string]float64
	metricsTTL       time.Duration
	metricsUpdatedAt time.Time
	metricsSummary   storage.MetricsSummary
}

func newStatsCache(ttl time.Duration) *statsCache {
	if ttl <= 0 {
		ttl = 15 * time.Second
	}
	return &statsCache{ttl: ttl, now: time.Now, metricsTTL: 5 * time.Second}
}

func (c *statsCache) get(ctx context.Context, store *storage.Store) (samples int, pstats []storage.ProviderStats, errRate, fbRate float64, evalRates map[string]float64) {
	if c == nil || store == nil {
		return 0, nil, 0, 0, nil
	}
	c.mu.RLock()
	if c.fresh(c.updatedAt, c.ttl) {
		samples, pstats, errRate, fbRate, evalRates = c.routingCopy()
		c.mu.RUnlock()
		return
	}
	c.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.fresh(c.updatedAt, c.ttl) {
		return c.routingCopy()
	}
	shadow, err := store.GetShadowSummary(ctx, 0)
	if err != nil {
		return c.routingCopy()
	}
	providers, err := store.GetProviderStats(ctx, 0)
	if err != nil {
		return c.routingCopy()
	}
	fallback, err := store.GetFallbackRate(ctx, 0)
	if err != nil {
		return c.routingCopy()
	}
	evals, err := store.GetEvalSummary(ctx, 0)
	if err != nil {
		return c.routingCopy()
	}
	var total, errors int64
	for _, provider := range providers {
		total += provider.Requests
		errors += provider.ErrorRequests
	}
	if total > 0 {
		c.errorRate = float64(errors) / float64(total)
	} else {
		c.errorRate = 0
	}
	c.shadowSamples, c.providerStats, c.fallbackRate = int(shadow.TotalSamples), append([]storage.ProviderStats(nil), providers...), fallback
	c.evalPassRates = make(map[string]float64, len(evals))
	for _, eval := range evals {
		c.evalPassRates[eval.Model] = eval.PassRate
	}
	c.updatedAt = c.now()
	return c.routingCopy()
}

func (c *statsCache) routingCopy() (int, []storage.ProviderStats, float64, float64, map[string]float64) {
	providers := append([]storage.ProviderStats(nil), c.providerStats...)
	evals := make(map[string]float64, len(c.evalPassRates))
	for model, rate := range c.evalPassRates {
		evals[model] = rate
	}
	return c.shadowSamples, providers, c.errorRate, c.fallbackRate, evals
}

func (c *statsCache) fresh(updated time.Time, ttl time.Duration) bool {
	return !updated.IsZero() && c.now().Sub(updated) < ttl
}

func (c *statsCache) getMetricsSummary(ctx context.Context, store *storage.Store) (storage.MetricsSummary, error) {
	if c == nil || store == nil {
		return storage.MetricsSummary{}, nil
	}
	c.mu.RLock()
	if c.fresh(c.metricsUpdatedAt, c.metricsTTL) {
		sum := c.metricsSummary
		c.mu.RUnlock()
		return sum, nil
	}
	c.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.fresh(c.metricsUpdatedAt, c.metricsTTL) {
		return c.metricsSummary, nil
	}
	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		return storage.MetricsSummary{}, err
	}
	c.metricsSummary, c.metricsUpdatedAt = sum, c.now()
	return sum, nil
}
