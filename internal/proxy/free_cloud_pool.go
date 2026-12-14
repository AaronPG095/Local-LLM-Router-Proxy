package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func explicitZero(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	// Accept any representation of exactly zero without rounding tiny positive prices down.
	mantissa, _, _ := strings.Cut(strings.ToLower(string(raw)), "e")
	return mantissa != "" && strings.Trim(mantissa, "-0.") == ""
}

func readOpenRouterJSON(ctx context.Context, client *http.Client, endpoint, key string, body []byte, result any) (int, bool) {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, false
	}
	req.Header.Set("Authorization", "Bearer "+key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return readCloudJSON(client, req, result)
}

func readCloudJSON(client *http.Client, req *http.Request, result any) (int, bool) {
	status, _, ok := readCloudJSONWithRetry(client, req, result)
	return status, ok
}

func readCloudJSONWithRetry(client *http.Client, req *http.Request, result any) (int, string, bool) {
	return readInferenceJSON(client, req, result, nil, router.RouteTarget{})
}

func readInferenceJSON(client *http.Client, req *http.Request, result any, dispatch *dispatchBudget, target router.RouteTarget) (int, string, bool) {
	if dispatch != nil {
		_, reason, err := dispatch.reserve(req, target, "", true)
		if err != nil || reason != "" {
			_ = req.Body.Close()
			return http.StatusServiceUnavailable, "", false
		}
		defer dispatch.settle(0, 0, false)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", false
	}
	defer resp.Body.Close()
	if dispatch != nil {
		dispatch.server.tracker.UpdateRateLimitHeaders(target.Provider, resp.Header, time.Now().UTC())
	}
	retryAfter := resp.Header.Get("Retry-After")
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, retryAfter, false
	}
	const maxResponseBytes = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	readComplete := err == nil && len(data) <= maxResponseBytes
	if dispatch != nil {
		var usage struct {
			openAIEnvelope
			geminiUsageEnvelope
		}
		var tokens int64
		if readComplete && json.Unmarshal(data, &usage) == nil {
			switch {
			case usage.Usage != nil:
				tokens = usage.Usage.PromptTokens + usage.Usage.CompletionTokens
			case usage.UsageMetadata != nil:
				tokens = usage.UsageMetadata.PromptTokenCount + usage.UsageMetadata.CandidatesTokenCount + usage.UsageMetadata.ThoughtsTokenCount
			}
		}
		dispatch.settle(tokens, 0, readComplete)
	}
	return resp.StatusCode, retryAfter, readComplete && json.Unmarshal(data, result) == nil
}

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func loopbackOllama(provider config.ProviderConfig) bool {
	target, err := url.Parse(provider.BaseURL)
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") ||
		target.User != nil || target.RawQuery != "" || target.Fragment != "" {
		return false
	}
	return provider.Type == "openai_compatible" && net.ParseIP(target.Hostname()).IsLoopback()
}

func (s *Server) localChatCandidates(candidates []router.RouteTarget) []router.RouteTarget {
	if !loopbackOllama(s.cfg.Providers["ollama"]) {
		return nil
	}
	var local []router.RouteTarget
	for _, candidate := range candidates {
		if candidate.Provider == "ollama" && candidate.Model != "" && candidate.Model != "router/local" {
			local = append(local, candidate)
		}
	}
	if len(local) == 0 {
		if target, ok := router.ParseTarget(s.cfg.Routing.DefaultTarget); ok && target.Provider == "ollama" {
			local = append(local, target)
		}
	}
	return local
}
