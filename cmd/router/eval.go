package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

type goldenTask struct {
	kind, prompt string
	check        func(string) error
}

var goldenTasks = []goldenTask{
	{kind: "classify", prompt: `Classify this message as exactly one word: billing, technical, or other. Message: "I was charged twice for my subscription."`, check: func(s string) error {
		if !strings.Contains(strings.ToLower(s), "billing") {
			return errors.New("expected classification containing billing")
		}
		return nil
	}},
	{kind: "extract", prompt: `Extract the name and order_id from: "Mira's order 4815 arrived today." Return only a JSON object with string keys name and order_id.`, check: func(s string) error {
		var value map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &value); err != nil {
			return fmt.Errorf("expected JSON object: %w", err)
		}
		if !strings.EqualFold(fmt.Sprint(value["name"]), "Mira") || fmt.Sprint(value["order_id"]) != "4815" {
			return errors.New(`expected name "Mira" and order_id "4815"`)
		}
		return nil
	}},
	{kind: "summarize", prompt: `Summarize in one short sentence: "The parcel arrived two days late, but the contents were undamaged."`, check: func(s string) error {
		lower := strings.ToLower(s)
		if !strings.Contains(lower, "late") || !strings.Contains(lower, "undamaged") {
			return errors.New("expected summary mentioning late arrival and undamaged contents")
		}
		return nil
	}},
}

// runEvalWithDeps runs the fixed golden tasks against a router endpoint.
func runEvalWithDeps(args []string, client *http.Client, store *storage.Store, out io.Writer) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	baseURL := fs.String("url", "http://127.0.0.1:8787", "router base URL")
	model := fs.String("model", "router/free", "model alias to evaluate")
	cfgPath := fs.String("config", "router.config.yaml", "router config path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if client == nil {
		client = http.DefaultClient
	}
	if store == nil {
		cfg, err := config.Load(*cfgPath)
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}
		store, err = storage.Open(cfg.Telemetry.SQLitePath)
		if err != nil {
			return fmt.Errorf("open sqlite: %w", err)
		}
		defer store.Close()
	}
	url := trimSlash(*baseURL)
	started := time.Now().UTC().UnixMilli()
	fmt.Fprintln(out, "| Task | Passed | Latency |")
	fmt.Fprintln(out, "| --- | ---: | ---: |")
	var failures []string
	for _, task := range goldenTasks {
		taskStart := time.Now()
		answer, runErr := evalRequest(client, url, *model, task.prompt)
		latency := time.Since(taskStart).Milliseconds()
		if runErr == nil {
			runErr = task.check(answer)
		}
		run := storage.EvalRun{TsUTC: time.Now().UTC().UnixMilli(), Model: *model, TaskKind: task.kind, Passed: runErr == nil, LatencyMs: latency}
		if runErr != nil {
			run.ErrorMsg = runErr.Error()
			failures = append(failures, task.kind+": "+runErr.Error())
		}
		if err := store.InsertEvalRun(context.Background(), run); err != nil {
			return fmt.Errorf("persist %s eval run: %w", task.kind, err)
		}
		fmt.Fprintf(out, "| %s | %t | %dms |\n", task.kind, run.Passed, latency)
	}
	summaries, err := store.GetEvalSummary(context.Background(), started)
	if err != nil {
		return fmt.Errorf("query eval summary: %w", err)
	}
	fmt.Fprintln(out, "\n## Summary")
	fmt.Fprintln(out, "| Model | Runs | Passed | Pass rate | Avg latency |")
	fmt.Fprintln(out, "| --- | ---: | ---: | ---: | ---: |")
	for _, s := range summaries {
		fmt.Fprintf(out, "| %s | %d | %d | %.0f%% | %dms |\n", s.Model, s.Runs, s.Passed, s.PassRate*100, s.AvgLatencyMs)
	}
	if len(failures) > 0 {
		return fmt.Errorf("eval failures: %s", strings.Join(failures, "; "))
	}
	return nil
}

// RunEval runs the fixed golden tasks once for each requested model.
func RunEval(ctx context.Context, baseURL string, client *http.Client, store *storage.Store, models []string, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, model := range models {
		if err := runEvalWithDeps([]string{"--url", baseURL, "--model", model}, client, store, out); err != nil {
			return err
		}
	}
	return nil
}

func trimSlash(s string) string { return strings.TrimRight(s, "/") }

func evalRequest(client *http.Client, baseURL, model, prompt string) (string, error) {
	body, err := json.Marshal(map[string]any{"model": model, "temperature": 0, "stream": false, "messages": []map[string]string{{"role": "user", "content": prompt}}})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("router returned %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var decoded struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", fmt.Errorf("decode completion: %w", err)
	}
	if len(decoded.Choices) == 0 {
		return "", errors.New("completion has no choices")
	}
	return decoded.Choices[0].Message.Content, nil
}
