package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestToolDefinitionsIncludeCodexExec(t *testing.T) {
	defs := toolDefinitions()
	var found map[string]any
	for _, d := range defs {
		if d["name"] == "codex_exec" {
			found = d
			break
		}
	}
	if found == nil {
		t.Fatal("codex_exec missing from toolDefinitions()")
	}
	schema, ok := found["inputSchema"].(map[string]any)
	if !ok {
		t.Fatal("codex_exec inputSchema missing")
	}
	req, _ := schema["required"].([]string)
	if len(req) != 1 || req[0] != "prompt" {
		t.Fatalf("expected required=[prompt], got %v", req)
	}
	props, _ := schema["properties"].(map[string]any)
	sb, _ := props["sandbox"].(map[string]any)
	enumVals, _ := sb["enum"].([]string)
	if len(enumVals) != 2 || enumVals[0] != "read-only" || enumVals[1] != "workspace-write" {
		t.Fatalf("unexpected sandbox enum: %v", enumVals)
	}
	model, _ := props["model"].(map[string]any)
	effort, _ := props["reasoning_effort"].(map[string]any)
	effortValues, _ := effort["enum"].([]string)
	if model["type"] != "string" || effort["type"] != "string" || !slices.Equal(effortValues, []string{"low", "medium", "high"}) {
		t.Fatalf("unexpected override schemas: model=%v, reasoning_effort=%v", model, effort)
	}
}

func TestSanitizedCodexEnv(t *testing.T) {
	in := []string{
		"PATH=/usr/bin",
		"OPENAI_BASE_URL=http://127.0.0.1:8787/v1",
		"openai_base_url=http://localhost:8787/v1",
		"OpenAI_Base_Url=http://127.0.0.1:8787",
		"HOME=/home/user",
	}
	got := sanitizedCodexEnv(in)
	if len(got) != 2 {
		t.Fatalf("expected 2 env vars, got %v", got)
	}
	for _, kv := range got {
		if strings.HasPrefix(strings.ToLower(kv), "openai_base_url=") {
			t.Fatalf("OPENAI_BASE_URL was not stripped: %s", kv)
		}
	}
}

func TestCodexExecValidation(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "notadir.txt")
	if err := os.WriteFile(tmpFile, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	called := false
	s := NewServer("http://127.0.0.1:8787")
	s.runCodexFn = func(ctx context.Context, req codexExecRequest) (codexExecResult, error) {
		called = true
		return codexExecResult{}, nil
	}

	cases := []struct {
		name string
		args string
	}{
		{"empty prompt", `{"prompt":"   "}`},
		{"disallowed sandbox", `{"prompt":"hi","sandbox":"danger-full-access"}`},
		{"invalid reasoning effort", `{"prompt":"hi","reasoning_effort":"extra-high"}`},
		{"model starts with dash", `{"prompt":"hi","model":"-astra"}`},
		{"model starts with whitespace", `{"prompt":"hi","model":"\tastra"}`},
		{"model contains whitespace", `{"prompt":"hi","model":"gpt 6"}`},
		{"nonexistent workdir", `{"prompt":"hi","workdir":"Z:\\definitely\\missing\\dir"}`},
		{"file not dir", `{"prompt":"hi","workdir":` + mustJSON(t, tmpFile) + `}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := s.callTool(context.Background(), "codex_exec", json.RawMessage(tc.args))
			if isErr, _ := res["isError"].(bool); !isErr {
				t.Fatalf("expected isError=true, got %v", res)
			}
			if called {
				t.Fatal("runCodexFn should not be called on validation error")
			}
		})
	}
}

func TestCodexExecCLIArgs(t *testing.T) {
	for _, tc := range []struct {
		name, model, effort string
		flags               []string
	}{
		{name: "omitted"},
		{name: "model only", model: "gpt-6.3-astra", flags: []string{"-m", "gpt-6.3-astra"}},
		{name: "effort only", effort: "low", flags: []string{"-c", "model_reasoning_effort=low"}},
		{name: "both", model: "gpt-6.3-astra", effort: "medium", flags: []string{"-m", "gpt-6.3-astra", "-c", "model_reasoning_effort=medium"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := codexExecRequest{Prompt: "Review this", Sandbox: "read-only", Model: tc.model, ReasoningEffort: tc.effort}
			want := append([]string{"exec", "--skip-git-repo-check", "-s", "read-only"}, tc.flags...)
			want = append(want, "Review this")
			if got := req.cliArgs(); !slices.Equal(got, want) {
				t.Fatalf("CLI args = %q, want %q", got, want)
			}
		})
	}
}

func TestCodexExecTimeoutClampingAndDefaults(t *testing.T) {
	cases := []struct {
		name        string
		args        string
		wantTimeout time.Duration
		wantSandbox string
	}{
		{"defaults", `{"prompt":"check"}`, 120 * time.Second, "read-only"},
		{"clamp low", `{"prompt":"check","timeout_seconds":2}`, 10 * time.Second, "read-only"},
		{"clamp high", `{"prompt":"check","timeout_seconds":999,"sandbox":"workspace-write"}`, 300 * time.Second, "workspace-write"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotReq codexExecRequest
			s := NewServer("http://127.0.0.1:8787")
			s.runCodexFn = func(ctx context.Context, req codexExecRequest) (codexExecResult, error) {
				gotReq = req
				return codexExecResult{Output: "ok", Duration: 15 * time.Millisecond}, nil
			}
			res := s.callTool(context.Background(), "codex_exec", json.RawMessage(tc.args))
			if isErr, _ := res["isError"].(bool); isErr {
				t.Fatalf("unexpected error: %v", res)
			}
			if gotReq.Timeout != tc.wantTimeout {
				t.Fatalf("timeout = %v, want %v", gotReq.Timeout, tc.wantTimeout)
			}
			if gotReq.Sandbox != tc.wantSandbox {
				t.Fatalf("sandbox = %q, want %q", gotReq.Sandbox, tc.wantSandbox)
			}
		})
	}
}

func TestCodexExecRunnerError(t *testing.T) {
	s := NewServer("http://127.0.0.1:8787")
	s.runCodexFn = func(ctx context.Context, req codexExecRequest) (codexExecResult, error) {
		return codexExecResult{}, errors.New("codex login required")
	}
	res := s.callTool(context.Background(), "codex_exec", json.RawMessage(`{"prompt":"hello"}`))
	if isErr, _ := res["isError"].(bool); !isErr {
		t.Fatalf("expected isError=true, got %v", res)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
