package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/proxy"
)

func toolDefinitions() []map[string]any {
	tools := []map[string]any{
		{
			"name":        "offload_llm",
			"description": "Offload supported tasks to the local LLM Router Proxy. Use non_sensitive for text approved for verified free cloud routing; ultra-long context requests may use router/long. Use local for work that must stay on this machine.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"task": map[string]any{
						"type":        "string",
						"enum":        []string{"commit_msg", "log_trim", "classify", "summarize", "extract", "pr_summary", "explain", "draft_tests", "boilerplate"},
						"description": "Task category used for X-Router-Task policy routing.",
					},
					"prompt": map[string]any{
						"type":        "string",
						"description": "User prompt or text payload to process.",
					},
					"long_context": map[string]any{
						"type":        "boolean",
						"description": "Explicitly request the router/long model for an ultra-long context task. Requires privacy=non_sensitive.",
					},
					"system": map[string]any{
						"type":        "string",
						"description": "Optional system instruction.",
					},
					"deterministic": map[string]any{
						"type":        "boolean",
						"description": "Set temperature=0 for L1 exact caching (default true).",
					},
					"semantic_cache": map[string]any{
						"type":        "boolean",
						"description": "Opt in to L2 semantic caching via X-Router-Semantic-Cache: allow (default false).",
					},
					"privacy": map[string]any{
						"type":        "string",
						"enum":        []string{"default", "local", "non_sensitive"},
						"description": "Use local for private inputs and non_sensitive for inputs approved for automatic verified free cloud routing.",
					},
					"allow_free_cloud": map[string]any{
						"type":        "boolean",
						"description": "Explicitly allow a configured free cloud text task.",
					},
					"labels": map[string]any{
						"type":     "array",
						"items":    map[string]any{"type": "string", "maxLength": 32},
						"minItems": 2, "maxItems": 12, "uniqueItems": true,
						"description": "Allowed classification labels when opting in to free cloud.",
					},
					"fields": map[string]any{
						"type": "array", "minItems": 1, "maxItems": 12, "uniqueItems": true,
						"items":       map[string]any{"type": "string", "pattern": "^[a-z][a-z0-9_]{0,31}$"},
						"description": "Output field names for extract. Each value is a string or null.",
					},
				},
				"required": []string{"task", "prompt"},
			},
		},
		{
			"name":        "router_metrics",
			"description": "Fetch live token, cost savings, cache hit rate, and latency metrics from the Local LLM Router Proxy (/metrics/summary).",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			"name":        "router_cache_purge",
			"description": "Purge cached responses from the Local LLM Router Proxy (DELETE /cache).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"namespace": map[string]any{
						"type":        "string",
						"description": "Optional route_namespace to purge; omit to purge all entries.",
					},
				},
			},
		},
		{
			"name":        "codex_exec",
			"description": "Run a bounded task through the local Codex CLI using the user's native ChatGPT login (read-only sandbox by default).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"prompt": map[string]any{
						"type":        "string",
						"description": "Task prompt to send to codex exec.",
					},
					"workdir": map[string]any{
						"type":        "string",
						"description": "Optional working directory for codex exec.",
					},
					"sandbox": map[string]any{
						"type":        "string",
						"enum":        []string{"read-only", "workspace-write"},
						"description": "Sandbox mode passed to codex exec -s (default read-only).",
					},
					"timeout_seconds": map[string]any{
						"type":        "integer",
						"description": "Execution timeout in seconds (default 120, clamped to [10, 300]).",
					},
					"model": map[string]any{
						"type":        "string",
						"description": "Optional Codex model override. Omit to use ~/.codex/config.toml.",
					},
					"reasoning_effort": map[string]any{
						"type":        "string",
						"enum":        []string{"low", "medium", "high"},
						"description": "Optional reasoning effort override. Omit to use ~/.codex/config.toml.",
					},
				},
				"required": []string{"prompt"},
			},
		},
	}
	return append(tools, gatewayToolDefinitions()...)
}
func (s *Server) callOffloadLLM(ctx context.Context, rawArgs json.RawMessage) map[string]any {
	_ = s.EnsureProxyRunning(ctx)
	var args struct {
		Task           string   `json:"task"`
		Prompt         string   `json:"prompt"`
		LongContext    bool     `json:"long_context"`
		System         string   `json:"system"`
		Deterministic  *bool    `json:"deterministic"`
		SemanticCache  bool     `json:"semantic_cache"`
		Privacy        string   `json:"privacy"`
		AllowFreeCloud bool     `json:"allow_free_cloud"`
		Labels         []string `json:"labels"`
		Fields         []string `json:"fields"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil || args.Task == "" || args.Prompt == "" {
		return mcpError("offload_llm requires non-empty 'task' and 'prompt'")
	}
	args.Prompt, _ = proxy.TrimOversizedContext(args.Prompt, 24000)

	var msgs []map[string]string
	if args.System != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": args.System})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": args.Prompt})

	payload := map[string]any{
		"model":    selectOffloadModel(args.Task, args.Privacy, len(args.Prompt), args.LongContext),
		"messages": msgs,
		"stream":   false,
	}
	if args.Deterministic == nil || *args.Deterministic {
		payload["temperature"] = 0
	}
	bodyBytes, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.routerURL+"/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return mcpError("build request failed: " + err.Error())
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Router-Task", args.Task)
	if args.SemanticCache {
		req.Header.Set("X-Router-Semantic-Cache", "allow")
	}
	if strings.EqualFold(args.Privacy, "local") {
		req.Header.Set("X-Router-Privacy", "local")
	} else if strings.EqualFold(args.Privacy, "non_sensitive") {
		req.Header.Set("X-Router-Privacy", "non-sensitive")
	}
	if args.AllowFreeCloud {
		req.Header.Set("X-Router-Free-Cloud", "allow")
	}
	if len(args.Labels) > 0 {
		labels, _ := json.Marshal(args.Labels)
		req.Header.Set("X-Router-Classify-Labels", string(labels))
	}
	if len(args.Fields) > 0 {
		fields, _ := json.Marshal(args.Fields)
		req.Header.Set("X-Router-Extract-Fields", string(fields))
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return mcpError(fmt.Sprintf("router proxy unreachable at %s (%v). Start it with scripts/start-proxy.ps1", s.routerURL, err))
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return mcpError("read proxy response failed: " + err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		return mcpError(fmt.Sprintf("proxy returned HTTP %d: %s", resp.StatusCode, string(respBytes)))
	}

	var oaiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &oaiResp); err != nil || len(oaiResp.Choices) == 0 {
		return mcpError("unexpected proxy response JSON: " + string(respBytes))
	}

	provider := resp.Header.Get("X-Router-Provider")
	model := resp.Header.Get("X-Router-Model")
	cacheStatus := resp.Header.Get("X-Router-Cache")
	if cacheStatus == "" {
		cacheStatus = "miss"
	}
	text := fmt.Sprintf("[provider=%s, model=%s, cache=%s]\n%s", provider, model, cacheStatus, oaiResp.Choices[0].Message.Content)
	return mcpText(withSavings(text, s.fetchSavingsSummary(ctx)))
}

const offloadLongContextThreshold = 128 * 1024

func selectOffloadModel(task, privacy string, promptChars int, longContext bool) string {
	if !strings.EqualFold(strings.TrimSpace(privacy), "non_sensitive") {
		return "router/local"
	}
	if longContext || promptChars > offloadLongContextThreshold {
		return "router/long"
	}
	switch task {
	case "draft_tests", "boilerplate", "explain", "pr_summary", "summarize":
		return "router/free"
	default:
		return "router/free-fast"
	}
}
