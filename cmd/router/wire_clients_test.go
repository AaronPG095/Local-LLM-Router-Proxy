package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type memWireEnvStore struct{ values map[string]string }

func newMemWireEnvStore() *memWireEnvStore       { return &memWireEnvStore{values: map[string]string{}} }
func (m *memWireEnvStore) Get(k string) string   { return m.values[k] }
func (m *memWireEnvStore) Set(k, v string) error { m.values[k] = v; return nil }
func (m *memWireEnvStore) Unset(k string) error  { delete(m.values, k); return nil }

func TestWireAllCheckRestore(t *testing.T) {
	root := t.TempDir()
	home, work := filepath.Join(root, "home"), filepath.Join(root, "project")
	codex := filepath.Join(home, ".codex", "config.toml")
	claude := filepath.Join(home, ".claude.json")
	cursor := filepath.Join(home, ".cursor", "mcp.json")
	adw := filepath.Join(work, ".adw.json")
	for _, d := range []string{filepath.Dir(codex), filepath.Dir(claude), filepath.Dir(cursor), work} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	originals := map[string]string{
		codex:  "model = \"gpt-5\"\n[mcp_servers.other]\ncommand = \"other\"\n",
		claude: "{\"keep\":true,\"mcpServers\":{\"other\":{\"command\":\"x\"}}}",
		cursor: "{\"version\":1}",
		adw:    "{\"existing\":{\"x\":1}}",
	}
	for p, v := range originals {
		if err := os.WriteFile(p, []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	o := wireOptions{HomeDir: home, WorkDir: work, SnapshotPath: filepath.Join(root, "snapshot.json"), MCPCommand: "mcp-custom", BaseURL: "http://localhost:9000"}
	store := newMemWireEnvStore()
	store.values["ANTHROPIC_BASE_URL"] = "before-anthropic"
	var out bytes.Buffer
	if err := runWireWithStore([]string{"--all", "--url", o.BaseURL}, store, &out, o); err != nil {
		t.Fatal(err)
	}
	if store.Get("ANTHROPIC_BASE_URL") != o.BaseURL || store.Get("OPENAI_BASE_URL") != o.BaseURL+"/v1" {
		t.Fatalf("env vars not wired: %#v", store.values)
	}
	for p := range originals {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if p == codex {
			if !strings.Contains(string(b), "LLM_ROUTER_URL = \""+o.BaseURL+"\"") || !strings.Contains(string(b), "[mcp_servers.other]") {
				t.Fatalf("bad codex config: %s", b)
			}
		} else {
			var v map[string]any
			if json.Unmarshal(b, &v) != nil {
				t.Fatalf("invalid JSON %s", p)
			}
		}
	}
	first := map[string]string{}
	for p := range originals {
		b, _ := os.ReadFile(p)
		first[p] = string(b)
	}
	if err := runWireWithStore([]string{"--all", "--url", o.BaseURL}, store, &out, o); err != nil {
		t.Fatal(err)
	}
	for p, want := range first {
		b, _ := os.ReadFile(p)
		if string(b) != want {
			t.Errorf("%s changed on repeat wiring", p)
		}
	}
	if err := runWireWithStore([]string{"--check", "--url", o.BaseURL}, store, &out, o); err != nil {
		t.Fatalf("check wired: %v\n%s", err, out.String())
	}
	if err := os.WriteFile(cursor, []byte(`{"mcpServers":{}}`), 0600); err != nil {
		t.Fatal(err)
	}
	store.values["OPENAI_BASE_URL"] = "drift"
	out.Reset()
	if err := runWireWithStore([]string{"--check", "--url", o.BaseURL}, store, &out, o); err == nil {
		t.Fatal("expected drift error")
	}
	if !strings.Contains(out.String(), "Cursor: drifted") || !strings.Contains(out.String(), "OPENAI_BASE_URL: drifted") {
		t.Fatalf("missing drift report: %s", out.String())
	}
	if err := runWireWithStore([]string{"--restore"}, store, &out, o); err != nil {
		t.Fatal(err)
	}
	for p, want := range originals {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != want {
			t.Errorf("%s not restored exactly", p)
		}
	}
	if store.Get("ANTHROPIC_BASE_URL") != "before-anthropic" || store.Get("OPENAI_BASE_URL") != "" {
		t.Fatalf("env not restored: %#v", store.values)
	}
	if _, err := os.Stat(o.SnapshotPath); !os.IsNotExist(err) {
		t.Fatalf("snapshot still exists: %v", err)
	}
}

func TestWireRestoreRemovesNewFilesAndRequiresSnapshot(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "new.json")
	snap := filepath.Join(dir, "snapshot.json")
	if err := os.WriteFile(p, []byte(`{"wired":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	s := wireSnapshot{EnvVars: map[string]*string{}, Files: map[string]fileSnapshot{p: {Existed: false}}}
	if err := writeSnapshot(snap, s); err != nil {
		t.Fatal(err)
	}
	if err := restoreWire(wireOptions{HomeDir: dir, WorkDir: dir, SnapshotPath: snap}, newMemWireEnvStore()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("new file remains: %v", err)
	}
	if err := restoreWire(wireOptions{HomeDir: dir, WorkDir: dir, SnapshotPath: snap}, newMemWireEnvStore()); err == nil {
		t.Fatal("expected missing snapshot error")
	}
}

func TestWireCodexCommandDoesNotOverwriteCommandArgs(t *testing.T) {
	const originalArgs = `command_args = ["--keep", "value"]`
	src := "[mcp_servers.llm_router]\n" + originalArgs + "\n"
	got := wireCodexTOML(src, "llm-router-mcp", "http://localhost:9000")
	if !strings.Contains(got, originalArgs) {
		t.Fatalf("command_args changed while wiring command:\n%s", got)
	}
	if !strings.Contains(got, `command = "llm-router-mcp"`) {
		t.Fatalf("command was not added:\n%s", got)
	}
}

func TestWireAllMergesExistingSnapshot(t *testing.T) {
	root := t.TempDir()
	home, work := filepath.Join(root, "home"), filepath.Join(root, "project")
	codexDir := filepath.Join(home, ".codex")
	if err := os.MkdirAll(codexDir, 0755); err != nil {
		t.Fatal(err)
	}
	codex := filepath.Join(codexDir, "config.toml")
	if err := os.WriteFile(codex, []byte("model = \"gpt-5\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	snapshotPath := filepath.Join(root, "snapshot.json")
	baseline := filepath.Join(home, "previous.json")
	original := fileSnapshot{Existed: true, Content: "original baseline"}
	previousEnv := "previous env"
	if err := writeSnapshot(snapshotPath, wireSnapshot{
		EnvVars: map[string]*string{"ANTHROPIC_BASE_URL": &previousEnv},
		Files:   map[string]fileSnapshot{baseline: original},
	}); err != nil {
		t.Fatal(err)
	}
	store := newMemWireEnvStore()
	store.values["ANTHROPIC_BASE_URL"] = "current env"
	if err := wireAll(wireOptions{HomeDir: home, WorkDir: work, SnapshotPath: snapshotPath}, store, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(snapshotPath)
	if err != nil {
		t.Fatal(err)
	}
	var merged wireSnapshot
	if err := json.Unmarshal(b, &merged); err != nil {
		t.Fatal(err)
	}
	if merged.Files[baseline] != original || !merged.Files[codex].Existed {
		t.Fatalf("snapshot files not merged without replacing baseline: %#v", merged.Files)
	}
	if merged.EnvVars["ANTHROPIC_BASE_URL"] == nil || *merged.EnvVars["ANTHROPIC_BASE_URL"] != previousEnv {
		t.Fatalf("existing env baseline replaced: %#v", merged.EnvVars)
	}
	if _, ok := merged.EnvVars["OPENAI_BASE_URL"]; !ok {
		t.Fatalf("new env baseline missing: %#v", merged.EnvVars)
	}
}

func TestWireRestoreRejectsPathsOutsideHomeAndWork(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.json")
	snapshotPath := filepath.Join(dir, "snapshot.json")
	if err := writeSnapshot(snapshotPath, wireSnapshot{
		EnvVars: map[string]*string{},
		Files:   map[string]fileSnapshot{outside: {Existed: false}},
	}); err != nil {
		t.Fatal(err)
	}
	err := restoreWire(wireOptions{HomeDir: dir, WorkDir: dir, SnapshotPath: snapshotPath}, newMemWireEnvStore())
	if err == nil || !strings.Contains(err.Error(), "outside home and work directories") {
		t.Fatalf("expected out-of-bounds path error, got %v", err)
	}
}
