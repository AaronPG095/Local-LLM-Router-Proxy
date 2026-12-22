package storage

import "context"

// ProjectStats summarizes per-project request, token, and cost metrics.
type ProjectStats struct {
	ProjectID        string  `json:"project_id"`
	Requests         int64   `json:"requests"`
	FreeRequests     int64   `json:"free_requests"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	FreeTokens       int64   `json:"free_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
	SavedCostUSD     float64 `json:"saved_cost_usd"`
}

// GetProjectStats returns per-project aggregated stats since sinceUTC.
func (s *Store) GetProjectStats(ctx context.Context, sinceUTC int64) ([]ProjectStats, error) {
	return s.getProjectStats(ctx, sinceUTC, nil)
}

// GetProjectStatsRange returns per-project stats within an inclusive UTC timestamp range.
func (s *Store) GetProjectStatsRange(ctx context.Context, sinceUTC, untilUTC int64) ([]ProjectStats, error) {
	return s.getProjectStats(ctx, sinceUTC, &untilUTC)
}

func (s *Store) getProjectStats(ctx context.Context, sinceUTC int64, untilUTC *int64) ([]ProjectStats, error) {
	if s == nil || s.db == nil {
		return nil, nil
	}
	q := `
SELECT
	COALESCE(NULLIF(project_id, ''), 'default'),
	COUNT(*),
	SUM(CASE WHEN estimated_cost_usd = 0 THEN 1 ELSE 0 END),
	COALESCE(SUM(prompt_tokens), 0),
	COALESCE(SUM(completion_tokens), 0),
	COALESCE(SUM(CASE WHEN estimated_cost_usd = 0 THEN prompt_tokens + completion_tokens ELSE 0 END), 0),
	COALESCE(SUM(prompt_tokens + completion_tokens), 0),
	COALESCE(SUM(estimated_cost_usd), 0),
	COALESCE(SUM(saved_cost_usd), 0)
FROM requests_log
WHERE ts_utc >= ?`
	args := []any{sinceUTC}
	if untilUTC != nil {
		q += ` AND ts_utc <= ?`
		args = append(args, *untilUTC)
	}
	q += `
GROUP BY COALESCE(NULLIF(project_id, ''), 'default')
ORDER BY COUNT(*) DESC, 1 ASC`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ProjectStats
	for rows.Next() {
		var ps ProjectStats
		if err := rows.Scan(&ps.ProjectID, &ps.Requests, &ps.FreeRequests, &ps.PromptTokens, &ps.CompletionTokens, &ps.FreeTokens, &ps.TotalTokens, &ps.EstimatedCostUSD, &ps.SavedCostUSD); err != nil {
			return nil, err
		}
		out = append(out, ps)
	}
	return out, rows.Err()
}
