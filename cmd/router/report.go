package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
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
	startUTC := reportMonth.UnixMilli()
	endUTC := reportMonth.AddDate(0, 1, 0).UnixMilli()
	if nowMilli := time.Now().UTC().UnixMilli(); endUTC > nowMilli {
		endUTC = nowMilli
	}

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

// RunWeeklyReport writes a seven-day, per-project savings digest.
func RunWeeklyReport(ctx context.Context, store *storage.Store, now time.Time, format string, out io.Writer) error {
	sinceUTC := now.UTC().Add(-7 * 24 * time.Hour).UnixMilli()
	untilUTC := now.UTC().UnixMilli()
	projects, err := store.GetProjectStatsRange(ctx, sinceUTC, untilUTC)
	if err != nil {
		return fmt.Errorf("query weekly project metrics: %w", err)
	}
	if projects == nil {
		projects = []storage.ProjectStats{}
	}
	sort.Slice(projects, func(i, j int) bool {
		if projects[i].SavedCostUSD != projects[j].SavedCostUSD {
			return projects[i].SavedCostUSD > projects[j].SavedCostUSD
		}
		if projects[i].Requests != projects[j].Requests {
			return projects[i].Requests > projects[j].Requests
		}
		return projects[i].ProjectID < projects[j].ProjectID
	})
	type totals struct {
		TotalRequests   int64
		TotalFreeTokens int64
		TotalTokens     int64
		TotalSavedUSD   float64
		TotalCostUSD    float64
	}
	var sum totals
	for _, p := range projects {
		sum.TotalRequests += p.Requests
		sum.TotalFreeTokens += p.FreeTokens
		sum.TotalTokens += p.TotalTokens
		sum.TotalSavedUSD += p.SavedCostUSD
		sum.TotalCostUSD += p.EstimatedCostUSD
	}
	if format == "" {
		format = "md"
	}
	switch format {
	case "json":
		data := struct {
			WindowDays     int                    `json:"window_days"`
			SinceUTC       int64                  `json:"since_utc"`
			GeneratedAtUTC int64                  `json:"generated_at_utc"`
			TotalRequests  int64                  `json:"total_requests"`
			TotalCostUSD   float64                `json:"total_cost_usd"`
			TotalSavedUSD  float64                `json:"total_saved_usd"`
			Projects       []storage.ProjectStats `json:"projects"`
		}{7, sinceUTC, untilUTC, sum.TotalRequests, sum.TotalCostUSD, sum.TotalSavedUSD, projects}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	case "csv":
		w := csv.NewWriter(out)
		if err := w.Write([]string{"project_id", "requests", "free_requests", "prompt_tokens", "completion_tokens", "free_tokens", "cost_usd", "saved_usd"}); err != nil {
			return err
		}
		for _, p := range projects {
			if err := w.Write([]string{p.ProjectID, fmt.Sprint(p.Requests), fmt.Sprint(p.FreeRequests), fmt.Sprint(p.PromptTokens), fmt.Sprint(p.CompletionTokens), fmt.Sprint(p.FreeTokens), fmt.Sprintf("%.4f", p.EstimatedCostUSD), fmt.Sprintf("%.4f", p.SavedCostUSD)}); err != nil {
				return err
			}
		}
		w.Flush()
		return w.Error()
	case "md":
		start := time.UnixMilli(sinceUTC).UTC().Format("2006-01-02")
		end := now.UTC().Format("2006-01-02")
		if _, err := fmt.Fprintf(out, "# Weekly Cross-Repo Savings Digest\n\nWindow: %s to %s (7 days)\n\n- Total requests: %d\n- Total tokens: %d\n- Free tokens: %d\n- Cost USD: $%.4f\n- Saved USD: $%.4f\n\n| Project | Requests | Free Reqs | Tokens | Cost USD | Saved USD |\n| --- | ---: | ---: | ---: | ---: | ---: |\n", start, end, sum.TotalRequests, sum.TotalTokens, sum.TotalFreeTokens, sum.TotalCostUSD, sum.TotalSavedUSD); err != nil {
			return err
		}
		if len(projects) == 0 {
			_, err := io.WriteString(out, "\nNo project activity in the last 7 days.\n")
			return err
		}
		for _, p := range projects {
			if _, err := fmt.Fprintf(out, "| %s | %d | %d | %d | %.4f | %.4f |\n", p.ProjectID, p.Requests, p.FreeRequests, p.TotalTokens, p.EstimatedCostUSD, p.SavedCostUSD); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported weekly report format %q (expected md, csv, or json)", format)
	}
}
