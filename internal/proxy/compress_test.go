package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestTrimOldOpenAIToolOutputs(t *testing.T) {
	cfg := config.CompressionConfig{
		Enabled:            true,
		KeepRecentMessages: 2,
		MinToolResultChars: 100,
		HeadChars:          20,
		TailChars:          20,
	}

	largeOld := strings.Repeat("A", 150)
	largeRecent := strings.Repeat("B", 150)
	req := map[string]any{
		"model": "gpt-4o",
		"messages": []map[string]any{
			{"role": "system", "content": strings.Repeat("S", 150)},
			{"role": "tool", "content": largeOld},
			{"role": "tool", "content": "small"},
			{"role": "user", "content": "next"},
			{"role": "tool", "content": largeRecent},
		},
	}
	raw, _ := json.Marshal(req)

	out, saved := trimOldOpenAIToolOutputs(raw, cfg)
	if saved != 110 {
		t.Fatalf("expected 110 saved chars, got %d", saved)
	}

	var parsed struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parsed.Messages[1].Content, "trimmed 110 chars") {
		t.Fatalf("expected old tool output to be trimmed, got %q", parsed.Messages[1].Content)
	}
	if parsed.Messages[2].Content != "small" {
		t.Fatalf("expected small tool output untouched")
	}
	if parsed.Messages[4].Content != largeRecent {
		t.Fatalf("expected recent tool output untouched")
	}
}

func TestCompressMessagesAutoPreservesDiagnosticsAndInput(t *testing.T) {
	long := strings.Repeat("head line\n", 80) + "ERROR: important failure\n" + strings.Repeat("middle\n", 100) + strings.Repeat("tail line\n", 80)
	in := []map[string]any{{"role": "tool", "content": long}, {"role": "user", "content": long}, {"role": "assistant", "content": long}}
	out, saved, did := CompressMessagesAuto(in, " AUTO ", "router/free", 500)
	if !did || saved <= 0 || len(out) != len(in) {
		t.Fatalf("did=%v saved=%d len=%d", did, saved, len(out))
	}
	for i := 0; i < 2; i++ {
		got := out[i]["content"].(string)
		if len(got) > 500 || !strings.Contains(got, "ERROR: important failure") || !strings.Contains(got, "compressed") {
			t.Fatalf("message %d not compressed safely: %d chars", i, len(got))
		}
		if in[i]["content"] != long || reflect.ValueOf(out[i]).Pointer() == reflect.ValueOf(in[i]).Pointer() {
			t.Fatalf("message %d input was mutated or map not copied", i)
		}
	}
	if out[2]["content"] != long || reflect.ValueOf(out[2]).Pointer() != reflect.ValueOf(in[2]).Pointer() {
		t.Fatal("assistant message should be shared and untouched")
	}
}

func TestCompressTextBlockTailOrderAndUTF8(t *testing.T) {
	content := "head one\nhead two\n" + strings.Repeat("界🙂", 40) + "\ntail one\ntail two\ntail three"
	got := compressTextBlock(content, 120)
	one, two, three := strings.Index(got, "tail one"), strings.Index(got, "tail two"), strings.Index(got, "tail three")
	if one < 0 || two < 0 || three < 0 || one > two || two > three {
		t.Fatalf("tail lines are out of chronological order: %q", got)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("compressed output contains invalid UTF-8: %q", got)
	}
}

func TestCompressMessagesAutoNoOpUnlessOptedInForFreeModel(t *testing.T) {
	messages := []map[string]any{{"role": "tool", "content": strings.Repeat("x", 500)}}
	for _, tc := range []struct{ header, model string }{{"", "router/free"}, {"auto", "gpt-5"}, {"auto", "claude-sonnet"}} {
		out, saved, did := CompressMessagesAuto(messages, tc.header, tc.model, 100)
		if did || saved != 0 || reflect.ValueOf(out[0]).Pointer() != reflect.ValueOf(messages[0]).Pointer() {
			t.Errorf("unexpected compression for %q / %q", tc.header, tc.model)
		}
	}
}

