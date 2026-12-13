package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// TriggerAdminReload posts to <proxyURL>/admin/reload and returns an error unless HTTP 200 OK.
func TriggerAdminReload(ctx context.Context, client *http.Client, proxyURL string) error {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	target := strings.TrimRight(strings.TrimSpace(proxyURL), "/") + "/admin/reload"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, nil)
	if err != nil {
		return fmt.Errorf("build reload request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("post %s: %w", target, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("admin reload returned status %d", resp.StatusCode)
	}
	return nil
}

// RunStewardApply reloads the live proxy config and verifies the deterministic replay gate.
func RunStewardApply(ctx context.Context, client *http.Client, proxyURL string) error {
	if err := TriggerAdminReload(ctx, client, proxyURL); err != nil {
		return err
	}
	if _, err := RunReplayGate(); err != nil {
		return fmt.Errorf("replay gate failed: %w", err)
	}
	return nil
}
