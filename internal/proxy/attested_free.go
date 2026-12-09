package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func attestedProviderMatchesTask(p config.AttestedFreeProviderConfig, taskKind string) bool {
	return len(p.Tasks) == 0 || slices.Contains(p.Tasks, taskKind)
}

func (s *Server) runAttestedProviders(ctx context.Context, client *http.Client, task freeTextTask, dispatch *dispatchBudget) (*http.Response, router.RouteTarget) {
	for _, p := range s.cfg.FreeCloud.AttestedProviders {
		if ctx.Err() != nil || dispatch.exhausted() {
			break
		}
		if !attestedProviderMatchesTask(p, task.kind) {
			continue
		}
		key := s.cfg.ResolveProviderKey(p.APIKeyEnv)
		if attestedDispatchReason(p, key != "", time.Now()) != "" {
			continue
		}
		baseURL := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
		rankedModels := s.tracker.RankModels(p.Name, p.Models)
		for _, model := range rankedModels {
			if ctx.Err() != nil || dispatch.exhausted() {
				break
			}
			attemptStart := time.Now()
			attemptCtx, stop := context.WithTimeout(ctx, 8*time.Second)
			resp, tryNext, status, retryAfter := requestAttestedModel(attemptCtx, client, baseURL, key, router.RouteTarget{Provider: p.Name, Model: model}, task, dispatch)
			stop()
			now := time.Now().UTC()
			if status == http.StatusTooManyRequests || status == 529 {
				s.tracker.markCooldown(dispatch.ctx, p.Name, retryAfter, now)
			}
			if resp != nil {
				s.tracker.RecordModelSuccess(p.Name, model, time.Since(attemptStart))
				return resp, router.RouteTarget{Provider: p.Name, Model: model}
			}
			s.tracker.recordModelFailure(dispatch.ctx, p.Name, model, status, retryAfter, now)
			if !tryNext {
				break
			}
		}
	}
	return nil, router.RouteTarget{}
}

func requestAttestedModel(ctx context.Context, client *http.Client, baseURL, key string, target router.RouteTarget, task freeTextTask, dispatch *dispatchBudget) (*http.Response, bool, int, string) {
	maxTokens := 256
	if task.kind == "classify" {
		maxTokens = 192
	} else if isBoundedCodingTask(task.kind) {
		maxTokens = 768
	}
	payload, _ := json.Marshal(map[string]any{
		"model": target.Model,
		"messages": []classificationMessage{{
			Role: "user", Content: task.instruction(),
		}},
		"temperature": 0,
		"max_tokens":  maxTokens,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, false, 0, ""
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	var result struct {
		Model   string `json:"model"`
		Choices []struct {
			FinishReason string                `json:"finish_reason"`
			Message      classificationMessage `json:"message"`
		} `json:"choices"`
		Usage openAIUsage `json:"usage"`
	}
	status, retryAfter, decoded := readInferenceJSON(client, req, &result, dispatch, target)
	if !decoded {
		return nil, status == http.StatusNotFound || status == http.StatusInternalServerError || isRetryableStatus(status), status, retryAfter
	}
	if len(result.Choices) != 1 {
		return nil, true, status, retryAfter
	}
	choice := &result.Choices[0]
	choice.Message.Content = strings.TrimSpace(choice.Message.Content)
	if choice.FinishReason != "stop" || !task.validOutput(choice.Message.Content) {
		return nil, true, status, retryAfter
	}
	choice.Message.Role = "assistant"
	body, _ := json.Marshal(result)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(body)),
	}, false, http.StatusOK, ""
}
