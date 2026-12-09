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
var extractionField = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

type classificationMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type freeTextTask struct {
	kind  string
	text  string
	names []string
}

func isBoundedCodingTask(kind string) bool {
	return kind == "draft_tests" || kind == "boilerplate" || kind == "explain" || kind == "pr_summary"
}

func parseFreeTextTask(r *http.Request, raw []byte) (freeTextTask, bool) {
	task := freeTextTask{kind: r.Header.Get("X-Router-Task")}
	if len(raw) > 8192 || (task.kind != "classify" && task.kind != "summarize" && task.kind != "extract" && !isBoundedCodingTask(task.kind)) {
		return task, false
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
		return task, false
	}
	msg := input.Messages[0]
	if msg.Role != "user" || strings.TrimSpace(msg.Content) == "" || len(msg.Content) > 6000 {
		return task, false
	}
	task.text = msg.Content
	switch task.kind {
	case "classify":
		if len(task.text) > 2000 {
			return task, false
		}
		return taskWithNames(task, r.Header.Get("X-Router-Classify-Labels"), 2, classificationLabel)
	case "extract":
		return taskWithNames(task, r.Header.Get("X-Router-Extract-Fields"), 1, extractionField)
	case "summarize", "draft_tests", "boilerplate", "explain", "pr_summary":
		return task, true
	default:
		return task, false
	}
}

func taskWithNames(task freeTextTask, raw string, min int, allowed *regexp.Regexp) (freeTextTask, bool) {
	if err := json.Unmarshal([]byte(raw), &task.names); err != nil || len(task.names) < min || len(task.names) > 12 {
		return task, false
	}
	seen := make(map[string]bool, len(task.names))
	for _, name := range task.names {
		if !allowed.MatchString(name) || name != strings.TrimSpace(name) || seen[name] {
			return task, false
		}
		seen[name] = true
	}
	return task, true
}

func (t freeTextTask) instruction() string {
	names, _ := json.Marshal(t.names)
	switch t.kind {
	case "classify":
		return "Classify the text below. Reply with exactly one of these labels and no other text: " +
			string(names) + "\n\nText to classify:\n" + t.text
	case "extract":
		return "Extract from the text below. Reply with one JSON object containing exactly these fields: " +
			string(names) + ". Values must be strings or null when missing. Do not add a code fence.\n\nText:\n" + t.text
	case "draft_tests":
		return "Draft concise, idiomatic unit tests for the code below.\n\nCode:\n" + t.text
	case "boilerplate":
		return "Generate clean, minimal boilerplate code for the specification below.\n\nSpecification:\n" + t.text
	case "explain":
		return "Explain the code below concisely, focusing on behavior and edge cases.\n\nCode:\n" + t.text
	case "pr_summary":
		return "Write a concise pull request summary for the diff or changes below.\n\nChanges:\n" + t.text
	default:
		return "Summarize the text below in concise plain text. Preserve key facts.\n\nText:\n" + t.text
	}
}

func (t freeTextTask) validOutput(output string) bool {
	switch t.kind {
	case "classify":
		return slices.Contains(t.names, output)
	case "summarize":
		return output != "" && len(output) <= 1600
	case "draft_tests", "boilerplate", "explain", "pr_summary":
		return output != "" && len(output) <= 4096
	case "extract":
		decoder := json.NewDecoder(strings.NewReader(output))
		first, err := decoder.Token()
		if err != nil || first != json.Delim('{') {
			return false
		}
		seen := make(map[string]bool, len(t.names))
		for decoder.More() {
			token, err := decoder.Token()
			key, isKey := token.(string)
			if err != nil || !isKey || seen[key] || !slices.Contains(t.names, key) {
				return false
			}
			var value *string
			if err := decoder.Decode(&value); err != nil || (value != nil && len(*value) > 1024) {
				return false
			}
			seen[key] = true
		}
		last, err := decoder.Token()
		return err == nil && last == json.Delim('}') && len(seen) == len(t.names) && decoder.Decode(new(any)) == io.EOF
	default:
		return false
	}
}

func (s *Server) runFreeTextTask(r *http.Request, task freeTextTask, budgets ...*dispatchBudget) (*http.Response, router.RouteTarget) {
	var dispatch *dispatchBudget
	if len(budgets) > 0 {
		dispatch = budgets[0]
	} else {
		dispatch = s.newDispatchBudget(r, nil, router.Decision{})
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	client := *s.client
	client.CheckRedirect = refuseRedirect
	if resp, target := s.runAttestedProviders(ctx, &client, task, dispatch); resp != nil {
		return resp, target
	}
	if ctx.Err() != nil || dispatch.exhausted() {
		return nil, router.RouteTarget{}
	}
	if s.geminiFree != nil && (task.kind == "classify" || s.geminiFree.attestedNoBilling) {
		attempt, stop := context.WithTimeout(ctx, 7*time.Second)
		resp, tryNext, status, retryAfter := s.geminiFree.classifyWithStatus(attempt, &client, s.cfg.ResolveGeminiFreeKey(), task, dispatch)
		stop()
		if status == http.StatusTooManyRequests || status == 529 {
			s.tracker.markCooldown(r.Context(), "gemini", retryAfter, time.Now().UTC())
		}
		if resp != nil {
			model := geminiFreeModel
			if len(s.geminiFree.models) > 0 {
				model = s.geminiFree.models[0]
			}
			return resp, router.RouteTarget{Provider: "gemini", Model: model}
		}
		if !tryNext || ctx.Err() != nil || dispatch.exhausted() {
			return nil, router.RouteTarget{}
		}
	}
	models := s.cfg.FreeCloud.TaskModels(task.kind)
	key := s.cfg.ResolveOpenRouterKey()
	if len(models) == 0 || key == "" {
		return nil, router.RouteTarget{}
	}
	for _, model := range models {
		if !config.IsOpenRouterFreeModel(model) {
			return nil, router.RouteTarget{}
		}
	}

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

	rankedModels := s.tracker.RankModels("openrouter", models)
	for i, model := range rankedModels {
		if ctx.Err() != nil || dispatch.exhausted() {
			break
		}
		timeout := 12 * time.Second
		if i < len(rankedModels)-1 {
			timeout = 5 * time.Second
		}
		attemptStart := time.Now()
		attemptCtx, stop := context.WithTimeout(ctx, timeout)
		resp, tryNext := requestFreeTextModel(attemptCtx, &client, s.freeCloudURL, key, model, task, dispatch)
		stop()
		if resp != nil {
			s.tracker.RecordModelSuccess("openrouter", model, time.Since(attemptStart))
			return resp, router.RouteTarget{Provider: "openrouter", Model: model}
		}
		s.tracker.RecordModelFailure("openrouter", model, 0, "", time.Now().UTC())
		if !tryNext {
			break
		}
	}
	return nil, router.RouteTarget{}
}

func requestFreeTextModel(ctx context.Context, client *http.Client, baseURL, key, model string, task freeTextTask, dispatch *dispatchBudget) (*http.Response, bool) {
	maxTokens := 256
	if task.kind == "classify" {
		maxTokens = 192
	} else if isBoundedCodingTask(task.kind) {
		maxTokens = 768
	}
	payload, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []classificationMessage{{
			Role: "user", Content: task.instruction(),
		}},
		"temperature": 0,
		"max_tokens":  maxTokens,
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
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, false
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	status, _, decoded := readInferenceJSON(client, req, &result, dispatch, router.RouteTarget{Provider: "openrouter", Model: model})
	if !decoded {
		return nil, status == http.StatusNotFound ||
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
	if choice.FinishReason != "stop" || !task.validOutput(choice.Message.Content) {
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
