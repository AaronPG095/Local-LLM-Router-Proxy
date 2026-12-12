package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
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

// ReplayWorkloadVersion identifies the stable synthetic replay contract.
const ReplayWorkloadVersion = "v1"

// ReplayGateBaseline holds the ratchet limits for this workload version.
var ReplayGateBaseline = ReplayGateThresholds{MinPassRate: 1, MaxFallbackFrequency: 0, MaxP95TTFB: 2 * time.Second}

type ReplayGateThresholds struct {
	MinPassRate          float64
	MaxFallbackFrequency float64
	MaxP95TTFB           time.Duration
}

type ReplayGateResult struct {
	Version           string        `json:"version"`
	TotalCases        int           `json:"total_cases"`
	PassedCases       int           `json:"passed_cases"`
	PassRate          float64       `json:"pass_rate"`
	FallbackRequests  int           `json:"fallback_requests"`
	FallbackFrequency float64       `json:"fallback_frequency"`
	P95TTFB           time.Duration `json:"-"`
	P95TTFBMs         float64       `json:"p95_ttfb_ms"`
}

type replayCase struct {
	name, task, expected, prompt string
	maxTokens                    int
}

var replayWorkloads = []replayCase{
	{name: "classify-shipping", task: "classify", expected: "shipping", prompt: "My package tracking has not updated."},
	{name: "extract-invoice", task: "extract", expected: `{"invoice_id":"INV-1042","total":42.50}`, prompt: "Extract invoice_id=INV-1042 total=42.50"},
	{name: "summarize-build", task: "summarize", expected: "Build passed; 12 tests succeeded.", prompt: "Summarize: build passed and 12 tests succeeded."},
	{name: "draft-tests", task: "draft_tests", expected: "func TestAdd(t *testing.T)", prompt: "Write one bounded Go unit test for Add(a,b).", maxTokens: 128},
	{name: "boilerplate", task: "boilerplate", expected: "package main", prompt: "Create a minimal Go main package skeleton.", maxTokens: 128},
}

type replayGateOptions struct {
	thresholds    ReplayGateThresholds
	badQuality    bool
	failPrimary   bool
	upstreamDelay time.Duration
}

// RunReplayGate executes the versioned workload against an in-process proxy and mock upstream.
func RunReplayGate() (ReplayGateResult, error) {
	return runReplayGate(replayGateOptions{thresholds: ReplayGateBaseline})
}

