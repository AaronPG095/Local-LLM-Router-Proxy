package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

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
