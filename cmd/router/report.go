package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// RunReport writes a monthly telemetry summary in Markdown or CSV format.
func RunReport(ctx context.Context, store *storage.Store, month string, format string, out io.Writer) error {
	var reportMonth time.Time
	var err error
	if month == "" {
		reportMonth = time.Now().UTC()
	} else {
		reportMonth, err = time.Parse("2006-01", month)
		if err != nil {
			return fmt.Errorf("parse month %q (expected YYYY-MM): %w", month, err)
		}
	}
	reportMonth = time.Date(reportMonth.Year(), reportMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	month = reportMonth.Format("2006-01")
	startUTC := reportMonth.Unix()
	endUTC := reportMonth.AddDate(0, 1, 0).Unix()

	var requests int64
	var costUSD, savedUSD float64
	err = store.DB().QueryRowContext(ctx, `
SELECT COUNT(*), COALESCE(SUM(estimated_cost_usd), 0), COALESCE(SUM(saved_cost_usd), 0)
FROM requests_log WHERE ts_utc >= ? AND ts_utc < ?`, startUTC, endUTC).Scan(&requests, &costUSD, &savedUSD)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("query monthly metrics: %w", err)
	}

	if format == "csv" {
		w := csv.NewWriter(out)
		if err := w.Write([]string{"month", "requests", "cost_usd", "saved_usd"}); err != nil {
			return err
		}
		if err := w.Write([]string{month, fmt.Sprint(requests), fmt.Sprintf("%.4f", costUSD), fmt.Sprintf("%.4f", savedUSD)}); err != nil {
			return err
		}
		w.Flush()
		return w.Error()
	}
	_, err = fmt.Fprintf(out, "# Monthly Savings Report (%s)\n\n- Requests: %d\n- Cost USD: $%.4f\n- Saved USD: $%.4f\n", month, requests, costUSD, savedUSD)
	return err
}