func runReplayGate(opts replayGateOptions) (ReplayGateResult, error) {
	if opts.thresholds.MinPassRate == 0 && opts.thresholds.MaxP95TTFB == 0 {
		opts.thresholds = ReplayGateBaseline
	}
	tmp, err := os.MkdirTemp("", "llrp-replay-gate-")
	if err != nil {
		return ReplayGateResult{}, err
	}
	defer os.RemoveAll(tmp)
	store, err := storage.Open(filepath.Join(tmp, "replay.db"))
	if err != nil {
		return ReplayGateResult{}, err
	}
	defer store.Close()
	recorder, err := telemetry.NewRecorder(store, filepath.Join(tmp, "replay.jsonl"))
	if err != nil {
		return ReplayGateResult{}, err
	}

	makeUpstream := func(primary bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if opts.upstreamDelay > 0 {
				time.Sleep(opts.upstreamDelay)
			}
			if primary && opts.failPrimary {
				http.Error(w, "injected primary failure", http.StatusServiceUnavailable)
				return
			}
			var request struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			_ = json.NewDecoder(r.Body).Decode(&request)
			prompt := ""
			if len(request.Messages) > 0 {
				prompt = request.Messages[len(request.Messages)-1].Content
			}
			answer := ""
			for _, c := range replayWorkloads {
				if strings.Contains(prompt, c.prompt) {
					answer = c.expected
					break
				}
			}
			if opts.badQuality {
				answer = "incorrect result"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
		}))
	}
	primary := makeUpstream(true)
	defer primary.Close()
	backup := makeUpstream(false)
	defer backup.Close()
	cfg := &config.Config{
		Server: config.ServerConfig{ConnectTimeoutMs: 1000, FirstByteTimeoutMs: 5000, MaxFallbackAttempts: 2},
		Providers: map[string]config.ProviderConfig{
			"primary": {Type: "openai_compatible", BaseURL: primary.URL},
			"backup":  {Type: "openai_compatible", BaseURL: backup.URL},
		},
		Routing: config.RoutingConfig{DefaultTarget: "primary:replay-v1", Rules: []config.RoutingRule{{Name: "replay-fallback", Match: config.MatchRule{Headers: map[string][]string{"X-Router-Task": {"classify", "extract", "summarize", "draft_tests", "boilerplate"}}}, Target: "primary:replay-v1", FallbackChain: []string{"backup:replay-v1"}}}},
		Budgets: config.BudgetsConfig{Session: config.BudgetScopeConfig{MaxTokens: 100000, HardAction: "block"}, ProjectDaily: config.BudgetScopeConfig{MaxTokens: 100000, HardAction: "block"}},
	}
	proxyServer := httptest.NewServer(proxy.NewServer(cfg, store, recorder, budget.NewGuard(store, cfg.Budgets)).Handler())
	defer proxyServer.Close()
	client := &http.Client{Timeout: 10 * time.Second}
	result := ReplayGateResult{Version: ReplayWorkloadVersion, TotalCases: len(replayWorkloads)}
	ttfb := make([]time.Duration, 0, len(replayWorkloads))
	for _, c := range replayWorkloads {
		maxTokens := c.maxTokens
		if maxTokens == 0 {
			maxTokens = 64
		}
		body, _ := json.Marshal(map[string]any{"model": "replay-v1", "temperature": 0, "max_tokens": maxTokens, "messages": []any{map[string]string{"role": "user", "content": c.prompt}}})
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, proxyServer.URL+"/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Router-Task", c.task)
		req.Header.Set("X-Router-Privacy", "local")
		start := time.Now()
		resp, callErr := client.Do(req)
		elapsed := time.Since(start)
		ttfb = append(ttfb, elapsed)
		if callErr == nil {
			if resp.Header.Get("X-Router-Provider") == "backup" {
				result.FallbackRequests++
			}
			var decoded struct {
				Choices []struct {
					Message struct {
						Content string `json:"content"`
					} `json:"message"`
				} `json:"choices"`
			}
			decodeErr := json.NewDecoder(resp.Body).Decode(&decoded)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK && decodeErr == nil && len(decoded.Choices) > 0 && strings.Contains(decoded.Choices[0].Message.Content, c.expected) {
				result.PassedCases++
			}
		}
	}
	if result.TotalCases > 0 {
		result.PassRate = float64(result.PassedCases) / float64(result.TotalCases)
		result.FallbackFrequency = float64(result.FallbackRequests) / float64(result.TotalCases)
	}
	sort.Slice(ttfb, func(i, j int) bool { return ttfb[i] < ttfb[j] })
	if len(ttfb) > 0 {
		result.P95TTFB = ttfb[max(0, int(math.Ceil(0.95*float64(len(ttfb))))-1)]
		result.P95TTFBMs = float64(result.P95TTFB) / float64(time.Millisecond)
	}
	var failures []string
	if result.PassRate < opts.thresholds.MinPassRate {
		failures = append(failures, fmt.Sprintf("pass rate %.0f%% < %.0f%%", result.PassRate*100, opts.thresholds.MinPassRate*100))
	}
	if result.FallbackFrequency > opts.thresholds.MaxFallbackFrequency {
		failures = append(failures, fmt.Sprintf("fallback frequency %.0f%% > %.0f%%", result.FallbackFrequency*100, opts.thresholds.MaxFallbackFrequency*100))
	}
	if result.P95TTFB > opts.thresholds.MaxP95TTFB {
		failures = append(failures, fmt.Sprintf("p95 TTFB %s > %s", result.P95TTFB, opts.thresholds.MaxP95TTFB))
	}
	if len(failures) > 0 {
		return result, fmt.Errorf("replay gate failed: %s", strings.Join(failures, "; "))
	}
	return result, nil
}

func runReplayGateCLI() {
	result, err := RunReplayGate()
	encoded, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(encoded))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
