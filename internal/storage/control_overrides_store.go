package storage

import (
	"context"
	"fmt"
	"time"
)

// SetControlOverride creates or updates a persisted control-plane override.
func (s *Store) SetControlOverride(ctx context.Context, key, value string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("control override store is unavailable")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO control_overrides (key, value, updated_at_utc)
		VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at_utc = excluded.updated_at_utc`,
		key, value, time.Now().UTC().Unix())
	return err
}

// ListControlOverrides returns all persisted control-plane overrides.
func (s *Store) ListControlOverrides(ctx context.Context) (map[string]string, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("control override store is unavailable")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM control_overrides`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	overrides := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		overrides[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return overrides, nil
}
