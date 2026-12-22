package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/mcp"
)

func TestResolveRouterURL(t *testing.T) {
	for _, input := range []string{"", " \t\n "} {
		if got := resolveRouterURL(input); got != "http://127.0.0.1:8787" {
			t.Errorf("resolveRouterURL(%q) = %q, want default URL", input, got)
		}
	}
	if got := resolveRouterURL("  https://router.example.test/  "); got != "https://router.example.test/" {
		t.Errorf("resolveRouterURL(custom) = %q, want trimmed URL", got)
	}
}

func TestRouterMCPStdioLifecycle(t *testing.T) {
	srv := mcp.NewServer(resolveRouterURL(""))
	input := "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{}}\n" +
		"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\"}\n"
	var output bytes.Buffer
	if err := srv.Serve(strings.NewReader(input), &output); err != nil {
		t.Fatalf("Serve() error = %v", err)
	}

	scanner := bufio.NewScanner(&output)
	responses := make([]map[string]json.RawMessage, 0, 2)
	for scanner.Scan() {
		var response map[string]json.RawMessage
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			t.Fatalf("invalid JSON-RPC response %q: %v", scanner.Text(), err)
		}
		responses = append(responses, response)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("reading responses: %v", err)
	}
	if len(responses) != 2 {
		t.Fatalf("got %d responses, want 2", len(responses))
	}
	for i, id := range []string{"1", "2"} {
		if got := string(responses[i]["jsonrpc"]); got != `"2.0"` {
			t.Errorf("response %d jsonrpc = %s, want \"2.0\"", i, got)
		}
		if got := string(responses[i]["id"]); got != id {
			t.Errorf("response %d id = %s, want %s", i, got, id)
		}
		if _, ok := responses[i]["result"]; !ok {
			t.Errorf("response %d has no result", i)
		}
	}

	var listResult struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(responses[1]["result"], &listResult); err != nil {
		t.Fatalf("decode tools/list result: %v", err)
	}
	names := make(map[string]bool, len(listResult.Tools))
	for _, tool := range listResult.Tools {
		names[tool.Name] = true
	}
	for _, name := range []string{"offload_llm", "draft_and_verify", "ceremony"} {
		if !names[name] {
			t.Errorf("tools/list is missing %q", name)
		}
	}
}
