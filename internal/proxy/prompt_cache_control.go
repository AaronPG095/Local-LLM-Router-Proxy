package proxy

import "encoding/json"

func injectAnthropicCacheControl(raw []byte, minChars int) ([]byte, bool) {
	if minChars <= 0 {
		minChars = 4096
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return raw, false
	}

	changed := false
	ephemeral := map[string]any{"type": "ephemeral"}
	if system, ok := payload["system"].(string); ok && len(system) >= minChars {
		payload["system"] = []any{map[string]any{
			"type": "text", "text": system, "cache_control": ephemeral,
		}}
		changed = true
	} else if blocks, ok := payload["system"].([]any); ok {
		total := 0
		for _, block := range blocks {
			if blockMap, ok := block.(map[string]any); ok {
				if text, ok := blockMap["text"].(string); ok {
					total += len(text)
				}
			}
		}
		if total >= minChars && len(blocks) > 0 {
			if last, ok := blocks[len(blocks)-1].(map[string]any); ok {
				if _, annotated := last["cache_control"]; !annotated {
					last["cache_control"] = ephemeral
					changed = true
				}
			}
		}
	}

	if tools, ok := payload["tools"].([]any); ok && len(tools) > 0 {
		encodedTools, err := json.Marshal(tools)
		if err == nil && len(encodedTools) >= minChars {
			if last, ok := tools[len(tools)-1].(map[string]any); ok {
				if _, annotated := last["cache_control"]; !annotated {
					last["cache_control"] = ephemeral
					changed = true
				}
			}
		}
	}
	if !changed {
		return raw, false
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return raw, false
	}
	return encoded, true
}
