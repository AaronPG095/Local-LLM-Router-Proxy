package storage

import "context"

// EvalRun is one golden-task evaluation attempt.
type EvalRun struct {
	ID        int64
	TsUTC     int64
	Model     string
	TaskKind  string
	Passed    bool
	LatencyMs int64
	ErrorMsg  string
}

// EvalModelSummary aggregates golden-task runs for a model.
type EvalModelSummary struct {
	Model        string
	Runs         int64
	Passed       int64
	PassRate     float64
	AvgLatencyMs int64
}

// InsertEvalRun writes one evaluation attempt.
func (s *Store) InsertEvalRun(ctx context.Context, run EvalRun) error {
	passed := 0
	if run.Passed {
		passed = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO eval_runs
		(ts_utc, model, task_kind, passed, latency_ms, error_msg)
		VALUES (?, ?, ?, ?, ?, ?)`,
		run.TsUTC, run.Model, run.TaskKind, passed, run.LatencyMs, run.ErrorMsg)
	return err
}

// GetEvalSummary returns per-model aggregates for runs at or after sinceUTC.
func (s *Store) GetEvalSummary(ctx context.Context, sinceUTC int64) ([]EvalModelSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT model, COUNT(*), SUM(passed),
		CAST(SUM(passed) AS REAL) / COUNT(*), CAST(AVG(latency_ms) AS INTEGER)
		FROM eval_runs WHERE ts_utc >= ? GROUP BY model ORDER BY model`, sinceUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var summaries []EvalModelSummary
	for rows.Next() {
		var summary EvalModelSummary
		if err := rows.Scan(&summary.Model, &summary.Runs, &summary.Passed,
			&summary.PassRate, &summary.AvgLatencyMs); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}
