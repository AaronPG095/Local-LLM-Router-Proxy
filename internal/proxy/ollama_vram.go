package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// WarmOllamaCache stores a periodically refreshed snapshot of loaded Ollama models.
type WarmOllamaCache struct {
	mu      sync.RWMutex
	warm    map[string]bool
	baseURL string
	client  *http.Client
}

func NewWarmOllamaCache(baseURL string, client *http.Client) *WarmOllamaCache {
	return &WarmOllamaCache{warm: make(map[string]bool), baseURL: baseURL, client: client}
}

func (c *WarmOllamaCache) SetBaseURL(baseURL string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.baseURL = baseURL
	c.mu.Unlock()
}

func (c *WarmOllamaCache) Refresh(ctx context.Context) {
	if c == nil {
		return
	}
	c.mu.RLock()
	baseURL := c.baseURL
	c.mu.RUnlock()
	warm := QueryOllamaWarmModels(ctx, baseURL, c.client)
	c.mu.Lock()
	c.warm = warm
	c.mu.Unlock()
}

func (c *WarmOllamaCache) Snapshot() map[string]bool {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	snapshot := make(map[string]bool, len(c.warm))
	for model, loaded := range c.warm {
		snapshot[model] = loaded
	}
	return snapshot
}

func (c *WarmOllamaCache) StartPoller(ctx context.Context, interval time.Duration) {
	if c == nil {
		return
	}
	if interval <= 0 {
		interval = 15 * time.Second
	}
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		c.Refresh(ctx)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.Refresh(ctx)
			}
		}
	}()
}

// QueryOllamaWarmModels returns the model names currently loaded by Ollama.
// It returns an empty map when Ollama cannot be queried or its response is invalid.
func QueryOllamaWarmModels(ctx context.Context, baseURL string, client *http.Client) map[string]bool {
	warm := make(map[string]bool)
	if ctx == nil {
		ctx = context.Background()
	}
	requestCtx := ctx
	cancel := func() {}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		requestCtx, cancel = context.WithTimeout(ctx, 250*time.Millisecond)
	}
	defer cancel()

	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return warm
	}
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/v1") + "/api/ps"
	u.RawPath = ""
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return warm
	}
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return warm
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return warm
	}
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if json.NewDecoder(resp.Body).Decode(&payload) != nil {
		return warm
	}
	for _, model := range payload.Models {
		if model.Name != "" {
			warm[model.Name] = true
		}
	}
	return warm
}

// PreferWarmOllamaModels returns models with loaded models first, retaining
// the relative order of both warm and cold models.
func PreferWarmOllamaModels(models []string, warm map[string]bool) []string {
	ordered := make([]string, 0, len(models))
	for _, model := range models {
		if warm[model] {
			ordered = append(ordered, model)
		}
	}
	for _, model := range models {
		if !warm[model] {
			ordered = append(ordered, model)
		}
	}
	return ordered
}