func TestMaybeCompressOpenAIProxyRequest(t *testing.T) {
	var upstreamContent string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Error(err)
			return
		}
		messages := payload["messages"].([]any)
		upstreamContent = messages[0].(map[string]any)["content"].(string)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer upstream.Close()
	srv, _, _ := newTestServer(t, "http://127.0.0.1:1", upstream.URL, 10000)
	provider := srv.cfg.Providers["openai"]
	provider.Type = "openai_compatible"
	srv.cfg.Providers["openai"] = provider
	srv.cfg.FreeCloud.VerifiedOnly = false
	t.Setenv("LLRP_COMPRESS_KEY", "test-key")
	srv.cfg.FreeCloud.AttestedProviders = []config.AttestedFreeProviderConfig{{Name: "openai", APIKeyEnv: "LLRP_COMPRESS_KEY", NoBillingAttested: true, Models: []string{"gpt-4o"}}}
	srv.cfg.Routing.Rules = []config.RoutingRule{{Name: "free alias", Match: config.MatchRule{ModelAlias: "router/free"}, Target: "openai:gpt-4o"}}
	srv.engine, _ = router.NewEngine(srv.cfg)
	proxy := httptest.NewServer(srv.Handler())
	defer proxy.Close()
	content := strings.Repeat("ordinary log line\n", 500) + "ERROR: preserve upstream failure\n" + strings.Repeat("tail log line\n", 500)
	body, _ := json.Marshal(map[string]any{"model": "router/free", "messages": []map[string]any{{"role": "tool", "content": content}}})
	req, _ := http.NewRequest(http.MethodPost, proxy.URL+"/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Router-Compress", "auto")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if len(upstreamContent) >= len(content) || !strings.Contains(upstreamContent, "ERROR: preserve upstream failure") {
		t.Fatalf("upstream content not compressed safely: %d chars", len(upstreamContent))
	}
	if resp.Header.Get("X-Router-Compressed") != "true" || resp.Header.Get("X-Router-Compressed-Saved-Chars") == "" {
		t.Fatalf("missing compression headers: %v", resp.Header)
	}
}

func TestTrimOldAnthropicToolResultsAndInjectCacheControl(t *testing.T) {
	cfg := config.CompressionConfig{
		Enabled:               true,
		KeepRecentMessages:    1,
		MinToolResultChars:    100,
		HeadChars:             15,
		TailChars:             15,
		AnthropicCacheControl: true,
	}

	largeOld := strings.Repeat("X", 130)
	req := map[string]any{
		"model":  "claude-sonnet-4-20250514",
		"system": "You are a helpful coding assistant.",
		"tools": []map[string]any{
			{"name": "read_file", "description": "read"},
			{"name": "write_file", "description": "write"},
		},
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "tool_result", "tool_use_id": "1", "content": largeOld},
				},
			},
			{"role": "user", "content": "latest question"},
		},
	}
	raw, _ := json.Marshal(req)

	trimmed, saved := trimOldAnthropicToolResults(raw, cfg)
	if saved != 100 {
		t.Fatalf("expected 100 saved chars, got %d", saved)
	}
	boosted, _ := injectAnthropicCacheControl(trimmed, 1)

	var parsed struct {
		System []map[string]any `json:"system"`
		Tools  []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(boosted, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.System) != 1 || parsed.System[0]["cache_control"] == nil {
		t.Fatalf("expected system cache_control injected, got %+v", parsed.System)
	}
	if parsed.Tools[0]["cache_control"] != nil || parsed.Tools[1]["cache_control"] == nil {
		t.Fatalf("expected cache_control only on final tool, got %+v", parsed.Tools)
	}
}

func TestTrimTextUTF8AndBypassHeader(t *testing.T) {
	s := strings.Repeat("─", 60) + strings.Repeat("🚀", 60)
	trimmed, saved, did := trimText(s, 50, 10, 10)
	if !did || saved != 100 || strings.ContainsRune(trimmed, '\ufffd') {
		t.Fatalf("expected clean UTF-8 rune trim, got did=%v saved=%d trimmed=%q", did, saved, trimmed)
	}
}
