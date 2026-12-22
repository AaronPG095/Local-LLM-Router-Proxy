package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type wireOptions struct {
	HomeDir, WorkDir, SnapshotPath, MCPCommand, BaseURL string
}

type fileSnapshot struct {
	Existed bool   `json:"existed"`
	Content string `json:"content"`
}

type wireSnapshot struct {
	CreatedAt time.Time               `json:"createdAt"`
	EnvVars   map[string]*string      `json:"envVars"`
	Files     map[string]fileSnapshot `json:"files"`
}

type wireClient struct {
	name, path string
	detected   bool
}

func defaultWireOptions() wireOptions {
	home, _ := os.UserHomeDir()
	work, _ := os.Getwd()
	return wireOptions{HomeDir: home, WorkDir: work, SnapshotPath: filepath.Join(home, ".llm-router", "wire-snapshot.json"), MCPCommand: "llm-router-mcp", BaseURL: defaultProxyBaseURL}
}

func clientsFor(o wireOptions) []wireClient {
	codexDir := filepath.Join(o.HomeDir, ".codex")
	claudeDir := filepath.Join(o.HomeDir, ".claude")
	cursorDir := filepath.Join(o.HomeDir, ".cursor")
	claudePath := filepath.Join(o.HomeDir, ".claude.json")
	if !exists(claudePath) {
		claudePath = filepath.Join(claudeDir, "settings.json")
	}
	return []wireClient{
		{"Codex CLI", filepath.Join(codexDir, "config.toml"), exists(codexDir) || exists(filepath.Join(codexDir, "config.toml"))},
		{"Claude Code", claudePath, exists(claudeDir) || exists(filepath.Join(o.HomeDir, ".claude.json"))},
		{"Cursor", filepath.Join(cursorDir, "mcp.json"), exists(cursorDir)},
		{"ADW", filepath.Join(o.WorkDir, ".adw.json"), exists(filepath.Join(o.WorkDir, ".adw.json")) || exists(filepath.Join(o.WorkDir, ".agents"))},
	}
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func wireAll(o wireOptions, store wireEnvStore, out io.Writer) error {
	clients := clientsFor(o)
	paths := map[string]fileSnapshot{}
	for _, c := range clients {
		if !c.detected {
			continue
		}
		if _, ok := paths[c.path]; !ok {
			snapshot, err := snapshotFile(c.path)
			if err != nil {
				return fmt.Errorf("snapshot %s: %w", c.path, err)
			}
			paths[c.path] = snapshot
		}
	}
	if err := updateWireSnapshot(o.SnapshotPath, paths, store); err != nil {
		return err
	}
	for _, c := range clients {
		if !c.detected {
			continue
		}
		if err := wireClientFile(c, o); err != nil {
			return fmt.Errorf("wire %s: %w", c.name, err)
		}
		fmt.Fprintf(out, "%s: wired\n", c.name)
	}
	if err := store.Set("ANTHROPIC_BASE_URL", o.BaseURL); err != nil {
		return err
	}
	if err := store.Set("OPENAI_BASE_URL", o.BaseURL+"/v1"); err != nil {
		return err
	}
	fmt.Fprintf(out, "ANTHROPIC_BASE_URL=%s\nOPENAI_BASE_URL=%s/v1\n", o.BaseURL, o.BaseURL)
	return nil
}

func snapshotFile(path string) (fileSnapshot, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fileSnapshot{Existed: false}, nil
		}
		return fileSnapshot{}, err
	}
	return fileSnapshot{Existed: true, Content: string(b)}, nil
}

func writeSnapshot(path string, s wireSnapshot) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func wireClientFile(c wireClient, o wireOptions) error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0755); err != nil {
		return err
	}
	b, err := os.ReadFile(c.path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var result []byte
	switch {
	case strings.HasSuffix(c.path, ".toml"):
		result = []byte(wireCodexTOML(string(b), o.MCPCommand, o.BaseURL))
	case strings.HasSuffix(c.path, ".json"):
		result, err = wireJSON(c.path, b, o)
	}
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, result, 0600)
}

func wireJSON(path string, b []byte, o wireOptions) ([]byte, error) {
	root := map[string]any{}
	if len(strings.TrimSpace(string(b))) != 0 {
		if err := json.Unmarshal(b, &root); err != nil {
			return nil, err
		}
	}
	if strings.HasSuffix(path, ".adw.json") {
		root["llmRouter"] = map[string]any{"baseURL": o.BaseURL, "mcpServer": "llm-router"}
	} else {
		servers, _ := root["mcpServers"].(map[string]any)
		if servers == nil {
			servers = map[string]any{}
		}
		servers["llm-router"] = map[string]any{"command": o.MCPCommand, "env": map[string]string{"LLM_ROUTER_URL": o.BaseURL}}
		root["mcpServers"] = servers
	}
	return json.MarshalIndent(root, "", "  ")
}

func tomlSectionHeader(line string) (string, bool) {
	trim := strings.TrimSpace(line)
	if !strings.HasPrefix(trim, "[") {
		return "", false
	}
	idx := strings.Index(trim, "]")
	if idx <= 0 {
		return "", false
	}
	rest := strings.TrimSpace(trim[idx+1:])
	if rest != "" && !strings.HasPrefix(rest, "#") {
		return "", false
	}
	return strings.TrimSpace(trim[1:idx]), true
}

