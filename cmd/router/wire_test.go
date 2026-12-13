package main

import (
	"bytes"
	"strings"
	"testing"
)

type mockWireEnvStore struct {
	env map[string]string
}

func newMockWireEnvStore() *mockWireEnvStore {
	return &mockWireEnvStore{env: make(map[string]string)}
}

func (m *mockWireEnvStore) Get(key string) string { return m.env[key] }
func (m *mockWireEnvStore) Set(key, value string) error {
	m.env[key] = value
	return nil
}
func (m *mockWireEnvStore) Unset(key string) error {
	delete(m.env, key)
	return nil
}

func TestRunWireWithStore(t *testing.T) {
	store := newMockWireEnvStore()
	var out bytes.Buffer

	if err := runWireWithStore([]string{"claude-code"}, store, &out); err != nil {
		t.Fatalf("claude-code: %v", err)
	}
	if got := store.Get("ANTHROPIC_BASE_URL"); got != "http://127.0.0.1:8787" {
		t.Fatalf("expected ANTHROPIC_BASE_URL=http://127.0.0.1:8787, got %q", got)
	}

	if err := runWireWithStore([]string{"openai"}, store, &out); err != nil {
		t.Fatalf("openai: %v", err)
	}
	if got := store.Get("OPENAI_BASE_URL"); got != "http://127.0.0.1:8787/v1" {
		t.Fatalf("expected OPENAI_BASE_URL=http://127.0.0.1:8787/v1, got %q", got)
	}

	out.Reset()
	if err := runWireWithStore([]string{"status"}, store, &out); err != nil {
		t.Fatalf("status: %v", err)
	}
	if !strings.Contains(out.String(), "ANTHROPIC_BASE_URL=http://127.0.0.1:8787") ||
		!strings.Contains(out.String(), "OPENAI_BASE_URL=http://127.0.0.1:8787/v1") {
		t.Fatalf("unexpected status output: %s", out.String())
	}

	if err := runWireWithStore([]string{"unwire"}, store, &out); err != nil {
		t.Fatalf("unwire: %v", err)
	}
	if store.Get("ANTHROPIC_BASE_URL") != "" || store.Get("OPENAI_BASE_URL") != "" {
		t.Fatalf("expected both env vars unset after unwire")
	}

	if err := runWireWithStore([]string{"bogus"}, store, &out); err == nil {
		t.Fatal("expected error for unknown subcommand")
	}
}
