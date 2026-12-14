package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// RunCeremony asks the router's free model to produce a short workflow artifact.
func RunCeremony(ctx context.Context, baseURL string, client *http.Client, task string, input string, out io.Writer) error {
	switch task {
	case "commit_msg", "pr_summary", "review_summary", "classify":
	default:
		return fmt.Errorf("unsupported ceremony task %q", task)
	}
	if client == nil {
		client = http.DefaultClient
	}
	if out == nil {
		return fmt.Errorf("ceremony output writer is nil")
	}
	body, err := json.Marshal(map[string]any{
		"model": "router/free",
		"messages": []map[string]string{
			{"role": "system", "content": "Produce a concise, accurate artifact for the requested developer workflow task. Return only the artifact, with no preamble."},
			{"role": "user", "content": input},
		},
	})
	if err != nil {
		return fmt.Errorf("encode ceremony request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create ceremony request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Router-Task", task)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send ceremony request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("router returned %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var decoded struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return fmt.Errorf("decode ceremony completion: %w", err)
	}
	if len(decoded.Choices) == 0 {
		return fmt.Errorf("ceremony completion has no choices")
	}
	_, err = io.WriteString(out, decoded.Choices[0].Message.Content)
	return err
}
