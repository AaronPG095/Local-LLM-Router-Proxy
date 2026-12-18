package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// DiscoverOllamaModels returns the model names reported by an Ollama server.
func DiscoverOllamaModels(ctx context.Context, baseURL string, client *http.Client) ([]string, error) {
	baseURL = strings.TrimRight(baseURL, "/")
	baseURL = strings.TrimSuffix(baseURL, "/v1")
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/tags", nil)
	if err != nil {
		return nil, fmt.Errorf("create Ollama model discovery request: %w", err)
	}
	resp, err := doModelDiscoveryRequest(client, req)
	if err != nil {
		return nil, fmt.Errorf("discover Ollama models: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("discover Ollama models: unexpected HTTP status %s", resp.Status)
	}
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode Ollama model discovery response: %w", err)
	}
	models := make([]string, 0, len(payload.Models))
	for _, model := range payload.Models {
		models = append(models, model.Name)
	}
	return models, nil
}

// DiscoverOpenAIModels returns the model IDs reported by an OpenAI-compatible API.
func DiscoverOpenAIModels(ctx context.Context, baseURL, apiKey string, client *http.Client) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	baseURL = strings.TrimRight(baseURL, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("create OpenAI model discovery request: %w", err)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := doModelDiscoveryRequest(client, req)
	if err != nil {
		return nil, fmt.Errorf("discover OpenAI models: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("discover OpenAI models: unexpected HTTP status %s", resp.Status)
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode OpenAI model discovery response: %w", err)
	}
	models := make([]string, 0, len(payload.Data))
	for _, model := range payload.Data {
		models = append(models, model.ID)
	}
	return models, nil
}

// DiffModels returns sorted models present only in discovered and configured respectively.
func DiffModels(configured, discovered []string) (added, retired []string) {
	configuredSet := make(map[string]struct{}, len(configured))
	discoveredSet := make(map[string]struct{}, len(discovered))
	for _, model := range configured {
		configuredSet[model] = struct{}{}
	}
	for _, model := range discovered {
		discoveredSet[model] = struct{}{}
		if _, ok := configuredSet[model]; !ok {
			added = append(added, model)
		}
	}
	for _, model := range configured {
		if _, ok := discoveredSet[model]; !ok {
			retired = append(retired, model)
		}
	}
	sort.Strings(added)
	sort.Strings(retired)
	return added, retired
}

func doModelDiscoveryRequest(client *http.Client, req *http.Request) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}
	return client.Do(req)
}
