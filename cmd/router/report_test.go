package main

import (
	"bytes"
	"context"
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
		ID: "monthly", TsUTC: time.Date(2025, time.January, 15, 12, 0, 0, 0, time.UTC).Unix(),
		EstimatedCostUSD: 1.25, SavedCostUSD: 2.5,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "next-month", TsUTC: time.Date(2025, time.February, 1, 0, 0, 0, 0, time.UTC).Unix(),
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
