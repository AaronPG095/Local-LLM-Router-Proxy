package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/proxy"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

type workloadItem struct {
	name    string
	path    string
	headers map[string]string
	body    string
}

type benchReport struct {
	TotalRequests          int     `json:"total_requests"`
	DirectFrontierTokens   int64   `json:"direct_frontier_tokens"`
	ProxiedFrontierTokens  int64   `json:"proxied_frontier_tokens"`
	FrontierTokensSavedPct float64 `json:"frontier_tokens_saved_pct"`
	DirectCostUSD          float64 `json:"direct_cost_usd"`
	ProxiedCostUSD         float64 `json:"proxied_cost_usd"`
	CostSavedPct           float64 `json:"cost_saved_pct"`
	CacheHitRatePct        float64 `json:"cache_hit_rate_pct"`
	P50OverheadMs          int64   `json:"p50_overhead_ms"`
	P95OverheadMs          int64   `json:"p95_overhead_ms"`
}

func boolPtr(b bool) *bool { return &b }

func main() {
	live := flag.Bool("live", false, "run synthetic benchmark against a live proxy")
	liveURL := flag.String("url", "http://127.0.0.1:8787", "base URL for -live benchmark")
	probe := flag.Bool("probe-providers", false, "probe each configured free provider individually")
	discover := flag.Bool("discover", false, "discover live chat models and run 3-prompt quality canary")
	apply := flag.Bool("apply", false, "trigger /admin/reload and verify -replay-gate after -discover")
	proxyURL := flag.String("proxy-url", "http://127.0.0.1:8787", "proxy base URL for -apply")
	replayGate := flag.Bool("replay-gate", false, "run deterministic versioned synthetic replay ratchet gate")
	cfgPath := flag.String("config", "router.config.yaml", "config file path for -probe-providers/-discover")
	flag.Parse()
	if *replayGate {
		runReplayGateCLI()
		return
	}
	if *discover {
		runDiscover(*cfgPath)
		if *apply {
			if err := RunStewardApply(context.Background(), nil, *proxyURL); err != nil {
				fmt.Fprintf(os.Stderr, "steward apply failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("steward apply: /admin/reload + replay-gate PASSED")
		}
		return
	}
	if *probe {
		runProviderProbe(*cfgPath)
		return
	}
	if *live {
		runLiveBench(*liveURL)
		return
	}
	// Deterministic mock upstreams with realistic simulated TTFB.
	geminiMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(80 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates":[{"content":{"parts":[{"text":"frontier-gemini-response"}]}}],
			"usageMetadata":{"promptTokenCount":1200,"candidatesTokenCount":300}
		}`))
	}))
	defer geminiMock.Close()

	openaiMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(80 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"content":"frontier-openai-response"}}],
			"usage":{"prompt_tokens":1000,"completion_tokens":250}
		}`))
	}))
	defer openaiMock.Close()

	ollamaMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/embeddings" {
			var req struct {
				Input string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			vec := []float32{0.0, 1.0, 0.0}
			if strings.Contains(strings.ToLower(req.Input), "summarize") {
				vec = []float32{0.99, 0.14, 0.0}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"embedding": vec}},
			})
			return
		}
		time.Sleep(15 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"content":"local-ollama-response"}}],
			"usage":{"prompt_tokens":600,"completion_tokens":120}
		}`))
	}))
	defer ollamaMock.Close()

	tmpDir, err := os.MkdirTemp("", "llrp-bench-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmpDir)

	store, err := storage.Open(filepath.Join(tmpDir, "bench.db"))
	if err != nil {
		panic(err)
	}
	defer store.Close()

	rec, err := telemetry.NewRecorder(store, filepath.Join(tmpDir, "bench.jsonl"))
	if err != nil {
		panic(err)
	}

	cfg := &config.Config{
		Server: config.ServerConfig{ConnectTimeoutMs: 2000, FirstByteTimeoutMs: 5000},
		Providers: map[string]config.ProviderConfig{
			"gemini": {
				Type:    "gemini",
				BaseURL: geminiMock.URL,
				PricingPer1M: map[string]config.ModelPricing{
					"gemini-2.5-pro":   {Input: 1.25, Output: 10.00},
					"gemini-2.5-flash": {Input: 0.15, Output: 0.60},
				},
			},
			"openai": {
				Type:    "openai",
				BaseURL: openaiMock.URL + "/v1",
				PricingPer1M: map[string]config.ModelPricing{
					"gpt-4o": {Input: 2.50, Output: 10.00},
				},
			},
			"ollama": {
				Type:    "openai_compatible",
				BaseURL: ollamaMock.URL + "/v1",
			},
		},
		Routing: config.RoutingConfig{
			NeverDowngrade: config.NeverDowngradeConfig{
				Headers:                    map[string]string{"X-Router-Tier": "frontier"},
				WhenReasoningParamsPresent: true,
			},
			Rules: []config.RoutingRule{
				{
					Name: "mechanical-offload",
					Match: config.MatchRule{
						Headers:  map[string][]string{"X-Router-Task": {"commit_msg", "log_trim", "summarize"}},
						HasTools: boolPtr(false),
					},
					Target:        "ollama:qwen2.5-coder:7b",
					SemanticCache: true,
				},
			},
		},
		Cache: config.CacheConfig{
			L1Exact: config.L1CacheConfig{
				Enabled:              true,
				TTLSeconds:           3600,
				MaxEntries:           1000,
				RequireDeterministic: true,
			},
			L2Semantic: config.L2CacheConfig{
				Enabled:             false,
				EmbeddingProvider:   "ollama:nomic-embed-text",
				SimilarityThreshold: 0.94,
				TTLSeconds:          3600,
				MaxCandidates:       100,
			},
		},
		Budgets: config.BudgetsConfig{
			Session:      config.BudgetScopeConfig{MaxTokens: 10000000, SoftWarnPct: 0.8, HardAction: "block"},
			ProjectDaily: config.BudgetScopeConfig{MaxTokens: 10000000, SoftWarnPct: 0.8, HardAction: "block"},
		},
	}

	srv := proxy.NewServer(cfg, store, rec, budget.NewGuard(store, cfg.Budgets))
	proxyTS := httptest.NewServer(srv.Handler())
	defer proxyTS.Close()

	workload := buildWorkload()

	// 1. Direct baseline (all 20 requests hit frontier directly)
	var directTokens int64
	var directCost float64
	for _, item := range workload {
		if strings.HasPrefix(item.path, "/v1beta/models/") {
			directTokens += 1500
			p, _ := cfg.LookupPricing("gemini", "gemini-2.5-pro")
			directCost += telemetry.CalculateCost(p, 1200, 300, 0)
		} else {
			directTokens += 1250
			p, _ := cfg.LookupPricing("openai", "gpt-4o")
			directCost += telemetry.CalculateCost(p, 1000, 250, 0)
		}
	}

	// 2. Proxied workload (Routed + L1 Exact + Opt-in L2 Semantic Cache)
	client := &http.Client{Timeout: 5 * time.Second}
	for _, item := range workload {
		req, _ := http.NewRequest(http.MethodPost, proxyTS.URL+item.path, bytes.NewBufferString(item.body))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range item.headers {
			req.Header.Set(k, v)
		}
		resp, err := client.Do(req)
		if err != nil {
			panic(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}

	sum, err := store.GetMetricsSummary(context.Background(), 0)
	if err != nil {
		panic(err)
	}

	// Query frontier tokens & pass-through overhead from requests_log
	var proxiedFrontierTokens int64
	_ = store.DB().QueryRow(`
		SELECT COALESCE(SUM(prompt_tokens + completion_tokens), 0)
		FROM requests_log
		WHERE routed_provider IN ('gemini', 'openai') AND cache_status = 'miss'
	`).Scan(&proxiedFrontierTokens)

	rows, err := store.DB().Query(`SELECT proxy_overhead_ms FROM requests_log WHERE cache_status = 'miss'`)
	if err != nil {
		panic(err)
	}
	var overheads []int64
	for rows.Next() {
		var o int64
		_ = rows.Scan(&o)
		overheads = append(overheads, o)
	}
	rows.Close()
	sort.Slice(overheads, func(i, j int) bool { return overheads[i] < overheads[j] })

	rep := benchReport{
		TotalRequests:          len(workload),
		DirectFrontierTokens:   directTokens,
		ProxiedFrontierTokens:  proxiedFrontierTokens,
		FrontierTokensSavedPct: pctSaved(float64(directTokens), float64(proxiedFrontierTokens)),
		DirectCostUSD:          directCost,
		ProxiedCostUSD:         sum.EstimatedCostUSD,
		CostSavedPct:           pctSaved(directCost, sum.EstimatedCostUSD),
		CacheHitRatePct:        sum.CacheHitRate * 100.0,
		P50OverheadMs:          pct(overheads, 0.50),
		P95OverheadMs:          pct(overheads, 0.95),
	}

	fmt.Println("# Local LLM Router Proxy — Benchmark & Proof Report")
	fmt.Println()
	fmt.Println("| Metric | Direct | Proxied (Routed + Cached) | Savings / Result |")
	fmt.Println("| :--- | ---: | ---: | ---: |")
	fmt.Printf("| Total Requests | %d | %d | — |\n", rep.TotalRequests, rep.TotalRequests)
	fmt.Printf("| Frontier Tokens | %d | %d | **%.1f%% saved** |\n", rep.DirectFrontierTokens, rep.ProxiedFrontierTokens, rep.FrontierTokensSavedPct)
	fmt.Printf("| Estimated Cost (USD) | $%.5f | $%.5f | **%.1f%% saved** |\n", rep.DirectCostUSD, rep.ProxiedCostUSD, rep.CostSavedPct)
	fmt.Printf("| Cache Hit Rate | 0.0%% | %.1f%% | %d hits |\n", rep.CacheHitRatePct, sum.CacheHits)
	fmt.Printf("| Pass-Through Overhead (p50 / p95) | — | %dms / %dms | <5ms target |\n", rep.P50OverheadMs, rep.P95OverheadMs)
	fmt.Println()
	fmt.Println("```json")
	enc, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Println(string(enc))
	fmt.Println("```")
}

