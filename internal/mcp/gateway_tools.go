package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

func gatewayToolDefinitions() []map[string]any {
	return []map[string]any{
		{"name": "draft_and_verify", "description": "Draft code or tests with the local LLM router, optionally run a bounded verification command, and report whether escalation is needed.", "inputSchema": map[string]any{
			"type": "object", "properties": map[string]any{
				"task":   map[string]any{"type": "string", "default": "draft_tests"},
				"prompt": map[string]any{"type": "string"}, "system": map[string]any{"type": "string"},
				"privacy":    map[string]any{"type": "string", "enum": []string{"default", "local", "non_sensitive"}, "default": "non_sensitive"},
				"verify_cmd": map[string]any{"type": "string", "description": "Optional verification command; limited to 15 seconds."},
			}, "required": []string{"prompt"},
		}},
		{"name": "ceremony", "description": "Draft a commit message, pull request summary, changelog, or release notes from supplied context.", "inputSchema": map[string]any{
			"type": "object", "properties": map[string]any{
				"action":  map[string]any{"type": "string", "enum": []string{"commit_msg", "pr_summary", "changelog", "release_notes"}},
				"context": map[string]any{"type": "string"},
				"privacy": map[string]any{"type": "string", "enum": []string{"default", "local", "non_sensitive"}, "default": "non_sensitive"},
			}, "required": []string{"action", "context"},
		}},
	}
}

