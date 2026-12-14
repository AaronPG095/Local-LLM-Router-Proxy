package proxy

import (
	"encoding/json"
	"strings"
)

type openAIUsage struct {
	PromptTokens        int64 `json:"prompt_tokens"`
	CompletionTokens    int64 `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

type openAIEnvelope struct {
	Usage *openAIUsage `json:"usage"`
}

func extractOpenAIMeta(raw []byte) (systemPrompt string, hasTools bool, hasReasoning bool) {
	var payload struct {
		ReasoningEffort string          `json:"reasoning_effort"`
		Tools           json.RawMessage `json:"tools"`
		Messages        []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil {
		if payload.ReasoningEffort != "" {
			hasReasoning = true
		}
		if len(payload.Tools) > 0 && string(payload.Tools) != "null" && string(payload.Tools) != "[]" {
			hasTools = true
		}
		var sb strings.Builder
		for _, m := range payload.Messages {
			if m.Role == "system" || m.Role == "developer" {
				sb.WriteString(m.Content)
			}
		}
		systemPrompt = sb.String()
	}
	return systemPrompt, hasTools, hasReasoning
}

// prepareOpenAIBody extracts model/stream flags and injects stream_options.include_usage=true
// when streaming so the proxy always receives final token usage.
func prepareOpenAIBody(raw []byte) (modified []byte, model string, isStream bool) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw, "", false
	}
	if v, ok := m["model"].(string); ok {
		model = v
	}
	if v, ok := m["stream"].(bool); ok {
		isStream = v
	}
	if isStream {
		if _, hasOpts := m["stream_options"]; !hasOpts {
			m["stream_options"] = map[string]any{"include_usage": true}
			if encoded, err := json.Marshal(m); err == nil {
				return encoded, model, isStream
			}
		}
	}
	return raw, model, isStream
}
func rewriteOpenAIModel(raw []byte, newModel string) []byte {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw
	}
	m["model"] = newModel
	encoded, err := json.Marshal(m)
	if err != nil {
		return raw
	}
	return encoded
}
