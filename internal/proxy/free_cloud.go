package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

var classificationLabel = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 _-]{0,31}$`)

type classificationMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func classificationInput(r *http.Request, raw []byte) (string, []string, bool) {
	if r.Header.Get("X-Router-Task") != "classify" || len(raw) > 8192 {
		return "", nil, false
	}
	var input struct {
		Model       string                  `json:"model"`
		Messages    []classificationMessage `json:"messages"`
		Stream      bool                    `json:"stream"`
		Temperature *float64                `json:"temperature"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF ||
		input.Model != "router/local" || input.Stream || len(input.Messages) != 1 {
		return "", nil, false
	}
	msg := input.Messages[0]
	if msg.Role != "user" || strings.TrimSpace(msg.Content) == "" || len(msg.Content) > 2000 {
		return "", nil, false
	}
	var labels []string
	if err := json.Unmarshal([]byte(r.Header.Get("X-Router-Classify-Labels")), &labels); err != nil ||
		len(labels) < 2 || len(labels) > 12 {
		return "", nil, false
	}
	seen := make(map[string]bool, len(labels))
	for _, label := range labels {
		if !classificationLabel.MatchString(label) || label != strings.TrimSpace(label) || seen[label] {
			return "", nil, false
		}
		seen[label] = true
	}
	return msg.Content, labels, true
}

func classificationPrompt(prompt string, labels []string) string {
	encodedLabels, _ := json.Marshal(labels)
	return "Classify the text below. Reply with exactly one of these labels and no other text: " +
		string(encodedLabels) + "\n\nText to classify:\n" + prompt
}

func (s *Server) classifyViaOpenRouter(r *http.Request, prompt string, labels []string) (*http.Response, router.RouteTarget) {
	model := s.cfg.FreeCloud.OpenRouterModel
	key := s.cfg.ResolveOpenRouterKey()
	if !config.IsOpenRouterFreeModel(model) || key == "" {
		return nil, router.RouteTarget{}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	client := *s.client
	client.CheckRedirect = refuseRedirect
	var account struct {
		Data struct {
			Free  bool            `json:"is_free_tier"`
			Limit json.RawMessage `json:"limit"`
		} `json:"data"`
	}
	if !readOpenRouterJSON(ctx, &client, s.freeCloudURL+"/key", key, nil, &account) ||
		!account.Data.Free || !explicitZero(account.Data.Limit) {
		return nil, router.RouteTarget{}
	}

	payload, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []classificationMessage{{
			Role: "user", Content: prompt,
		}},
		"temperature": 0,
		"max_tokens":  64,
		"provider": map[string]any{
			"max_price": map[string]int{"prompt": 0, "completion": 0, "request": 0},
		},
	})
	var result struct {
		Model   string `json:"model"`
		Choices []struct {
			FinishReason string                `json:"finish_reason"`
			Message      classificationMessage `json:"message"`
		} `json:"choices"`
		Usage struct {
			openAIUsage
			Cost   json.RawMessage `json:"cost"`
			IsBYOK *bool           `json:"is_byok"`
		} `json:"usage"`
	}
	if !readOpenRouterJSON(ctx, &client, s.freeCloudURL+"/chat/completions", key, payload, &result) ||
		result.Model != model || !explicitZero(result.Usage.Cost) || result.Usage.IsBYOK == nil ||
		*result.Usage.IsBYOK || len(result.Choices) != 1 {
		return nil, router.RouteTarget{}
	}
	choice := &result.Choices[0]
	choice.Message.Content = strings.TrimSpace(choice.Message.Content)
	if choice.FinishReason != "stop" || !slices.Contains(labels, choice.Message.Content) {
		return nil, router.RouteTarget{}
	}
	choice.Message.Role = "assistant"
	body, _ := json.Marshal(result)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
	}, router.RouteTarget{Provider: "openrouter", Model: model}
}

func explicitZero(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	// Accept any representation of exactly zero without rounding tiny positive prices down.
	mantissa, _, _ := strings.Cut(strings.ToLower(string(raw)), "e")
	return mantissa != "" && strings.Trim(mantissa, "-0.") == ""
}

func readOpenRouterJSON(ctx context.Context, client *http.Client, endpoint, key string, body []byte, result any) bool {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	const maxResponseBytes = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	return err == nil && len(data) <= maxResponseBytes && json.Unmarshal(data, result) == nil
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
