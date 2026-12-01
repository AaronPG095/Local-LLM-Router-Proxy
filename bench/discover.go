package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

var nonChatSubstrings = []string{
	"embed", "whisper", "guard", "safety", "orpheus",
	"tts", "rerank", "moderation", "audio", "image",
}

func isNonChatModel(id string) bool {
	low := strings.ToLower(strings.TrimSpace(id))
	if low == "" {
		return true
	}
	for _, sub := range nonChatSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

func classifyModelTier(id string) string {
	low := strings.ToLower(id)
	for _, heavy := range []string{"120b", "70b", "49b", "32b", "27b", "command-a", "large", "pro", "ultra"} {
		if strings.Contains(low, heavy) {
			return "B"
		}
	}
	if strings.Contains(low, "flash") && !strings.Contains(low, "flash-lite") {
		return "B"
	}
	return "A"
}

type canaryCase struct {
	name   string
	prompt string
}

var canaryCases = []canaryCase{
	{name: "json", prompt: `Reply with only valid JSON: {"status":"ok"}`},
	{name: "code", prompt: `Fix the off-by-one bug and reply with only the corrected line: for i := 0; i <= len(s); i++`},
	{name: "exact", prompt: `Reply with only the single word: READY`},
}

func evaluateCanaryResponse(caseName, output string) bool {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return false
	}
	switch caseName {
	case "json":
		var obj map[string]string
		return json.Unmarshal([]byte(trimmed), &obj) == nil && obj["status"] == "ok"
	case "code":
		return strings.Contains(trimmed, "< len(s)") || strings.Contains(trimmed, "len(s)-1") || strings.Contains(trimmed, "len(s) - 1")
	case "exact":
		return strings.EqualFold(trimmed, "READY")
	default:
		return false
	}
}

type discoverResult struct {
	provider   string
	tier       string
	model      string
	score      int
	avgLatency int64
}

func runDiscover(configPath string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config %s: %v\n", configPath, err)
		os.Exit(1)
	}
	_ = cfg.LoadCredentials(os.Getenv("LLM_ROUTER_CREDENTIAL_STORE"))

	client := &http.Client{Timeout: 12 * time.Second}
	var results []discoverResult

	for _, p := range cfg.FreeCloud.AttestedProviders {
		key := cfg.ResolveProviderKey(p.APIKeyEnv)
		if key == "" {
			continue
		}
		models := fetchOpenAIChatModels(client, p.BaseURL, key)
		if len(models) == 0 {
			models = p.Models
		}
		if len(models) > 2 {
			models = models[:2]
		}
		for _, m := range models {
			score, avgMs := runCanaryOnOpenAI(client, p.BaseURL, key, m)
			results = append(results, discoverResult{
				provider:   p.Name,
				tier:       classifyModelTier(m),
				model:      m,
				score:      score,
				avgLatency: avgMs,
			})
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return results[i].avgLatency < results[j].avgLatency
	})

	fmt.Println("# Local LLM Router Proxy — Model Discovery & Canary")
	fmt.Println()
	fmt.Println("| Provider | Tier | Model | Canary Score | Avg Latency |")
	fmt.Println("| :--- | :---: | :--- | :---: | ---: |")
	for _, r := range results {
		fmt.Printf("| %s | %s | %s | %d/3 | %dms |\n", r.provider, r.tier, r.model, r.score, r.avgLatency)
	}
}

func fetchOpenAIChatModels(client *http.Client, baseURL, key string) []string {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(baseURL, "/")+"/models", nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return nil
	}
	defer resp.Body.Close()

	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.NewDecoder(resp.Body).Decode(&payload) != nil {
		return nil
	}
	var out []string
	for _, item := range payload.Data {
		if !isNonChatModel(item.ID) {
			out = append(out, item.ID)
		}
	}
	return out
}

func runCanaryOnOpenAI(client *http.Client, baseURL, key, model string) (int, int64) {
	score := 0
	var totalMs int64
	for _, tc := range canaryCases {
		body, _ := json.Marshal(map[string]any{
			"model":       model,
			"messages":    []map[string]string{{"role": "user", "content": tc.prompt}},
			"temperature": 0,
			"max_tokens":  64,
		})
		req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		start := time.Now()
		resp, err := client.Do(req)
		totalMs += time.Since(start).Milliseconds()
		if err != nil || resp.StatusCode != http.StatusOK {
			if resp != nil {
				_ = resp.Body.Close()
			}
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		var out struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if json.Unmarshal(raw, &out) == nil && len(out.Choices) > 0 {
			if evaluateCanaryResponse(tc.name, out.Choices[0].Message.Content) {
				score++
			}
		}
	}
	return score, totalMs / int64(len(canaryCases))
}
