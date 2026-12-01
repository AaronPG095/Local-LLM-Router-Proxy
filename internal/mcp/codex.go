package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultCodexTimeoutSeconds = 120
	minCodexTimeoutSeconds     = 10
	maxCodexTimeoutSeconds     = 300
	maxCodexOutputBytes        = 64 * 1024
)

type codexExecRequest struct {
	Prompt  string
	Workdir string
	Sandbox string
	Timeout time.Duration
}

type codexExecResult struct {
	Output   string
	Duration time.Duration
}

// sanitizedCodexEnv strips OPENAI_BASE_URL (case-insensitive) so codex exec
// talks directly to OpenAI's ChatGPT backend instead of the local proxy.
func sanitizedCodexEnv(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		key, _, found := strings.Cut(kv, "=")
		if found && strings.EqualFold(key, "OPENAI_BASE_URL") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func (s *Server) callCodexExec(ctx context.Context, rawArgs json.RawMessage) map[string]any {
	var args struct {
		Prompt         string `json:"prompt"`
		Workdir        string `json:"workdir"`
		Sandbox        string `json:"sandbox"`
		TimeoutSeconds *int   `json:"timeout_seconds"`
	}
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return mcpError("invalid arguments for codex_exec: " + err.Error())
	}

	prompt := strings.TrimSpace(args.Prompt)
	if prompt == "" {
		return mcpError("codex_exec requires a non-empty 'prompt'")
	}

	sandbox := strings.TrimSpace(args.Sandbox)
	if sandbox == "" {
		sandbox = "read-only"
	}
	if sandbox != "read-only" && sandbox != "workspace-write" {
		return mcpError(fmt.Sprintf("unsupported sandbox %q: must be 'read-only' or 'workspace-write'", sandbox))
	}

	workdir := strings.TrimSpace(args.Workdir)
	if workdir != "" {
		info, err := os.Stat(workdir)
		if err != nil {
			return mcpError(fmt.Sprintf("invalid workdir %q: %v", workdir, err))
		}
		if !info.IsDir() {
			return mcpError(fmt.Sprintf("invalid workdir %q: not a directory", workdir))
		}
	}

	timeoutSec := defaultCodexTimeoutSeconds
	if args.TimeoutSeconds != nil {
		timeoutSec = *args.TimeoutSeconds
		if timeoutSec < minCodexTimeoutSeconds {
			timeoutSec = minCodexTimeoutSeconds
		} else if timeoutSec > maxCodexTimeoutSeconds {
			timeoutSec = maxCodexTimeoutSeconds
		}
	}

	req := codexExecRequest{
		Prompt:  prompt,
		Workdir: workdir,
		Sandbox: sandbox,
		Timeout: time.Duration(timeoutSec) * time.Second,
	}

	runner := s.runCodexFn
	if runner == nil {
		runner = defaultRunCodex
	}

	runCtx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()

	res, err := runner(runCtx, req)
	if err != nil {
		return mcpError(err.Error())
	}

	return mcpText(fmt.Sprintf("[tool=codex_exec, sandbox=%s, duration_ms=%d]\n%s", req.Sandbox, res.Duration.Milliseconds(), res.Output))
}

func defaultRunCodex(ctx context.Context, req codexExecRequest) (codexExecResult, error) {
	codexPath, err := exec.LookPath("codex")
	if err != nil {
		return codexExecResult{}, fmt.Errorf("codex CLI not found in PATH: install @openai/codex (%w)", err)
	}

	env := sanitizedCodexEnv(os.Environ())

	statusCtx, statusCancel := context.WithTimeout(ctx, 10*time.Second)
	defer statusCancel()
	statusCmd := exec.CommandContext(statusCtx, codexPath, "login", "status")
	statusCmd.Stdin = nil
	statusCmd.Env = env
	statusOut, statusErr := statusCmd.CombinedOutput()
	if statusErr != nil || !strings.Contains(strings.ToLower(string(statusOut)), "logged in") {
		return codexExecResult{}, fmt.Errorf("codex login required: run 'codex login' (%s)", strings.TrimSpace(string(statusOut)))
	}

	start := time.Now()
	cmd := exec.CommandContext(ctx, codexPath, "exec", "--skip-git-repo-check", "-s", req.Sandbox, req.Prompt)
	cmd.Stdin = nil
	cmd.Env = env
	if req.Workdir != "" {
		cmd.Dir = req.Workdir
	}

	outBytes, runErr := cmd.CombinedOutput()
	duration := time.Since(start)
	output := string(outBytes)
	if len(output) > maxCodexOutputBytes {
		output = output[:maxCodexOutputBytes] + "\n...[truncated at 64 KiB]"
	}
	if runErr != nil {
		return codexExecResult{}, fmt.Errorf("codex exec failed (%v): %s", runErr, strings.TrimSpace(output))
	}

	return codexExecResult{
		Output:   strings.TrimSpace(output),
		Duration: duration,
	}, nil
}
