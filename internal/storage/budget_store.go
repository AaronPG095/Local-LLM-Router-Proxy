package storage

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"
)

func (s *Store) AddBudgetUsage(ctx context.Context, scopeType, scopeKey string, windowStartUTC, tokens int64, costUSD float64) error {
	_, err := s.db.ExecContext(ctx, addBudgetUsageSQL, scopeType, scopeKey, windowStartUTC, tokens, costUSD, time.Now().UnixMilli())
	return err
}

// ResetBudgetUsage deletes matching budget usage rows, or all rows when key is empty.
func (s *Store) ResetBudgetUsage(ctx context.Context, scope, key string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("budget store is unavailable")
	}
	if key == "" {
		_, err := s.db.ExecContext(ctx, `DELETE FROM budget_usage`)
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM budget_usage WHERE scope_type = ? AND scope_key = ?`, scope, key)
	return err
}

const addBudgetUsageSQL = `
INSERT INTO budget_usage (scope_type, scope_key, window_start_utc, total_tokens, total_cost_usd, request_count, updated_at_utc)
VALUES (?, ?, ?, ?, ?, 1, ?)
ON CONFLICT(scope_type, scope_key, window_start_utc) DO UPDATE SET
    total_tokens   = total_tokens + excluded.total_tokens,
    total_cost_usd = total_cost_usd + excluded.total_cost_usd,
    request_count  = request_count + 1,
    updated_at_utc = excluded.updated_at_utc`

// ReserveBudget adds the estimate and checks both caps in the same write transaction.
// The guard applies downgrade policy to the projected usage returned here.
func (s *Store) ReserveBudget(ctx context.Context, attemptID, projectID, sessionID string,
	estTokens int64, estCost float64, sessionMaxTokens int64, sessionMaxCost float64,
	dailyMaxTokens int64, dailyMaxCost float64, _ bool,
) (BudgetReservation, error) {
	if attemptID == "" || invalidBudgetUsage(estTokens, estCost) {
		return BudgetReservation{}, fmt.Errorf("invalid budget reservation")
	}
	if projectID == "" {
		projectID = "default"
	}
	if sessionID == "" {
		sessionID = "default"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return BudgetReservation{}, err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	// Writing first serializes admission even across connections to the same database.
	_, err = tx.ExecContext(ctx, `INSERT INTO budget_reservations
		(attempt_id, project_id, session_id, reserved_tokens, reserved_cost_usd, created_at_ms)
		VALUES (?, ?, ?, ?, ?, ?)`, attemptID, projectID, sessionID, estTokens, estCost, now.UnixMilli())
	if err != nil {
		return BudgetReservation{}, err
	}
	day := now.Truncate(24 * time.Hour).UnixMilli()
	cutoff := now.Add(-budgetReservationMaxAge).UnixMilli()
	const projected = `SELECT COALESCE(SUM(tokens), 0), COALESCE(SUM(cost), 0) FROM (
		SELECT total_tokens AS tokens, total_cost_usd AS cost FROM budget_usage
		WHERE scope_type = ? AND scope_key = ? AND window_start_utc = ?
		UNION ALL
		SELECT reserved_tokens, reserved_cost_usd FROM budget_reservations WHERE `
	var result BudgetReservation
	err = tx.QueryRowContext(ctx, projected+`session_id = ? AND created_at_ms > ?)`, "session", sessionID, 0, sessionID, cutoff).
		Scan(&result.Session.TotalTokens, &result.Session.TotalCostUSD)
	if err != nil {
		return BudgetReservation{}, err
	}
	err = tx.QueryRowContext(ctx, projected+`project_id = ? AND created_at_ms >= ?)`, "project_daily", projectID, day, projectID, max(day, cutoff+1)).
		Scan(&result.ProjectDaily.TotalTokens, &result.ProjectDaily.TotalCostUSD)
	if err != nil {
		return BudgetReservation{}, err
	}
	if result.Session.Exceeds(sessionMaxTokens, sessionMaxCost) || result.ProjectDaily.Exceeds(dailyMaxTokens, dailyMaxCost) {
		return result, nil
	}
	if err := tx.Commit(); err != nil {
		return BudgetReservation{}, err
	}
	result.Reserved = true
	return result, nil
}

// Exceeds reports whether projected usage would exceed an enabled cap.
func (u BudgetUsage) Exceeds(maxTokens int64, maxCost float64) bool {
	return (maxTokens > 0 && u.TotalTokens > maxTokens) || (maxCost > 0 && u.TotalCostUSD > maxCost)
}

func invalidBudgetUsage(tokens int64, cost float64) bool {
	return tokens < 0 || cost < 0 || math.IsNaN(cost) || math.IsInf(cost, 0)
}

// SettleBudget consumes a reservation once and adds actual usage to both scopes.
// A zero settlement releases a reservation without adding usage.
func (s *Store) SettleBudget(ctx context.Context, attemptID string, actualTokens int64, actualCost float64) error {
	if invalidBudgetUsage(actualTokens, actualCost) {
		return fmt.Errorf("invalid budget settlement")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var projectID, sessionID string
	var createdAt int64
	err = tx.QueryRowContext(ctx, `DELETE FROM budget_reservations WHERE attempt_id = ?
		RETURNING project_id, session_id, created_at_ms`, attemptID).Scan(&projectID, &sessionID, &createdAt)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if actualTokens > 0 || actualCost > 0 {
		now := time.Now().UnixMilli()
		day := time.UnixMilli(createdAt).UTC().Truncate(24 * time.Hour).UnixMilli()
		if _, err := tx.ExecContext(ctx, addBudgetUsageSQL, "session", sessionID, 0, actualTokens, actualCost, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, addBudgetUsageSQL, "project_daily", projectID, day, actualTokens, actualCost, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ExpireStaleReservations releases estimates older than maxAgeMs.
func (s *Store) ExpireStaleReservations(ctx context.Context, maxAgeMs int64) error {
	if maxAgeMs < 0 {
		return fmt.Errorf("invalid budget reservation age")
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM budget_reservations WHERE created_at_ms <= ?`, time.Now().UnixMilli()-maxAgeMs)
	return err
}

// GetBudgetUsage returns the current usage for a scope and window, or a zero-value struct if absent.
func (s *Store) GetBudgetUsage(ctx context.Context, scopeType, scopeKey string, windowStartUTC int64) (BudgetUsage, error) {
	const q = `
SELECT scope_type, scope_key, window_start_utc, total_tokens, total_cost_usd, request_count, updated_at_utc
FROM budget_usage
WHERE scope_type = ? AND scope_key = ? AND window_start_utc = ?`

	var u BudgetUsage
	err := s.db.QueryRowContext(ctx, q, scopeType, scopeKey, windowStartUTC).Scan(
		&u.ScopeType, &u.ScopeKey, &u.WindowStartUTC,
		&u.TotalTokens, &u.TotalCostUSD, &u.RequestCount, &u.UpdatedAtUTC,
	)
	if err == sql.ErrNoRows {
		return BudgetUsage{
			ScopeType:      scopeType,
			ScopeKey:       scopeKey,
			WindowStartUTC: windowStartUTC,
		}, nil
	}
	return u, err
}

// GetMetricsSummary computes aggregate telemetry and latency percentiles since sinceUTC (0 = all time).
