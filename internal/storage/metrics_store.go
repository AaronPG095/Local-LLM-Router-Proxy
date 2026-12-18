package storage

import (
	"context"
	"sort"
)

func (s *Store) GetMetricsSummary(ctx context.Context, sinceUTC int64) (MetricsSummary, error) {
	const aggQ = `
SELECT
    COUNT(*),
    COALESCE(SUM(CASE WHEN cache_status IN ('l1_hit', 'l2_hit') THEN 1 ELSE 0 END), 0),
    COALESCE(SUM(prompt_tokens), 0),
    COALESCE(SUM(completion_tokens), 0),
    COALESCE(SUM(cached_tokens), 0),
    COALESCE(SUM(saved_tokens), 0),
    COALESCE(SUM(estimated_cost_usd), 0.0),
    COALESCE(SUM(saved_cost_usd), 0.0),
    COALESCE(SUM(CASE WHEN estimated_cost_usd = 0 THEN prompt_tokens + completion_tokens ELSE 0 END), 0),
    COUNT(CASE WHEN estimated_cost_usd = 0 THEN 1 END),
    COUNT(CASE WHEN fallback_attempts > 0 AND estimated_cost_usd > 0 THEN 1 END)
FROM requests_log
WHERE ts_utc >= ?`

	var sum MetricsSummary
	var freeRequests int64
	err := s.db.QueryRowContext(ctx, aggQ, sinceUTC).Scan(
		&sum.TotalRequests,
		&sum.CacheHits,
		&sum.PromptTokens,
		&sum.CompletionTokens,
		&sum.CachedTokens,
		&sum.SavedTokens,
		&sum.EstimatedCostUSD,
		&sum.SavedCostUSD,
		&sum.ZeroCostTokens,
		&freeRequests,
		&sum.PaidFallbackCount,
	)
	if err != nil {
		return MetricsSummary{}, err
	}
	if totalTok := sum.PromptTokens + sum.CompletionTokens; totalTok > 0 {
		sum.ZeroCostTokensPct = float64(sum.ZeroCostTokens) * 100.0 / float64(totalTok)
	}
	if sum.TotalRequests > 0 {
		sum.CacheHitRate = float64(sum.CacheHits) / float64(sum.TotalRequests)
		sum.FreePoolUtilizationPct = float64(freeRequests) * 100.0 / float64(sum.TotalRequests)
	}

	const latQ = `SELECT total_ms, proxy_overhead_ms FROM requests_log WHERE ts_utc >= ?`
	rows, err := s.db.QueryContext(ctx, latQ, sinceUTC)
	if err != nil {
		return MetricsSummary{}, err
	}
	defer rows.Close()

	var totals, overheads []int64
	for rows.Next() {
		var t, o int64
		if err := rows.Scan(&t, &o); err != nil {
			return MetricsSummary{}, err
		}
		totals = append(totals, t)
		overheads = append(overheads, o)
	}
	if err := rows.Err(); err != nil {
		return MetricsSummary{}, err
	}

	sum.P50TotalMs = percentile(totals, 0.50)
	sum.P95TotalMs = percentile(totals, 0.95)
	sum.P50OverheadMs = percentile(overheads, 0.50)
	sum.P95OverheadMs = percentile(overheads, 0.95)
	return sum, nil
}

