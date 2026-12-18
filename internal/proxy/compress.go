package proxy

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

// CompressMessagesAuto reduces large user and tool message strings for free routes.
func CompressMessagesAuto(messages []map[string]any, headerVal, targetModel string, maxMsgChars int) ([]map[string]any, int, bool) {
	if !strings.EqualFold(strings.TrimSpace(headerVal), "auto") || !strings.HasPrefix(strings.TrimSpace(targetModel), "router/free") {
		return messages, 0, false
	}
	if maxMsgChars <= 0 {
		maxMsgChars = 4000
	}
	out := append([]map[string]any(nil), messages...)
	saved := 0
	for i, message := range messages {
		role, _ := message["role"].(string)
		content, ok := message["content"].(string)
		if !ok || (role != "tool" && role != "user") || len(content) <= maxMsgChars {
			continue
		}
		compressed := compressTextBlock(content, maxMsgChars)
		if len(compressed) < len(content) {
			copyMessage := make(map[string]any, len(message)+1)
			for key, value := range message {
				copyMessage[key] = value
			}
			copyMessage["content"] = compressed
			out[i] = copyMessage
			saved += len(content) - len(compressed)
		}
	}
	return out, saved, saved > 0
}

func compressTextBlock(content string, maxChars int) string {
	lines := strings.Split(content, "\n")
	headBudget, tailBudget := maxChars*40/100, maxChars*40/100
	var head, tail strings.Builder
	for _, line := range lines {
		if head.Len()+len(line)+1 > headBudget {
			break
		}
		if head.Len() > 0 {
			head.WriteByte('\n')
		}
		head.WriteString(line)
	}
	tailStart := len(lines)
	tailSize := 0
	for i := len(lines) - 1; i >= 0; i-- {
		extra := len(lines[i])
		if tailStart < len(lines) {
			extra++
		}
		if tailSize+extra > tailBudget {
			break
		}
		tailStart = i
		tailSize += extra
	}
	// The backwards scan selects the suffix only; emit it in input order.
	tail.Reset()
	for i := tailStart; i < len(lines); i++ {
		if tail.Len() > 0 {
			tail.WriteByte('\n')
		}
		tail.WriteString(lines[i])
	}
	seen := map[string]bool{}
	var important []string
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "warning") || strings.Contains(lower, "panic") || strings.Contains(lower, "fail") {
			if !seen[line] {
				important = append(important, line)
				seen[line] = true
			}
		}
	}
	headText, tailText := head.String(), tail.String()
	for len(important) > 0 {
		middle := strings.Join(important, "\n")
		candidate := composeCompressedText(content, maxChars, headText, middle, tailText)
		if len(candidate) <= maxChars {
			return candidate
		}
		if len(important) > 1 {
			important = important[:len(important)-1]
			continue
		}
		important = nil
	}
	marker := fmt.Sprintf("[... compressed %d -> %d chars ...]", len(content), maxChars)
	if len(marker) > maxChars {
		return utf8Prefix(content, maxChars)
	}
	available := maxChars - len(marker) - 2
	if available < 0 {
		return marker[:maxChars]
	}
	h := available * 40 / 100
	t := available - h
	var result strings.Builder
	result.Grow(maxChars)
	result.WriteString(utf8Prefix(content, h))
	result.WriteByte('\n')
	result.WriteString(marker)
	result.WriteByte('\n')
	result.WriteString(utf8Suffix(content, t))
	return utf8Prefix(result.String(), maxChars)
}

func utf8Prefix(s string, maxBytes int) string {
	if maxBytes >= len(s) {
		return s
	}
	if maxBytes < 0 {
		return ""
	}
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}

func utf8Suffix(s string, maxBytes int) string {
	if maxBytes >= len(s) {
		return s
	}
	if maxBytes < 0 {
		return ""
	}
	start := len(s) - maxBytes
	for start < len(s) && !utf8.RuneStart(s[start]) {
		start++
	}
	return s[start:]
}

func composeCompressedText(content string, maxChars int, parts ...string) string {
	guess := maxChars
	for i := 0; i < 4; i++ {
		withMarker := []string{parts[0], fmt.Sprintf("[... compressed %d -> %d chars ...]", len(content), guess), parts[1], parts[2]}
		candidate := joinNonEmpty(withMarker)
		if len(candidate) == guess {
			return candidate
		}
		guess = len(candidate)
	}
	withMarker := []string{parts[0], fmt.Sprintf("[... compressed %d -> %d chars ...]", len(content), guess), parts[1], parts[2]}
	return joinNonEmpty(withMarker)
}

