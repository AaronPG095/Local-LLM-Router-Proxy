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
	models := s.cfg.FreeCloud.ClassifyModels()
	key := s.cfg.ResolveOpenRouterKey()
	if len(models) == 0 || key == "" {
		return nil, router.RouteTarget{}
	}
	for _, model := range models {
		if !config.IsOpenRouterFreeModel(model) {
			return nil, router.RouteTarget{}
		}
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
	_, verified := readOpenRouterJSON(ctx, &client, s.freeCloudURL+"/key", key, nil, &account)
	if !verified || !account.Data.Free || !explicitZero(account.Data.Limit) {
		return nil, router.RouteTarget{}
	}

	for i, model := range models {
		if ctx.Err() != nil {
			break
		}
		timeout := 12 * time.Second
		if i < len(models)-1 {
			timeout = 5 * time.Second
		}
		attemptCtx, stop := context.WithTimeout(ctx, timeout)
		resp, tryNext := classifyOpenRouterModel(attemptCtx, &client, s.freeCloudURL, key, model, prompt, labels)
		stop()
		if resp != nil {
			return resp, router.RouteTarget{Provider: "openrouter", Model: model}
		}
		if !tryNext {
			break
		}
	}
	return nil, router.RouteTarget{}
}

func classifyOpenRouterModel(ctx context.Context, client *http.Client, baseURL, key, model, prompt string, labels []string) (*http.Response, bool) {
	payload, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []classificationMessage{{
			Role: "user", Content: prompt,
		}},
		"temperature": 0,
		"max_tokens":  192,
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
	status, decoded := readOpenRouterJSON(ctx, client, baseURL+"/chat/completions", key, payload, &result)
	if !decoded {
		return nil, status == 0 || status == http.StatusNotFound ||
			status == http.StatusInternalServerError || isRetryableStatus(status)
	}
	if result.Model != model || !explicitZero(result.Usage.Cost) || result.Usage.IsBYOK == nil || *result.Usage.IsBYOK {
		return nil, false
	}
	if len(result.Choices) != 1 {
		return nil, true
	}
	choice := &result.Choices[0]
	choice.Message.Content = strings.TrimSpace(choice.Message.Content)
	if choice.FinishReason != "stop" || !slices.Contains(labels, choice.Message.Content) {
		return nil, true
	}
	choice.Message.Role = "assistant"
	body, _ := json.Marshal(result)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
	}, false
}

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
	resp, err := client.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, false
	}
	const maxResponseBytes = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	return resp.StatusCode, err == nil && len(data) <= maxResponseBytes && json.Unmarshal(data, result) == nil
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
