package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	defaultCodexTimeoutSeconds = 120
	minCodexTimeoutSeconds     = 10
	maxCodexTimeoutSeconds     = 300
	maxCodexOutputBytes        = 64 * 1024
	codexLoginCacheTTL         = 5 * time.Minute
)

var (
	codexLoginMu      sync.Mutex
	codexLoginValidAt time.Time
)

type cappedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	origLen := len(p)
	remaining := maxCodexOutputBytes - b.buf.Len()
	if remaining <= 0 {
		b.truncated = true
		return origLen, nil
	}
	if len(p) > remaining {
		b.buf.Write(p[:remaining])
		b.truncated = true
		return origLen, nil
	}
	b.buf.Write(p)
	return origLen, nil
}

func (b *cappedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.buf.String()
	if b.truncated {
		out += "\n...[truncated at 64 KiB]"
	}
	return strings.TrimSpace(out)
}

func killProcessTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
		return cmd.Process.Kill()
	}
	return cmd.Process.Kill()
}

type CodexExecArgs struct {
	Prompt          string `json:"prompt"`
	Workdir         string `json:"workdir"`
	Sandbox         string `json:"sandbox"`
	TimeoutSeconds  *int   `json:"timeout_seconds"`
	Model           string `json:"model,omitempty"`
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
}

type codexExecRequest struct {
	Prompt          string
	Workdir         string
	Sandbox         string
	Timeout         time.Duration
	Model           string
	ReasoningEffort string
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
	var args CodexExecArgs
	if err := json.Unmarshal(rawArgs, &args); err != nil {
		return mcpError("invalid arguments for codex_exec: " + err.Error())
	}

	prompt := strings.TrimSpace(args.Prompt)
	if prompt == "" {
		return mcpError("codex_exec requires a non-empty 'prompt'")
	}
	if strings.HasPrefix(args.Model, "-") || strings.ContainsFunc(args.Model, unicode.IsSpace) {
		return mcpError("invalid model: must not start with '-' or contain whitespace")
	}
	switch args.ReasoningEffort {
	case "", "low", "medium", "high":
	default:
		return mcpError("invalid reasoning_effort: must be 'low', 'medium', or 'high'")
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
		Prompt:          prompt,
		Workdir:         workdir,
		Sandbox:         sandbox,
		Timeout:         time.Duration(timeoutSec) * time.Second,
		Model:           args.Model,
		ReasoningEffort: args.ReasoningEffort,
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

func (req codexExecRequest) cliArgs() []string {
	args := []string{"exec", "--skip-git-repo-check", "-s", req.Sandbox}
	if req.Model != "" {
		args = append(args, "-m", req.Model)
	}
	if req.ReasoningEffort != "" {
		args = append(args, "-c", "model_reasoning_effort="+req.ReasoningEffort)
	}
	return append(args, req.Prompt)
}

func defaultRunCodex(ctx context.Context, req codexExecRequest) (codexExecResult, error) {
	codexPath, err := exec.LookPath("codex")
	if err != nil {
		return codexExecResult{}, fmt.Errorf("codex CLI not found in PATH: install @openai/codex (%w)", err)
	}

	env := sanitizedCodexEnv(os.Environ())

	codexLoginMu.Lock()
	cachedLogin := !codexLoginValidAt.IsZero() && time.Since(codexLoginValidAt) < codexLoginCacheTTL
	codexLoginMu.Unlock()
	if !cachedLogin {
		statusCtx, statusCancel := context.WithTimeout(ctx, 10*time.Second)
		defer statusCancel()
		statusCmd := exec.CommandContext(statusCtx, codexPath, "login", "status")
		statusCmd.Cancel = func() error { return killProcessTree(statusCmd) }
		statusCmd.Stdin = nil
		statusCmd.Env = env
		statusOut, statusErr := statusCmd.CombinedOutput()
		if statusErr != nil || !strings.Contains(strings.ToLower(string(statusOut)), "logged in") {
			return codexExecResult{}, fmt.Errorf("codex login required: run 'codex login' (%s)", strings.TrimSpace(string(statusOut)))
		}
		codexLoginMu.Lock()
		codexLoginValidAt = time.Now()
		codexLoginMu.Unlock()
	}

	start := time.Now()
	cmd := exec.CommandContext(ctx, codexPath, req.cliArgs()...)
	cmd.Cancel = func() error { return killProcessTree(cmd) }
	cmd.Stdin = nil
	cmd.Env = env
	if req.Workdir != "" {
		cmd.Dir = req.Workdir
	}
	var outBuf cappedBuffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &outBuf

	runErr := cmd.Run()
	duration := time.Since(start)
	output := outBuf.String()
	if runErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			if output == "" {
				return codexExecResult{}, fmt.Errorf("codex exec timed out after %s (process tree terminated; no output captured)", req.Timeout)
			}
			return codexExecResult{}, fmt.Errorf("codex exec timed out after %s (process tree terminated; partial output):\n%s", req.Timeout, output)
		}
		return codexExecResult{}, fmt.Errorf("codex exec failed (%v): %s", runErr, output)
	}

	return codexExecResult{
		Output:   output,
		Duration: duration,
	}, nil
}