func wireCodexTOML(src, command, url string) string {
	lines := strings.Split(src, "\n")
	section := -1
	for i, line := range lines {
		if sec, ok := tomlSectionHeader(line); ok && (sec == "mcp_servers.llm_router" || sec == `mcp_servers."llm-router"`) {
			section = i
			break
		}
	}
	if section < 0 {
		if strings.TrimSpace(src) != "" && !strings.HasSuffix(src, "\n") {
			lines = append(lines, "")
		}
		lines = append(lines, "[mcp_servers.llm_router]", fmt.Sprintf("command = %q", command), "[mcp_servers.llm_router.env]", fmt.Sprintf("LLM_ROUTER_URL = %q", url))
		return strings.Join(lines, "\n")
	}
	commandSeen := updateTOMLKey(lines, section, func(s string) bool { return strings.HasPrefix(s, "[") }, "command", command)
	envSection := -1
	for i, line := range lines {
		if sec, ok := tomlSectionHeader(line); ok && (sec == "mcp_servers.llm_router.env" || sec == `mcp_servers."llm-router".env`) {
			envSection = i
			break
		}
	}
	urlSeen := false
	if envSection >= 0 {
		urlSeen = updateTOMLKey(lines, envSection, func(s string) bool { return strings.HasPrefix(s, "[") }, "LLM_ROUTER_URL", url)
	}
	if !commandSeen {
		end := sectionEnd(lines, section)
		lines = append(lines[:end], append([]string{fmt.Sprintf("command = %q", command)}, lines[end:]...)...)
	}
	if !urlSeen {
		if envSection >= 0 {
			end := sectionEnd(lines, envSection)
			lines = append(lines[:end], append([]string{fmt.Sprintf("LLM_ROUTER_URL = %q", url)}, lines[end:]...)...)
		} else {
			end := sectionEnd(lines, section)
			lines = append(lines[:end], append([]string{"[mcp_servers.llm_router.env]", fmt.Sprintf("LLM_ROUTER_URL = %q", url)}, lines[end:]...)...)
		}
	}
	return strings.Join(lines, "\n")
}

func sectionEnd(lines []string, start int) int {
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "[") {
			return i
		}
	}
	return len(lines)
}

func updateTOMLKey(lines []string, start int, nextSection func(string) bool, key, value string) bool {
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if nextSection(strings.TrimSpace(lines[i])) {
			end = i
			break
		}
	}
	seen := false
	for i := start + 1; i < end; i++ {
		trim := strings.TrimSpace(lines[i])
		k, _, ok := strings.Cut(trim, "=")
		if ok && strings.TrimSpace(k) == key {
			lines[i] = fmt.Sprintf("%s = %q", key, value)
			seen = true
		}
	}
	return seen
}

func checkWire(o wireOptions, store wireEnvStore, out io.Writer) error {
	drift := false
	for _, c := range clientsFor(o) {
		status := "not_detected"
		if c.detected {
			status = "ok"
			b, err := os.ReadFile(c.path)
			if err != nil || !clientMatches(c, b, o) {
				status = "drifted"
				drift = true
			}
		}
		fmt.Fprintf(out, "%s: %s\n", c.name, status)
	}
	for _, item := range []struct{ key, want string }{{"ANTHROPIC_BASE_URL", o.BaseURL}, {"OPENAI_BASE_URL", o.BaseURL + "/v1"}} {
		status := "ok"
		if store.Get(item.key) != item.want {
			status = "drifted"
			drift = true
		}
		fmt.Fprintf(out, "%s: %s\n", item.key, status)
	}
	if drift {
		return fmt.Errorf("wire check detected drift")
	}
	return nil
}

func clientMatches(c wireClient, b []byte, o wireOptions) bool {
	if strings.HasSuffix(c.path, ".toml") {
		commandOK, urlOK := false, false
		section := ""
		for _, line := range strings.Split(string(b), "\n") {
			if sec, ok := tomlSectionHeader(line); ok {
				section = sec
				continue
			}
			key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok {
				continue
			}
			key, value = strings.TrimSpace(key), strings.TrimSpace(value)
			switch section {
			case `mcp_servers.llm_router`, `mcp_servers."llm-router"`:
				commandOK = commandOK || key == "command" && value == fmt.Sprintf("%q", o.MCPCommand)
			case `mcp_servers.llm_router.env`, `mcp_servers."llm-router".env`:
				urlOK = urlOK || key == "LLM_ROUTER_URL" && value == fmt.Sprintf("%q", o.BaseURL)
			}
		}
		return commandOK && urlOK
	}
	root := map[string]any{}
	if json.Unmarshal(b, &root) != nil {
		return false
	}
	if strings.HasSuffix(c.path, ".adw.json") {
		v, _ := root["llmRouter"].(map[string]any)
		return v["baseURL"] == o.BaseURL && v["mcpServer"] == "llm-router"
	}
	servers, _ := root["mcpServers"].(map[string]any)
	v, _ := servers["llm-router"].(map[string]any)
	env, _ := v["env"].(map[string]any)
	return v["command"] == o.MCPCommand && env["LLM_ROUTER_URL"] == o.BaseURL
}

func restoreWire(o wireOptions, store wireEnvStore) error {
	b, err := os.ReadFile(o.SnapshotPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no wire snapshot exists at %s", o.SnapshotPath)
		}
		return err
	}
	var s wireSnapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for name, f := range s.Files {
		if !wirePathInBounds(name, o.HomeDir, o.WorkDir) {
			return fmt.Errorf("wire snapshot path %s is outside home and work directories", name)
		}
		if f.Existed {
			if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(name, []byte(f.Content), 0600); err != nil {
				return err
			}
		} else if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	for key, value := range s.EnvVars {
		if value == nil {
			if err := store.Unset(key); err != nil {
				return err
			}
		} else if err := store.Set(key, *value); err != nil {
			return err
		}
	}
	return os.Remove(o.SnapshotPath)
}
