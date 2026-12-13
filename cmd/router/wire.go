package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const defaultProxyBaseURL = "http://127.0.0.1:8787"

type wireEnvStore interface {
	Get(key string) string
	Set(key, val string) error
	Unset(key string) error
}

type hostEnvStore struct{}

func (hostEnvStore) Get(key string) string {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("powershell", "-NoProfile", "-Command",
			fmt.Sprintf("[Environment]::GetEnvironmentVariable('%s', 'User')", key)).Output()
		if err == nil {
			if v := strings.TrimSpace(string(out)); v != "" {
				return v
			}
		}
	}
	return os.Getenv(key)
}

func (hostEnvStore) Set(key, val string) error {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("powershell", "-NoProfile", "-Command",
			fmt.Sprintf("[Environment]::SetEnvironmentVariable('%s', '%s', 'User')", key, strings.ReplaceAll(val, "'", "''")))
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("set user env %s: %w (%s)", key, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return os.Setenv(key, val)
}

func (hostEnvStore) Unset(key string) error {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("powershell", "-NoProfile", "-Command",
			fmt.Sprintf("[Environment]::SetEnvironmentVariable('%s', $null, 'User')", key))
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("unset user env %s: %w (%s)", key, err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return os.Unsetenv(key)
}

func runWire(args []string) {
	if err := runWireWithStore(args, hostEnvStore{}, os.Stdout); err != nil {
		log.Fatalf("wire: %v", err)
	}
}

func runWireWithStore(args []string, store wireEnvStore, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: llm-router wire <claude-code|openai|status|unwire> [--url %s]", defaultProxyBaseURL)
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	fs := flag.NewFlagSet("wire "+sub, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	baseURL := fs.String("url", defaultProxyBaseURL, "proxy base URL")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	cleanURL := strings.TrimRight(strings.TrimSpace(*baseURL), "/")

	switch sub {
	case "status":
		anth := store.Get("ANTHROPIC_BASE_URL")
		oai := store.Get("OPENAI_BASE_URL")
		if anth == "" {
			anth = "(unset)"
		}
		if oai == "" {
			oai = "(unset)"
		}
		fmt.Fprintf(out, "ANTHROPIC_BASE_URL=%s\nOPENAI_BASE_URL=%s\n", anth, oai)
		return nil
	case "claude-code":
		if err := store.Set("ANTHROPIC_BASE_URL", cleanURL); err != nil {
			return err
		}
		fmt.Fprintf(out, "Wired Claude Code: ANTHROPIC_BASE_URL=%s\n", cleanURL)
		return nil
	case "openai":
		target := cleanURL + "/v1"
		if err := store.Set("OPENAI_BASE_URL", target); err != nil {
			return err
		}
		fmt.Fprintf(out, "Wired OpenAI clients: OPENAI_BASE_URL=%s\n", target)
		return nil
	case "unwire":
		if err := store.Unset("ANTHROPIC_BASE_URL"); err != nil {
			return err
		}
		if err := store.Unset("OPENAI_BASE_URL"); err != nil {
			return err
		}
		fmt.Fprintln(out, "Unwired ANTHROPIC_BASE_URL and OPENAI_BASE_URL")
		return nil
	default:
		return fmt.Errorf("unknown wire subcommand %q (expected claude-code|openai|status|unwire)", sub)
	}
}