func buildWorkload() []workloadItem {
	var items []workloadItem
	// 4 frontier reasoning requests (never downgraded)
	for i := 0; i < 4; i++ {
		items = append(items, workloadItem{
			name:    fmt.Sprintf("frontier-%d", i),
			path:    "/v1beta/models/gemini-2.5-pro:generateContent",
			headers: map[string]string{"X-Router-Tier": "frontier"},
			body:    fmt.Sprintf(`{"generationConfig":{"thinkingConfig":{"thinkingBudget":1024}},"contents":[{"parts":[{"text":"design architecture %d"}]}]}`, i),
		})
	}
	// 6 repeated deterministic tool/status checks (1 miss + 5 L1 exact hits)
	for i := 0; i < 6; i++ {
		items = append(items, workloadItem{
			name: fmt.Sprintf("deterministic-%d", i),
			path: "/v1/chat/completions",
			body: `{"model":"gpt-4o","temperature":0,"messages":[{"role":"user","content":"check lint rule R001"}]}`,
		})
	}
	// 6 mechanical commit_msg offloads (routed to local Ollama)
	for i := 0; i < 6; i++ {
		items = append(items, workloadItem{
			name:    fmt.Sprintf("commit-%d", i),
			path:    "/v1beta/models/gemini-2.5-pro:generateContent",
			headers: map[string]string{"X-Router-Task": "commit_msg"},
			body:    fmt.Sprintf(`{"contents":[{"parts":[{"text":"diff file %d"}]}]}`, i),
		})
	}
	// 4 semantically similar summarization tasks (opt-in L2 semantic cache: 1 miss + 3 L2 hits)
	for i := 0; i < 4; i++ {
		items = append(items, workloadItem{
			name:    fmt.Sprintf("summary-%d", i),
			path:    "/v1/chat/completions",
			headers: map[string]string{"X-Router-Task": "summarize"},
			body:    fmt.Sprintf(`{"model":"gpt-4o","temperature":0.4,"messages":[{"role":"user","content":"summarize build log variant %d"}]}`, i),
		})
	}
	return items
}

