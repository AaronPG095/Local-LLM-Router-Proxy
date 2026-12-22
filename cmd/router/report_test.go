package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestRunReportFormats(t *testing.T) {
	store, err := storage.Open(t.TempDir() + "/report.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "monthly", TsUTC: time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC).UnixMilli(),
		EstimatedCostUSD: 1.25, SavedCostUSD: 2.5,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "next-month", TsUTC: time.Date(2025, time.February, 1, 0, 0, 0, 0, time.UTC).UnixMilli(),
		EstimatedCostUSD: 10, SavedCostUSD: 10,
	}); err != nil {
		t.Fatal(err)
	}

	var md bytes.Buffer
	if err := RunReport(ctx, store, "2025-01", "md", &md); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"# Monthly Savings Report (2025-01)", "Requests: 1", "Cost USD: $1.2500", "Saved USD: $2.5000"} {
		if !strings.Contains(md.String(), expected) {
			t.Errorf("Markdown report missing %q: %s", expected, md.String())
		}
	}

	var csvOut bytes.Buffer
	if err := RunReport(ctx, store, "2025-01", "csv", &csvOut); err != nil {
		t.Fatal(err)
	}
	wantCSV := "month,requests,cost_usd,saved_usd\n2025-01,1,1.2500,2.5000\n"
	if csvOut.String() != wantCSV {
		t.Errorf("CSV report = %q, want %q", csvOut.String(), wantCSV)
	}
}

func TestRunWeeklyReport(t *testing.T) {
	store, err := storage.Open(t.TempDir() + "/weekly.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	now := time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)
	records := []storage.RequestLog{
		{ID: "a-paid", ProjectID: "repo-a", TsUTC: now.Add(-time.Hour).UnixMilli(), PromptTokens: 10, CompletionTokens: 5, EstimatedCostUSD: .25, SavedCostUSD: .5},
		{ID: "a-free", ProjectID: "repo-a", TsUTC: now.Add(-24 * time.Hour).UnixMilli(), PromptTokens: 20, CompletionTokens: 10, SavedCostUSD: .2},
		{ID: "b-free", ProjectID: "repo-b", TsUTC: now.Add(-48 * time.Hour).UnixMilli(), PromptTokens: 7, CompletionTokens: 3, SavedCostUSD: .1},
		{ID: "old", ProjectID: "repo-old", TsUTC: now.Add(-9 * 24 * time.Hour).UnixMilli(), PromptTokens: 100, CompletionTokens: 50, EstimatedCostUSD: 9, SavedCostUSD: 99},
		{ID: "future", ProjectID: "repo-future", TsUTC: now.Add(time.Second).UnixMilli(), PromptTokens: 500, CompletionTokens: 500, EstimatedCostUSD: 99, SavedCostUSD: 99},
	}
	for _, record := range records {
		if err := store.InsertRequestLog(ctx, record); err != nil {
			t.Fatal(err)
		}
	}
	var md bytes.Buffer
	if err := RunWeeklyReport(ctx, store, now, "md", &md); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"# Weekly Cross-Repo Savings Digest", "Total requests: 3", "Total tokens: 55", "Free tokens: 40", "Cost USD: $0.2500", "Saved USD: $0.8000", "repo-a", "repo-b"} {
		if !strings.Contains(md.String(), expected) {
			t.Errorf("Markdown missing %q: %s", expected, md.String())
		}
	}
	if strings.Contains(md.String(), "repo-old") {
		t.Errorf("Markdown includes old project: %s", md.String())
	}
	if strings.Contains(md.String(), "repo-future") {
		t.Errorf("Markdown includes future project: %s", md.String())
	}

	var csvOut bytes.Buffer
	if err := RunWeeklyReport(ctx, store, now, "csv", &csvOut); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(csvOut.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || strings.Join(rows[0], ",") != "project_id,requests,free_requests,prompt_tokens,completion_tokens,free_tokens,cost_usd,saved_usd" {
		t.Fatalf("CSV rows/header = %#v", rows)
	}
	if strings.Join(rows[1], ",") != "repo-a,2,1,30,15,30,0.2500,0.7000" || strings.Join(rows[2], ",") != "repo-b,1,1,7,3,10,0.0000,0.1000" {
		t.Errorf("CSV project rows = %#v", rows[1:])
	}

	var jsonOut bytes.Buffer
	if err := RunWeeklyReport(ctx, store, now, "json", &jsonOut); err != nil {
		t.Fatal(err)
	}
	var report struct {
		WindowDays     int                    `json:"window_days"`
		SinceUTC       int64                  `json:"since_utc"`
		GeneratedAtUTC int64                  `json:"generated_at_utc"`
		TotalRequests  int64                  `json:"total_requests"`
		TotalCostUSD   float64                `json:"total_cost_usd"`
		TotalSavedUSD  float64                `json:"total_saved_usd"`
		Projects       []storage.ProjectStats `json:"projects"`
	}
	if err := json.Unmarshal(jsonOut.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.WindowDays != 7 || report.SinceUTC != now.Add(-7*24*time.Hour).UnixMilli() || report.GeneratedAtUTC != now.UnixMilli() || report.TotalRequests != 3 || report.TotalCostUSD != .25 || math.Abs(report.TotalSavedUSD-.8) > 1e-9 || len(report.Projects) != 2 {
		t.Errorf("JSON aggregate = %+v", report)
	}
	if report.Projects[0].ProjectID != "repo-a" || report.Projects[0].PromptTokens != 30 || report.Projects[0].CompletionTokens != 15 || report.Projects[0].FreeTokens != 30 || report.Projects[0].FreeRequests != 1 {
		t.Errorf("JSON first project = %+v", report.Projects[0])
	}

	empty, err := storage.Open(t.TempDir() + "/empty.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	for _, format := range []string{"md", "csv", "json"} {
		var output bytes.Buffer
		if err := RunWeeklyReport(ctx, empty, now, format, &output); err != nil {
			t.Errorf("empty %s report: %v", format, err)
			continue
		}
		if output.Len() == 0 {
			t.Errorf("empty %s report produced no output", format)
		}
		if format == "json" && !json.Valid(output.Bytes()) {
			t.Errorf("empty JSON invalid: %s", output.String())
		}
		if format == "csv" {
			if _, err := csv.NewReader(strings.NewReader(output.String())).ReadAll(); err != nil {
				t.Errorf("empty CSV invalid: %v", err)
			}
		}
		if format == "md" && !strings.Contains(output.String(), "No project activity") {
			t.Errorf("empty Markdown lacks empty state: %s", output.String())
		}
	}
}
