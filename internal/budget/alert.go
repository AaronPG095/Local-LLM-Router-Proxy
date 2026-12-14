package budget

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// BudgetAlert describes a budget threshold notification.
type BudgetAlert struct {
	Scope    string  `json:"scope"`
	Key      string  `json:"key"`
	SpentUSD float64 `json:"spent_usd"`
	LimitUSD float64 `json:"limit_usd"`
	Pct      float64 `json:"pct"`
}

// SendWebhookAlert posts an alert as JSON. An empty URL disables notifications.
func SendWebhookAlert(ctx context.Context, webhookURL string, client *http.Client, alert BudgetAlert) error {
	if webhookURL == "" {
		return nil
	}
	payload, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("encode budget alert: %w", err)
	}
	requestCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, webhookURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create budget alert request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if client == nil {
		client = http.DefaultClient
	}
	clientWithTimeout := *client
	if clientWithTimeout.Timeout == 0 || clientWithTimeout.Timeout > 2*time.Second {
		clientWithTimeout.Timeout = 2 * time.Second
	}
	resp, err := clientWithTimeout.Do(req)
	if err != nil {
		return fmt.Errorf("send budget alert: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("send budget alert: webhook returned %s", resp.Status)
	}
	return nil
}