func (s *Server) callDraftAndVerify(ctx context.Context, raw json.RawMessage) map[string]any {
	var args struct {
		Task      string `json:"task"`
		Prompt    string `json:"prompt"`
		System    string `json:"system"`
		Privacy   string `json:"privacy"`
		VerifyCmd string `json:"verify_cmd"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Prompt) == "" {
		return mcpError("draft_and_verify requires a non-empty 'prompt'")
	}
	if args.Task == "" {
		args.Task = "draft_tests"
	}
	if args.Privacy == "" {
		args.Privacy = "non_sensitive"
	}
	if !validGatewayPrivacy(args.Privacy) {
		return mcpError("privacy must be default, local, or non_sensitive")
	}
	content, err := s.gatewayCompletion(ctx, args.Task, args.Privacy, args.System, args.Prompt)
	if err != nil {
		return mcpError(err.Error())
	}
	result := map[string]any{"draft": content}
	if args.VerifyCmd != "" {
		out, draftPath, verifyErr := s.runVerificationWithDraft(ctx, args.VerifyCmd, content)
		if draftPath != "" {
			result["draft_file"] = draftPath
		}
		result["verified"] = verifyErr == nil
		result["escalated"] = verifyErr != nil
		if verifyErr != nil {
			result["verify_output"] = strings.TrimSpace(out + "\n" + verifyErr.Error())
		}
	}
	return mcpText(withSavings(formatGatewayResult(result), s.fetchSavingsSummary(ctx)))
}

func (s *Server) callCeremony(ctx context.Context, raw json.RawMessage) map[string]any {
	var args struct {
		Action  string `json:"action"`
		Context string `json:"context"`
		Privacy string `json:"privacy"`
	}
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Action) == "" || strings.TrimSpace(args.Context) == "" {
		return mcpError("ceremony requires non-empty 'action' and 'context'")
	}
	system := map[string]string{
		"commit_msg":    "Write one concise conventional commit message for the supplied changes. Return only the message.",
		"pr_summary":    "Write a concise pull request summary with key changes and verification. Return only the summary.",
		"changelog":     "Write concise user-facing changelog entries for the supplied changes. Return only the entries.",
		"release_notes": "Write concise release notes from the supplied changes. Return only the notes.",
	}[args.Action]
	if system == "" {
		return mcpError("action must be commit_msg, pr_summary, changelog, or release_notes")
	}
	if args.Privacy == "" {
		args.Privacy = "non_sensitive"
	}
	if !validGatewayPrivacy(args.Privacy) {
		return mcpError("privacy must be default, local, or non_sensitive")
	}
	task := "pr_summary"
	if args.Action == "commit_msg" {
		task = "commit_msg"
	}
	content, err := s.gatewayCompletion(ctx, task, args.Privacy, system, args.Context)
	if err != nil {
		return mcpError(err.Error())
	}
	return mcpText(withSavings(content, s.fetchSavingsSummary(ctx)))
}

func (s *Server) gatewayCompletion(ctx context.Context, task, privacy, system, prompt string) (string, error) {
	messages := []map[string]string{}
	if system != "" {
		messages = append(messages, map[string]string{"role": "system", "content": system})
	}
	messages = append(messages, map[string]string{"role": "user", "content": prompt})
	body, _ := json.Marshal(map[string]any{"model": "router/free", "messages": messages, "stream": false})
	headers := map[string]string{"X-Router-Task": task}
	if privacy == "local" {
		headers["X-Router-Privacy"] = "local"
	} else if privacy == "non_sensitive" {
		headers["X-Router-Privacy"] = "non-sensitive"
	}
	resp, raw, err := s.postJSONWithAutoStart(ctx, s.routerURL+"/v1/chat/completions", headers, body)
	if err != nil {
		return "", fmt.Errorf("router proxy request failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("proxy returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var data struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &data); err != nil || len(data.Choices) == 0 {
		return "", fmt.Errorf("unexpected proxy response JSON: %s", raw)
	}
	return data.Choices[0].Message.Content, nil
}

func (s *Server) postJSONWithAutoStart(ctx context.Context, url string, headers map[string]string, body []byte) (*http.Response, []byte, error) {
	resp, raw, err := s.postJSON(ctx, url, headers, body)
	if err == nil {
		return resp, raw, nil
	}
	if startErr := s.EnsureProxyRunning(ctx); startErr != nil {
		return nil, nil, err
	}
	return s.postJSON(ctx, url, headers, body)
}

func (s *Server) postJSON(ctx context.Context, url string, headers map[string]string, body []byte) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(body)))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return resp, raw, err
}

func (s *Server) fetchSavingsSummary(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.routerURL+"/metrics/summary", nil)
	if err != nil {
		return ""
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var metrics struct {
		ZeroCostTokens    float64 `json:"zero_cost_tokens"`
		SavedTokens       float64 `json:"saved_tokens"`
		SavedCostUSD      float64 `json:"saved_cost_usd"`
		ZeroCostTokensPct float64 `json:"zero_cost_tokens_pct"`
		FreeTokens        float64 `json:"free_tokens"`
		FrontierSaved     float64 `json:"frontier_tokens_saved"`
		EstimatedUSD      float64 `json:"estimated_savings_usd"`
		FreeSharePct      float64 `json:"free_share_pct"`
	}
	if json.NewDecoder(resp.Body).Decode(&metrics) != nil {
		return ""
	}
	free, saved, usd, share := metrics.ZeroCostTokens, metrics.SavedTokens, metrics.SavedCostUSD, metrics.ZeroCostTokensPct
	if free == 0 {
		free = metrics.FreeTokens
	}
	if saved == 0 {
		saved = metrics.FrontierSaved
	}
	if usd == 0 {
		usd = metrics.EstimatedUSD
	}
	if share == 0 {
		share = metrics.FreeSharePct
	}
	return fmt.Sprintf("[savings: free_tokens=%v frontier_saved=%v est_usd=$%.4f free_share=%.1f%%]", free, saved, usd, share)
}

func (s *Server) runVerificationWithDraft(ctx context.Context, command, draft string) (string, string, error) {
	args := strings.Fields(command)
	if err := validateVerifyCommand(args); err != nil {
		return "", "", err
	}
	file, err := os.CreateTemp("", "llrp-draft-*.txt")
	if err != nil {
		return "", "", fmt.Errorf("create draft file: %w", err)
	}
	draftPath := file.Name()
	defer os.Remove(draftPath)
	if _, err := file.WriteString(draft); err != nil {
		_ = file.Close()
		return "", draftPath, fmt.Errorf("write draft file: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", draftPath, fmt.Errorf("close draft file: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if s.verifyFn != nil {
		out, err := s.verifyFn(ctx, command)
		return out, draftPath, err
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "LLRP_DRAFT_FILE="+draftPath)
	cmd.WaitDelay = 500 * time.Millisecond
	out, err := cmd.CombinedOutput()
	return string(out), draftPath, err
}

func validateVerifyCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("verification command is empty or disallowed")
	}
	for _, arg := range args {
		if strings.ContainsAny(arg, ";&|><`$") {
			return fmt.Errorf("verification command contains shell metacharacters")
		}
		flagName, _, _ := strings.Cut(arg, "=")
		switch flagName {
		case "-e", "--eval", "-c", "--exec", "-exec", "-toolexec", "--toolexec", "--script-shell", "-script-shell", "-vettool", "--vettool", "--override-ini":
			return fmt.Errorf("verification command contains a disallowed execution flag")
		}
	}
	switch args[0] {
	case "go":
		if len(args) < 2 || (args[1] != "test" && args[1] != "vet" && args[1] != "build") {
			return fmt.Errorf("go verification must use test, vet, or build")
		}
	case "npm":
		if len(args) < 2 || args[1] != "test" {
			return fmt.Errorf("npm verification must use test")
		}
	case "pytest", "echo", "true", "false":
	case "cargo":
		if len(args) < 2 || (args[1] != "test" && args[1] != "check") {
			return fmt.Errorf("cargo verification must use test or check")
		}
	default:
		return fmt.Errorf("verification command executable is disallowed")
	}
	return nil
}

func validGatewayPrivacy(value string) bool {
	return value == "default" || value == "local" || value == "non_sensitive"
}
func number(value any) float64 {
	if n, ok := value.(float64); ok {
		return n
	}
	return 0
}
func formatGatewayResult(value any) string { raw, _ := json.Marshal(value); return string(raw) }
func withSavings(value, footer string) string {
	if footer == "" {
		return value
	}
	return value + "\n" + footer
}
