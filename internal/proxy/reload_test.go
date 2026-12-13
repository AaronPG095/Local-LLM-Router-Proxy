package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func newTestServerForReload(t *testing.T, cfg *config.Config) *Server {
	t.Helper()
	store, err := storage.Open(filepath.Join(t.TempDir(), "reload.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	rec, err := telemetry.NewRecorder(store, filepath.Join(t.TempDir(), "events.jsonl"))
	if err != nil {
		t.Fatalf("NewRecorder: %v", err)
	}
	guard := budget.NewGuard(store, cfg.Budgets)
	return NewServer(cfg, store, rec, guard)
}

func TestReloadConfigAndAdminEndpoints(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "router.config.yaml")
	validYAML := `
server:
  host: 127.0.0.1
  port: 8787
providers:
  ollama:
    type: openai_compat
    base_url: http://127.0.0.1:11434/v1
routing:
  default_target: ollama:gemma4:e4b
`
	if err := os.WriteFile(cfgPath, []byte(validYAML), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	srv := newTestServerForReload(t, cfg)
	srv.SetConfigReloader(cfgPath, "")

	// Non-POST rejected with 405.
	req := httptest.NewRequest(http.MethodGet, "/admin/reload", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /admin/reload, got %d", w.Code)
	}

	// Non-loopback rejected with 403.
	req = httptest.NewRequest(http.MethodPost, "/admin/reload", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback /admin/reload, got %d", w.Code)
	}

	// Valid reload succeeds.
	updatedYAML := `
server:
  host: 127.0.0.1
  port: 8787
providers:
  ollama:
    type: openai_compat
    base_url: http://127.0.0.1:11434/v1
routing:
  default_target: ollama:gemma4:12b
`
	if err := os.WriteFile(cfgPath, []byte(updatedYAML), 0o600); err != nil {
		t.Fatalf("WriteFile updated: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/admin/reload", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid /admin/reload, got %d: %s", w.Code, w.Body.String())
	}
	srv.mu.RLock()
	gotTarget := srv.cfg.Routing.DefaultTarget
	srv.mu.RUnlock()
	if gotTarget != "ollama:gemma4:12b" {
		t.Fatalf("expected default_target ollama:gemma4:12b after reload, got %q", gotTarget)
	}

	// Invalid YAML returns 400 and preserves previous config.
	if err := os.WriteFile(cfgPath, []byte("invalid: [unclosed"), 0o600); err != nil {
		t.Fatalf("WriteFile invalid: %v", err)
	}
	req = httptest.NewRequest(http.MethodPost, "/admin/reload", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid /admin/reload, got %d", w.Code)
	}
	srv.mu.RLock()
	gotTarget = srv.cfg.Routing.DefaultTarget
	srv.mu.RUnlock()
	if gotTarget != "ollama:gemma4:12b" {
		t.Fatalf("expected previous default_target preserved, got %q", gotTarget)
	}

	// Rollback endpoint: non-loopback 403, loopback 200.
	req = httptest.NewRequest(http.MethodPost, "/admin/adaptive/rollback", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback rollback, got %d", w.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/admin/adaptive/rollback", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for loopback rollback, got %d", w.Code)
	}
	if !srv.adaptiveRollback.Load() {
		t.Fatalf("expected adaptiveRollback=true after /admin/adaptive/rollback")
	}
}

func TestStartConfigWatcher(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "router.config.yaml")
	initialYAML := `
providers:
  ollama:
    type: openai_compat
    base_url: http://127.0.0.1:11434/v1
routing:
  default_target: ollama:gemma4:e4b
`
	if err := os.WriteFile(cfgPath, []byte(initialYAML), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	srv := newTestServerForReload(t, cfg)
	srv.SetConfigReloader(cfgPath, "")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go srv.StartConfigWatcher(ctx, cfgPath, "", 20*time.Millisecond)

	time.Sleep(40 * time.Millisecond)
	updatedYAML := `
providers:
  ollama:
    type: openai_compat
    base_url: http://127.0.0.1:11434/v1
routing:
  default_target: ollama:gemma4:26b
`
	if err := os.WriteFile(cfgPath, []byte(updatedYAML), 0o600); err != nil {
		t.Fatalf("WriteFile updated: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		srv.mu.RLock()
		target := srv.cfg.Routing.DefaultTarget
		srv.mu.RUnlock()
		if target == "ollama:gemma4:26b" {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("watcher did not reload config before deadline")
}

func TestConcurrentReloadAndRequests(t *testing.T) {
	cfgA := `
providers:
  ollama:
    type: openai_compat
    base_url: http://127.0.0.1:11434/v1
routing:
  default_target: ollama:gemma4:e4b
`
	cfgB := `
providers:
  ollama:
    type: openai_compat
    base_url: http://127.0.0.1:11434/v1
routing:
  default_target: ollama:gemma4:12b
`
	load := func(name, contents string) *config.Config {
		t.Helper()
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatalf("WriteFile %s: %v", name, err)
		}
		cfg, err := config.Load(path)
		if err != nil {
			t.Fatalf("config.Load %s: %v", name, err)
		}
		return cfg
	}
	first := load("first.yaml", cfgA)
	second := load("second.yaml", cfgB)
	srv := newTestServerForReload(t, first)

	const reloads = 40
	const requests = 40
	errCh := make(chan error, reloads+requests)
	var wg sync.WaitGroup
	for i := 0; i < reloads; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cfg := first
			if i%2 == 1 {
				cfg = second
			}
			errCh <- srv.ReloadConfig(cfg)
		}(i)
	}
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/metrics/summary", nil)
			w := httptest.NewRecorder()
			srv.Handler().ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				errCh <- fmt.Errorf("GET /metrics/summary returned %d: %s", w.Code, w.Body.String())
				return
			}
			errCh <- nil
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
}
