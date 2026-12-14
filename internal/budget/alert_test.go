package budget

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
