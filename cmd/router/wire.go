package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const defaultProxyBaseURL = "http://127.0.0.1:8787"

type wireEnvStore interface {
	Get(key string) string
	Set(key, val string) error
	Unset(key string) error
}

func updateWireSnapshot(path string, files map[string]fileSnapshot, store wireEnvStore) error {
	s := wireSnapshot{CreatedAt: time.Now().UTC(), EnvVars: map[string]*string{}, Files: map[string]fileSnapshot{}}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if s.EnvVars == nil {
		s.EnvVars = map[string]*string{}
	}
	if s.Files == nil {
		s.Files = map[string]fileSnapshot{}
	}
	for name, snapshot := range files {
		if _, ok := s.Files[name]; !ok {
			s.Files[name] = snapshot
		}
	}
	for _, key := range []string{"ANTHROPIC_BASE_URL", "OPENAI_BASE_URL"} {
		if _, ok := s.EnvVars[key]; !ok {
			value := store.Get(key)
			if value == "" {
				s.EnvVars[key] = nil
			} else {
				s.EnvVars[key] = &value
			}
		}
	}
	return writeSnapshot(path, s)
}

func wirePathInBounds(path, home, work string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	absPath = filepath.Clean(absPath)
	resolvedDir, err := filepath.EvalSymlinks(filepath.Dir(absPath))
	if err != nil {
		return false
	}
	resolvedPath := filepath.Join(resolvedDir, filepath.Base(absPath))
	if _, err := os.Lstat(absPath); err == nil {
		resolvedPath, err = filepath.EvalSymlinks(absPath)
		if err != nil {
			return false
		}
	} else if !os.IsNotExist(err) {
		return false
	}
	for _, root := range []string{home, work} {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		resolvedRoot, err := filepath.EvalSymlinks(filepath.Clean(absRoot))
		if err != nil {
			continue
		}
		if pathContainedIn(resolvedPath, resolvedRoot) {
			return true
		}
	}
	return false
}

func pathContainedIn(path, root string) bool {
	if runtime.GOOS == "windows" {
		path, root = strings.ToLower(path), strings.ToLower(root)
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(path))
	return err == nil && !filepath.IsAbs(rel) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func flagProvided(fs *flag.FlagSet, name string) bool {
	provided := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			provided = true
		}
	})
	return provided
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

func runWireWithStore(args []string, store wireEnvStore, out io.Writer, supplied ...wireOptions) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: llm-router wire <claude-code|openai|status|unwire|--all|--check|--restore> [--url %s]", defaultProxyBaseURL)
	}
	options := defaultWireOptions()
	if len(supplied) > 0 {
		provided := supplied[0]
		if provided.HomeDir != "" {
			options.HomeDir = provided.HomeDir
			if provided.SnapshotPath == "" {
				options.SnapshotPath = filepath.Join(provided.HomeDir, ".llm-router", "wire-snapshot.json")
			}
		}
		if provided.WorkDir != "" {
			options.WorkDir = provided.WorkDir
		}
		if provided.SnapshotPath != "" {
			options.SnapshotPath = provided.SnapshotPath
		}
		if provided.MCPCommand != "" {
			options.MCPCommand = provided.MCPCommand
		}
		if provided.BaseURL != "" {
			options.BaseURL = provided.BaseURL
		}
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	if strings.HasPrefix(sub, "--") {
		sub = strings.TrimPrefix(sub, "--")
	}
	fs := flag.NewFlagSet("wire "+sub, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	baseURL := fs.String("url", options.BaseURL, "proxy base URL")
	homeDir := fs.String("home", options.HomeDir, "client configuration home")
	workDir := fs.String("work", options.WorkDir, "project working directory")
	snapshotPath := fs.String("snapshot", options.SnapshotPath, "wire snapshot path")
	mcpCommand := fs.String("mcp-command", options.MCPCommand, "MCP server command")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	cleanURL := strings.TrimRight(strings.TrimSpace(*baseURL), "/")
	options.BaseURL = cleanURL
	options.HomeDir, options.WorkDir = *homeDir, *workDir
	options.SnapshotPath, options.MCPCommand = *snapshotPath, *mcpCommand
	if options.HomeDir != defaultWireOptions().HomeDir && !flagProvided(fs, "snapshot") && (len(supplied) == 0 || supplied[0].SnapshotPath == "") {
		options.SnapshotPath = filepath.Join(options.HomeDir, ".llm-router", "wire-snapshot.json")
	}

	switch sub {
	case "all":
		return wireAll(options, store, out)
	case "check":
		return checkWire(options, store, out)
	case "restore":
		return restoreWire(options, store)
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
