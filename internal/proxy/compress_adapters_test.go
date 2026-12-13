package proxy

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestCompactLargeLogText(t *testing.T) {
	input := strings.Repeat("a", 20) + strings.Repeat("b", 50) + strings.Repeat("c", 20)
	got, saved := CompactLargeLogText(input, 40, 10, 10)
	want := "aaaaaaaaaa\n...[trimmed 70 chars]...\ncccccccccc"
	if got != want || saved != len(input)-len(want) {
		t.Fatalf("CompactLargeLogText() = (%q, %d), want (%q, %d)", got, saved, want, len(input)-len(want))
	}
	unchanged, n := CompactLargeLogText("short", 1, 0, 0)
	if unchanged != "short" || n != 0 {
		t.Fatalf("short text changed: (%q, %d)", unchanged, n)
	}
}

func TestTrimAnthropicToolOutputs(t *testing.T) {
	large := strings.Repeat("x", 100)
	raw := []byte(`{"messages":[{"role":"user","content":[{"type":"tool_result","content":"` + large + `"}]},{"role":"assistant","content":"recent"}]}`)
	cfg := config.CompressionConfig{KeepRecentMessages: 1, MinToolResultChars: 20, HeadChars: 5, TailChars: 5}
	got, saved := trimAnthropicToolOutputs(raw, cfg)
	var payload struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(got, &payload); err != nil {
		t.Fatal(err)
	}
	var blocks []struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(payload.Messages[0].Content, &blocks); err != nil {
		t.Fatal(err)
	}
	if saved <= 0 || !strings.Contains(blocks[0].Content, "trimmed 90 chars") {
		t.Fatalf("unexpected result: saved=%d content=%q", saved, blocks[0].Content)
	}
	if !strings.Contains(string(got), `"recent"`) {
		t.Fatalf("recent message changed: %s", got)
	}
}

func TestTrimResponsesToolOutputs(t *testing.T) {
	large := strings.Repeat("y", 100)
	raw := []byte(`{"input":[{"type":"function_call_output","output":"` + large + `"},{"type":"message","content":"recent"}]}`)
	cfg := config.CompressionConfig{KeepRecentMessages: 1, MinToolResultChars: 20, HeadChars: 5, TailChars: 5}
	got, saved := trimResponsesToolOutputs(raw, cfg)
	var payload struct {
		Input []struct {
			Type   string `json:"type"`
			Output string `json:"output"`
		} `json:"input"`
	}
	if err := json.Unmarshal(got, &payload); err != nil {
		t.Fatal(err)
	}
	if saved <= 0 || !strings.Contains(payload.Input[0].Output, "trimmed 90 chars") {
		t.Fatalf("unexpected result: saved=%d output=%q", saved, payload.Input[0].Output)
	}
	if !strings.Contains(string(got), `"recent"`) {
		t.Fatalf("recent input item changed: %s", got)
	}
}