func percentile(vals []int64, p float64) int64 {
	if len(vals) == 0 {
		return 0
	}
	sorted := append([]int64(nil), vals...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(float64(len(sorted)-1) * p)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// ProviderStats summarizes per-provider request, error, token, and latency metrics.
type ProviderStats struct {
	Provider      string `json:"provider"`
	Requests      int64  `json:"requests"`
	ErrorRequests int64  `json:"error_requests"`
	TotalTokens   int64  `json:"total_tokens"`
	AvgLatencyMs  int64  `json:"avg_latency_ms"`
}

// RuleCacheStats summarizes cache performance for one routing rule.
type RuleCacheStats struct {
	Rule      string  `json:"rule"`
	Requests  int64   `json:"requests"`
	CacheHits int64   `json:"cache_hits"`
	HitRate   float64 `json:"hit_rate"`
}

// GetCacheStatsByRule returns request and cache-hit counts grouped by route rule.
func (s *Store) GetCacheStatsByRule(ctx context.Context, sinceUTC int64) ([]RuleCacheStats, error) {
	const q = `
SELECT COALESCE(NULLIF(route_rule, ''), 'default'), COUNT(*),
       COALESCE(SUM(CASE WHEN cache_status IN ('l1_hit', 'l2_hit') THEN 1 ELSE 0 END), 0)
FROM requests_log
WHERE ts_utc >= ?
GROUP BY COALESCE(NULLIF(route_rule, ''), 'default')
ORDER BY COUNT(*) DESC, 1 ASC`
	rows, err := s.db.QueryContext(ctx, q, sinceUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RuleCacheStats
	for rows.Next() {
		var stats RuleCacheStats
		if err := rows.Scan(&stats.Rule, &stats.Requests, &stats.CacheHits); err != nil {
			return nil, err
		}
		if stats.Requests > 0 {
			stats.HitRate = float64(stats.CacheHits) / float64(stats.Requests)
		}
		out = append(out, stats)
	}
	return out, rows.Err()
}

// GetProviderStats returns per-provider aggregated stats since sinceUTC.
func (s *Store) GetProviderStats(ctx context.Context, sinceUTC int64) ([]ProviderStats, error) {
	const q = `
SELECT
    routed_provider,
    COUNT(*),
    COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0),
    COALESCE(SUM(prompt_tokens + completion_tokens), 0),
    CAST(COALESCE(AVG(total_ms), 0) AS INTEGER)
FROM requests_log
WHERE ts_utc >= ?
GROUP BY routed_provider
ORDER BY COUNT(*) DESC, routed_provider ASC`

	rows, err := s.db.QueryContext(ctx, q, sinceUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProviderStats
	for rows.Next() {
		var ps ProviderStats
		if err := rows.Scan(&ps.Provider, &ps.Requests, &ps.ErrorRequests, &ps.TotalTokens, &ps.AvgLatencyMs); err != nil {
			return nil, err
		}
		out = append(out, ps)
	}
	return out, rows.Err()
}

// ShadowRoute records a non-intrusive shadow ranking observation without prompt content.
type ShadowRoute struct {
	TsUTC                   int64  `json:"ts_utc"`
	TaskKind                string `json:"task_kind"`
	RequestedModel          string `json:"requested_model"`
	EstimatedTokens         int    `json:"estimated_tokens"`
	StaticProvider          string `json:"static_provider"`
	StaticModel             string `json:"static_model"`
	ShadowProvider          string `json:"shadow_provider"`
	ShadowModel             string `json:"shadow_model"`
	Differs                 bool   `json:"differs"`
	Reason                  string `json:"reason"`
	PredictedLatencyDeltaMs int64  `json:"predicted_latency_delta_ms"`
}

// ShadowSummary aggregates shadow ranking observations for telemetry and canary gates.
type ShadowSummary struct {
	TotalSamples               int64   `json:"total_samples"`
	DiffCount                  int64   `json:"diff_count"`
	DiffRate                   float64 `json:"diff_rate"`
	AvgPredictedLatencyDeltaMs int64   `json:"avg_predicted_latency_delta_ms"`
}

// InsertShadowRoute persists one shadow-ranking observation (metadata only, zero prompt text).
func (s *Store) InsertShadowRoute(ctx context.Context, sr ShadowRoute) error {
	if s == nil || s.db == nil {
		return nil
	}
	differs := 0
	if sr.Differs {
		differs = 1
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO shadow_routes (
	ts_utc, task_kind, requested_model, estimated_tokens,
	static_provider, static_model, shadow_provider, shadow_model,
	differs, reason, predicted_latency_delta_ms
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sr.TsUTC, sr.TaskKind, sr.RequestedModel, sr.EstimatedTokens,
		sr.StaticProvider, sr.StaticModel, sr.ShadowProvider, sr.ShadowModel,
		differs, sr.Reason, sr.PredictedLatencyDeltaMs,
	)
	return err
}

// GetShadowSummary returns aggregate shadow-ranking metrics since sinceUTC.
func (s *Store) GetShadowSummary(ctx context.Context, sinceUTC int64) (ShadowSummary, error) {
	if s == nil || s.db == nil {
		return ShadowSummary{}, nil
	}
	var sum ShadowSummary
	err := s.db.QueryRowContext(ctx, `
SELECT
	COUNT(*),
	COALESCE(SUM(differs), 0),
	CAST(COALESCE(AVG(predicted_latency_delta_ms), 0) AS INTEGER)
FROM shadow_routes
WHERE ts_utc >= ?`, sinceUTC).Scan(&sum.TotalSamples, &sum.DiffCount, &sum.AvgPredictedLatencyDeltaMs)
	if err != nil {
		return ShadowSummary{}, err
	}
	if sum.TotalSamples > 0 {
		sum.DiffRate = float64(sum.DiffCount) / float64(sum.TotalSamples)
	}
	return sum, nil
}

// GetFallbackRate returns the fraction of logged requests since sinceUTC that used a fallback route.
func (s *Store) GetFallbackRate(ctx context.Context, sinceUTC int64) (float64, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	var total, fallbacks int64
	err := s.db.QueryRowContext(ctx, `
SELECT
	COUNT(*),
	COALESCE(SUM(CASE WHEN fallback_attempts != 0 THEN 1 ELSE 0 END), 0)
FROM requests_log
WHERE ts_utc >= ?`, sinceUTC).Scan(&total, &fallbacks)
	if err != nil {
		return 0, err
	}
	if total == 0 {
		return 0, nil
	}
	return float64(fallbacks) / float64(total), nil
}

// GetRecentRequests returns up to limit most recent requests ordered by ts_utc DESC.
func (s *Store) GetRecentRequests(ctx context.Context, limit int) ([]RequestLog, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	const q = `
SELECT
	id, ts_utc, project_id, session_id, api_format, requested_model,
	routed_provider, routed_model, route_rule, fallback_attempts, is_stream,
	status_code, error_code, cache_status, cache_similarity,
	prompt_tokens, completion_tokens, cached_tokens,
	estimated_cost_usd, baseline_cost_usd, saved_cost_usd, saved_tokens,
	ttfb_ms, total_ms, proxy_overhead_ms
FROM requests_log
ORDER BY ts_utc DESC
LIMIT ?`
	rows, err := s.db.QueryContext(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RequestLog
	for rows.Next() {
		var r RequestLog
		var isStreamInt int
		if err := rows.Scan(
			&r.ID, &r.TsUTC, &r.ProjectID, &r.SessionID, &r.APIFormat, &r.RequestedModel,
			&r.RoutedProvider, &r.RoutedModel, &r.RouteRule, &r.FallbackAttempts, &isStreamInt,
			&r.StatusCode, &r.ErrorCode, &r.CacheStatus, &r.CacheSimilarity,
			&r.PromptTokens, &r.CompletionTokens, &r.CachedTokens,
			&r.EstimatedCostUSD, &r.BaselineCostUSD, &r.SavedCostUSD, &r.SavedTokens,
			&r.TTFBMs, &r.TotalMs, &r.ProxyOverheadMs,
		); err != nil {
			return nil, err
		}
		r.IsStream = isStreamInt != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// ProjectStats summarizes per-project request, token, and cost metrics.
type ProjectStats struct {
	ProjectID        string  `json:"project_id"`
	Requests         int64   `json:"requests"`
	TotalTokens      int64   `json:"total_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
	SavedCostUSD     float64 `json:"saved_cost_usd"`
}

// ModelSavings summarizes saved cost by routed model since sinceUTC.
func (s *Store) GetModelSavings(ctx context.Context, sinceUTC int64) (map[string]float64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT routed_model, COALESCE(SUM(saved_cost_usd), 0)
		FROM requests_log WHERE ts_utc >= ? GROUP BY routed_model`, sinceUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]float64)
	for rows.Next() {
		var model string
		var saved float64
		if err := rows.Scan(&model, &saved); err != nil {
			return nil, err
		}
		out[model] = saved
	}
	return out, rows.Err()
}

// GetProjectStats returns per-project aggregated stats since sinceUTC.
func (s *Store) GetProjectStats(ctx context.Context, sinceUTC int64) ([]ProjectStats, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	const q = `
SELECT
	COALESCE(NULLIF(project_id, ''), 'default'),
	COUNT(*),
	COALESCE(SUM(prompt_tokens + completion_tokens), 0),
	COALESCE(SUM(estimated_cost_usd), 0),
	COALESCE(SUM(saved_cost_usd), 0)
FROM requests_log
WHERE ts_utc >= ?
GROUP BY COALESCE(NULLIF(project_id, ''), 'default')
ORDER BY COUNT(*) DESC, 1 ASC`
	rows, err := s.db.QueryContext(ctx, q, sinceUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProjectStats
	for rows.Next() {
		var ps ProjectStats
		if err := rows.Scan(&ps.ProjectID, &ps.Requests, &ps.TotalTokens, &ps.EstimatedCostUSD, &ps.SavedCostUSD); err != nil {
			return nil, err
		}
		out = append(out, ps)
	}
	return out, rows.Err()
}