func pctSaved(baseline, actual float64) float64 {
	if baseline <= 0 {
		return 0
	}
	return ((baseline - actual) / baseline) * 100.0
}

func pct(vals []int64, p float64) int64 {
	if len(vals) == 0 {
		return 0
	}
	idx := int(float64(len(vals)-1) * p)
	return vals[idx]
}

func runLiveBench(baseURL string) {
	baseURL = strings.TrimRight(baseURL, "/")
	cases := []struct {
		name    string
		headers map[string]string
		body    string
		expect  string
	}{
		{
			name:    "classify-shipping",
			headers: map[string]string{"X-Router-Task": "classify", "X-Router-Privacy": "non-sensitive", "X-Router-Classify-Labels": `["shipping","billing","account"]`},
			body:    `{"model":"router/local","messages":[{"role":"user","content":"My package tracking number has not updated since Tuesday."}]}`,
			expect:  "shipping",
		},
		{
			name:    "classify-billing",
			headers: map[string]string{"X-Router-Task": "classify", "X-Router-Privacy": "non-sensitive", "X-Router-Classify-Labels": `["shipping","billing","account"]`},
			body:    `{"model":"router/local","messages":[{"role":"user","content":"I was charged twice on my monthly invoice."}]}`,
			expect:  "billing",
		},
		{
			name:    "classify-account",
			headers: map[string]string{"X-Router-Task": "classify", "X-Router-Privacy": "non-sensitive", "X-Router-Classify-Labels": `["shipping","billing","account"]`},
			body:    `{"model":"router/local","messages":[{"role":"user","content":"How do I reset my two-factor authentication?"}]}`,
			expect:  "account",
		},
		{
			name:    "summarize-non-sensitive",
			headers: map[string]string{"X-Router-Task": "summarize", "X-Router-Privacy": "non-sensitive"},
			body:    `{"model":"router/local","messages":[{"role":"user","content":"The router checks provider cooldowns, enforces zero-charge receipts, and falls back to local Ollama."}]}`,
		},
	}

	client := &http.Client{Timeout: 30 * time.Second}
	fmt.Println("# Local LLM Router Proxy — Live Synthetic Benchmark")
	fmt.Println()
	fmt.Println("| Case | Status | Provider | Model | Cache | Producer | Skip Reasons | Latency |")
	fmt.Println("| :--- | ---: | :--- | :--- | :--- | :--- | :--- | ---: |")
	for _, tc := range cases {
		req, _ := http.NewRequest(http.MethodPost, baseURL+"/v1/chat/completions", bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range tc.headers {
			req.Header.Set(k, v)
		}
		sw := time.Now()
		resp, err := client.Do(req)
		lat := time.Since(sw).Milliseconds()
		if err != nil {
			fmt.Printf("| %s | ERR | - | - | - | - | %v | %dms |\n", tc.name, err, lat)
			continue
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		fmt.Printf("| %s | %d | %s | %s | %s | %s | %s | %dms |\n",
			tc.name, resp.StatusCode,
			resp.Header.Get("X-Router-Provider"),
			resp.Header.Get("X-Router-Model"),
			resp.Header.Get("X-Router-Cache"),
			resp.Header.Get("X-Router-Cache-Producer"),
			resp.Header.Get("X-Router-Skip-Reasons"),
			lat,
		)
	}
}

func runProviderProbe(configPath string) {
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config %s: %v\n", configPath, err)
		os.Exit(1)
	}
	_ = cfg.LoadCredentials(os.Getenv("LLM_ROUTER_CREDENTIAL_STORE"))

	fmt.Println("# Local LLM Router Proxy — Multi-Provider Free Probe")
	fmt.Println()
	fmt.Println("| Provider | Model | Status | Latency | Detail |")
	fmt.Println("| :--- | :--- | ---: | ---: | :--- |")

	client := &http.Client{Timeout: 12 * time.Second}
	probeOpenAI := func(name, baseURL, key, model string) {
		if key == "" {
			fmt.Printf("| %s | %s | - | 0ms | missing key |\n", name, model)
			return
		}
		payload, _ := json.Marshal(map[string]any{
			"model":       model,
			"messages":    []map[string]string{{"role": "user", "content": "Reply with only the word OK."}},
			"temperature": 0,
			"max_tokens":  16,
		})
		req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		start := time.Now()
		resp, err := client.Do(req)
		lat := time.Since(start).Milliseconds()
		if err != nil {
			fmt.Printf("| %s | %s | ERR | %dms | %s |\n", name, model, lat, err.Error())
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		detail := "ok"
		if resp.StatusCode != http.StatusOK {
			detail = strings.ReplaceAll(strings.TrimSpace(string(body)), "|", "/")
			detail = strings.ReplaceAll(detail, "\n", " ")
		}
		fmt.Printf("| %s | %s | %d | %dms | %s |\n", name, model, resp.StatusCode, lat, detail)
	}

	for _, p := range cfg.FreeCloud.AttestedProviders {
		model := ""
		if len(p.Models) > 0 {
			model = p.Models[0]
		}
		probeOpenAI(p.Name, p.BaseURL, cfg.ResolveProviderKey(p.APIKeyEnv), model)
	}

	if cfg.FreeCloud.GeminiNoBillingAttested {
		model := "gemini-3.1-flash-lite"
		if len(cfg.FreeCloud.GeminiModels) > 0 {
			model = cfg.FreeCloud.GeminiModels[0]
		}
		key := cfg.ResolveGeminiFreeKey()
		if key == "" {
			fmt.Printf("| gemini | %s | - | 0ms | missing key |\n", model)
		} else {
			payload, _ := json.Marshal(map[string]any{
				"contents":         []any{map[string]any{"role": "user", "parts": []map[string]string{{"text": "Reply with only the word OK."}}}},
				"generationConfig": map[string]any{"temperature": 0, "maxOutputTokens": 16},
			})
			req, _ := http.NewRequest(http.MethodPost, "https://generativelanguage.googleapis.com/v1beta/models/"+model+":generateContent", bytes.NewReader(payload))
			req.Header.Set("x-goog-api-key", key)
			req.Header.Set("Content-Type", "application/json")
			start := time.Now()
			resp, err := client.Do(req)
			lat := time.Since(start).Milliseconds()
			if err != nil {
				fmt.Printf("| gemini | %s | ERR | %dms | %s |\n", model, lat, err.Error())
			} else {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
				_ = resp.Body.Close()
				detail := "ok"
				if resp.StatusCode != http.StatusOK {
					detail = strings.ReplaceAll(strings.TrimSpace(string(body)), "|", "/")
					detail = strings.ReplaceAll(detail, "\n", " ")
				}
				fmt.Printf("| gemini | %s | %d | %dms | %s |\n", model, resp.StatusCode, lat, detail)
			}
		}
	}

	if models := cfg.FreeCloud.ClassifyModels(); len(models) > 0 {
		probeOpenAI("openrouter", "https://openrouter.ai/api/v1", cfg.ResolveOpenRouterKey(), models[0])
	}

	if ol, ok := cfg.Providers["ollama"]; ok && ol.BaseURL != "" {
		start := time.Now()
		resp, err := client.Get(strings.TrimRight(ol.BaseURL, "/") + "/models")
		lat := time.Since(start).Milliseconds()
		if err != nil {
			fmt.Printf("| ollama | local | ERR | %dms | %s |\n", lat, err.Error())
		} else {
			_ = resp.Body.Close()
			fmt.Printf("| ollama | local | %d | %dms | ok |\n", resp.StatusCode, lat)
		}
	}
}
