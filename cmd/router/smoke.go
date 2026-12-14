package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// RunSmoke checks the router's health, dashboard, and free-model completion paths.
func RunSmoke(ctx context.Context, baseURL string, client *http.Client, freeOnly bool, out io.Writer) error {
	if client == nil {
		client = http.DefaultClient
	}
	if out == nil {
		return fmt.Errorf("smoke output writer is nil")
	}
	for _, path := range []string{"/healthz", "/api/dashboard"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+path, nil)
		if err != nil {
			return fmt.Errorf("create %s request: %w", path, err)
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("check %s: %w", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("check %s: got %s, want 200 OK", path, resp.Status)
		}
	}
	if err := RunCeremony(ctx, baseURL, client, "classify", "Smoke test: reply with ok", out); err != nil {
		return fmt.Errorf("check free completion: %w", err)
	}
	_, err := io.WriteString(out, "smoke: ok\n")
	return err
}
