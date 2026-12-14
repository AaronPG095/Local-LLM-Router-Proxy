package main

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// RunSteward checks that the proxy is healthy, then evaluates the configured models.
func RunSteward(ctx context.Context, baseURL string, client *http.Client, store *storage.Store, out io.Writer) error {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, trimSlash(baseURL)+"/healthz", nil)
	if err != nil {
		return fmt.Errorf("create health check: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned %s", resp.Status)
	}
	return RunEval(ctx, baseURL, client, store, []string{"router/free", "ollama:gemma4:e4b"}, out)
}
