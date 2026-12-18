package budget

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestSendWebhookAlert(t *testing.T) {
	want := BudgetAlert{Scope: "project", Key: "demo", SpentUSD: 4.5, LimitUSD: 10, Pct: 45}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		var got BudgetAlert
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if got != want {
			t.Errorf("alert = %+v, want %+v", got, want)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	if err := SendWebhookAlert(context.Background(), server.URL, server.Client(), want); err != nil {
		t.Fatalf("SendWebhookAlert: %v", err)
	}
	if err := SendWebhookAlert(context.Background(), "", nil, want); err != nil {
		t.Fatalf("empty webhook should be a no-op: %v", err)
	}
}

func TestGuardSendsWebhookOnSoftWarn(t *testing.T) {
	alerts := make(chan BudgetAlert, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var alert BudgetAlert
		if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
			t.Errorf("decode alert: %v", err)
		}
		alerts <- alert
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	store, err := storage.Open(filepath.Join(t.TempDir(), "budget.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	guard := NewGuard(store, config.BudgetsConfig{
		AlertWebhookURL: server.URL,
		Session:         config.BudgetScopeConfig{MaxCostUSD: 1, SoftWarnPct: 0.8},
	})
	if err := guard.Record(context.Background(), "project", "session", 0, 0.85); err != nil {
		t.Fatal(err)
	}
	decision, err := guard.Check(context.Background(), "project", "session", false)
	if err != nil || !decision.SoftWarn {
		t.Fatalf("Check() = %+v, %v; want soft warning", decision, err)
	}
	select {
	case alert := <-alerts:
		if alert.Scope != "session" || alert.Key != "session" || alert.SpentUSD != .85 || alert.LimitUSD != 1 || alert.Pct != 85 {
			t.Fatalf("alert = %+v, want session soft warning payload", alert)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for budget webhook")
	}
}
