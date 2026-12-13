package proxy

import (
	"encoding/json"
	"fmt"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

// CompactLargeLogText keeps the beginning and end of large tool output.
func CompactLargeLogText(s string, maxChars, headChars, tailChars int) (string, int) {
	if maxChars <= 0 {
		maxChars = 4096
	}
	if headChars <= 0 {
		headChars = 600
	}
	if tailChars <= 0 {
		tailChars = 600
	}
	if len(s) <= maxChars || len(s) <= headChars+tailChars+32 {
		return s, 0
	}
	trimmed := len(s) - headChars - tailChars
	compacted := s[:headChars] + fmt.Sprintf("\n...[trimmed %d chars]...\n", trimmed) + s[len(s)-tailChars:]
	return compacted, len(s) - len(compacted)
}

func compactToolOutput(s string, cfg config.CompressionConfig) (string, int) {
	return CompactLargeLogText(s, cfg.MinToolResultChars, cfg.HeadChars, cfg.TailChars)
}

// trimAnthropicToolOutputs compacts tool_result blocks in older messages.
func trimAnthropicToolOutputs(raw []byte, cfg config.CompressionConfig) ([]byte, int) {
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return raw, 0
	}
	msgs, ok := payload["messages"].([]any)
	if !ok || cfg.KeepRecentMessages < 0 || len(msgs) <= cfg.KeepRecentMessages {
		return raw, 0
	}
	changed, saved := false, 0
	for _, item := range msgs[:len(msgs)-cfg.KeepRecentMessages] {
		msg, ok := item.(map[string]any)
		if !ok {
			continue
		}
		blocks, ok := msg["content"].([]any)
		if !ok {
			continue
		}
		for _, blockItem := range blocks {
			block, ok := blockItem.(map[string]any)
			if !ok || block["type"] != "tool_result" {
				continue
			}
			content, ok := block["content"].(string)
			if !ok {
				continue
			}
			compacted, n := compactToolOutput(content, cfg)
			if n > 0 {
				block["content"] = compacted
				saved += n
				changed = true
			}
		}
	}
	if !changed {
		return raw, 0
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return raw, 0
	}
	return encoded, saved
}

// trimResponsesToolOutputs compacts function_call_output items in older input entries.
func trimResponsesToolOutputs(raw []byte, cfg config.CompressionConfig) ([]byte, int) {
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil {
		return raw, 0
	}
	input, ok := payload["input"].([]any)
	if !ok || cfg.KeepRecentMessages < 0 || len(input) <= cfg.KeepRecentMessages {
		return raw, 0
	}
	changed, saved := false, 0
	for _, item := range input[:len(input)-cfg.KeepRecentMessages] {
		entry, ok := item.(map[string]any)
		if !ok || entry["type"] != "function_call_output" {
			continue
		}
		output, ok := entry["output"].(string)
		if !ok {
			continue
		}
		compacted, n := compactToolOutput(output, cfg)
		if n > 0 {
			entry["output"] = compacted
			saved += n
			changed = true
		}
	}
	if !changed {
		return raw, 0
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return raw, 0
	}
	return encoded, saved
}