func joinNonEmpty(parts []string) string {
	var out strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(part)
	}
	return out.String()
}

// readAndMaybeCompressOpenAIChat validates POST, reads body, and applies opt-in compression.
func readAndMaybeCompressOpenAIChat(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return nil, false
	}
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to read request body")
		return nil, false
	}
	return maybeCompressOpenAIRequest(rawBody, r.Header.Get("X-Router-Compress"), w), true
}

// maybeCompressOpenAIRequest applies opt-in compression and reports it to the caller.
func maybeCompressOpenAIRequest(rawBody []byte, headerVal string, w http.ResponseWriter) []byte {
	var payload map[string]any
	if json.Unmarshal(rawBody, &payload) != nil {
		return rawBody
	}
	model, _ := payload["model"].(string)
	items, ok := payload["messages"].([]any)
	if !ok {
		return rawBody
	}
	messages := make([]map[string]any, len(items))
	for i, item := range items {
		messages[i], _ = item.(map[string]any)
	}
	compressed, saved, did := CompressMessagesAuto(messages, headerVal, model, 4000)
	if !did {
		return rawBody
	}
	payload["messages"] = compressed
	updated, err := json.Marshal(payload)
	if err != nil {
		return rawBody
	}
	if w != nil {
		w.Header().Set("X-Router-Compressed", "true")
		w.Header().Set("X-Router-Compressed-Saved-Chars", strconv.Itoa(saved))
	}
	return updated
}

func shouldCompress(r *http.Request, cfg config.CompressionConfig) bool {
	if !cfg.Enabled {
		return false
	}
	return !strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Router-Compress")), "off")
}

func trimText(s string, minChars, headChars, tailChars int) (string, int, bool) {
	if minChars < 0 || headChars < 0 || tailChars < 0 {
		return s, 0, false
	}
	runes := []rune(s)
	if len(runes) <= minChars || headChars+tailChars >= len(runes) {
		return s, 0, false
	}
	trimmedCount := len(runes) - headChars - tailChars
	out := fmt.Sprintf("%s\n...[trimmed %d chars by llm-router]...\n%s", string(runes[:headChars]), trimmedCount, string(runes[len(runes)-tailChars:]))
	return out, trimmedCount, true
}

// trimOldOpenAIToolOutputs collapses large tool-role messages older than KeepRecentMessages.
// System/developer messages and recent turns are never modified.
func trimOldOpenAIToolOutputs(raw []byte, cfg config.CompressionConfig) ([]byte, int) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return raw, 0
	}
	msgs, ok := payload["messages"].([]any)
	if !ok || len(msgs) <= cfg.KeepRecentMessages {
		return raw, 0
	}

	cutoff := len(msgs) - cfg.KeepRecentMessages
	totalSaved := 0
	changed := false

	for i := 0; i < cutoff; i++ {
		m, ok := msgs[i].(map[string]any)
		if !ok {
			continue
		}
		role, _ := m["role"].(string)
		if role != "tool" {
			continue
		}
		content, ok := m["content"].(string)
		if !ok {
			continue
		}
		if trimmed, saved, did := trimText(content, cfg.MinToolResultChars, cfg.HeadChars, cfg.TailChars); did {
			m["content"] = trimmed
			totalSaved += saved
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
	return encoded, totalSaved
}

// trimOldAnthropicToolResults collapses large tool_result blocks older than KeepRecentMessages.
func trimOldAnthropicToolResults(raw []byte, cfg config.CompressionConfig) ([]byte, int) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return raw, 0
	}
	msgs, ok := payload["messages"].([]any)
	if !ok || len(msgs) <= cfg.KeepRecentMessages {
		return raw, 0
	}

	cutoff := len(msgs) - cfg.KeepRecentMessages
	totalSaved := 0
	changed := false

	for i := 0; i < cutoff; i++ {
		m, ok := msgs[i].(map[string]any)
		if !ok {
			continue
		}
		blocks, ok := m["content"].([]any)
		if !ok {
			continue
		}
		for _, blkAny := range blocks {
			blk, ok := blkAny.(map[string]any)
			if !ok {
				continue
			}
			if t, _ := blk["type"].(string); t != "tool_result" {
				continue
			}
			if contentStr, ok := blk["content"].(string); ok {
				if trimmed, saved, did := trimText(contentStr, cfg.MinToolResultChars, cfg.HeadChars, cfg.TailChars); did {
					blk["content"] = trimmed
					totalSaved += saved
					changed = true
				}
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
	return encoded, totalSaved
}
