package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestProviderTokenReservationsUnderConcurrency(t *testing.T) {
	for _, cfg := range []config.ProviderConfig{{MaxTPM: 100}, {MaxTPD: 100}} {
		tracker := NewProviderTracker()
		var wg sync.WaitGroup
		admitted := make(chan string, 16)
		for i := range cap(admitted) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				id := fmt.Sprint(i)
				if ok, _ := tracker.ReserveAttemptWithTokens("cloud", cfg, id, 25); ok {
					admitted <- id
				}
			}()
		}
		wg.Wait()
		close(admitted)
		if len(admitted) != 4 {
			t.Fatalf("admitted %d reservations, want 4 for %+v", len(admitted), cfg)
		}
		for id := range admitted {
			tracker.SettleAttemptTokens("cloud", id, 10)
			tracker.SettleAttemptTokens("cloud", id, 25)
		}
		if ok, reason := tracker.ReserveAttemptWithTokens("cloud", cfg, "replacement", 60); !ok {
			t.Fatalf("expected 60 remaining tokens after settling actuals: %s", reason)
		}
	}
}

func TestDispatchHoldsTokensUntilCancellationOrSettlement(t *testing.T) {
	const payload = `{"model":"gpt-4o","messages":[{"role":"user","content":"hello"}],"max_tokens":40}`
	estimate := (len(payload)+3)/4 + 40
	for _, limit := range []string{"session", "project_daily", "max_tpm", "max_tpd"} {
		t.Run(limit, func(t *testing.T) {
			started := make(chan struct{})
			var calls atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.(http.Flusher).Flush()
					close(started)
					<-r.Context().Done()
					return
				}
				fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
			}))
			defer upstream.Close()
			srv, store, _ := newTestServer(t, "", upstream.URL, 10000)
			wantRejected := http.StatusTooManyRequests
			pCfg := srv.cfg.Providers["openai"]
			switch limit {
			case "session":
				srv.cfg.Budgets.Session.MaxTokens = int64(estimate)
			case "project_daily":
				srv.cfg.Budgets.ProjectDaily.MaxTokens = int64(estimate)
			case "max_tpm":
				pCfg.MaxTPM = estimate
				wantRejected = http.StatusBadGateway
			case "max_tpd":
				pCfg.MaxTPD = estimate
				wantRejected = http.StatusBadGateway
			}
			srv.cfg.Providers["openai"] = pCfg
			srv.guard = budget.NewGuard(store, srv.cfg.Budgets)
			run := func(ctx context.Context) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(payload)).WithContext(ctx)
				res := httptest.NewRecorder()
				srv.Handler().ServeHTTP(res, req)
				return res
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				run(ctx)
			}()
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("first attempt did not reach upstream")
			}
			if res := run(context.Background()); res.Code != wantRejected {
				t.Fatalf("second request status = %d, want %d, body %s", res.Code, wantRejected, res.Body)
			}
			cancel()
			<-done
			if res := run(context.Background()); res.Code != http.StatusOK {
				t.Fatalf("cancellation should restore headroom, got %d: %s", res.Code, res.Body)
			}
			usage, err := store.GetBudgetUsage(context.Background(), "session", "default", 0)
			if err != nil || usage.TotalTokens != int64(estimate) || usage.RequestCount != 1 {
				t.Fatalf("missing usage should charge exactly the successful estimate: %+v, %v", usage, err)
			}
			if res := run(context.Background()); res.Code != wantRejected || calls.Load() != 2 {
				t.Fatalf("missing usage should consume headroom, got %d and %d upstream calls", res.Code, calls.Load())
			}
			var pending int
			if err := store.DB().QueryRow("SELECT COUNT(*) FROM budget_reservations").Scan(&pending); err != nil || pending != 0 {
				t.Fatalf("reservations left after requests finished: %d, %v", pending, err)
			}
		})
	}
}

func TestTokenQuotaTPMAndTPDEnforcement(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tr := NewProviderTracker()
	tr.now = func() time.Time { return now }

	pCfg := config.ProviderConfig{MaxTPM: 100, MaxTPD: 150}
	if ok, reason := tr.ReserveAttempt("groq", pCfg); !ok {
		t.Fatalf("expected initial attempt ok, got %q", reason)
	}
	tr.RecordTokenUsage("groq", 100, now)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); ok || reason != "max_tpm" {
		t.Fatalf("expected max_tpm, got ok=%v reason=%q", ok, reason)
	}

	// Advance 61s -> minute window clears, still under 150 TPD.
	now = now.Add(61 * time.Second)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); !ok {
		t.Fatalf("expected attempt ok after minute window, got %q", reason)
	}
	tr.RecordTokenUsage("groq", 50, now)
	if ok, reason := tr.ReserveAttempt("groq", pCfg); ok || reason != "max_tpd" {
		t.Fatalf("expected max_tpd, got ok=%v reason=%q", ok, reason)
	}

	snap := tr.StatusSnapshot(map[string]config.ProviderConfig{"groq": pCfg})
	if snap["groq"].DayTokens != 150 || snap["groq"].DayHeadroomPct == nil || *snap["groq"].DayHeadroomPct != 0 {
		t.Fatalf("unexpected snapshot: %+v", snap["groq"])
	}
}

func TestRateLimitHeaderProactiveBlockAndRecovery(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tr := NewProviderTracker()
	tr.now = func() time.Time { return now }

	hdr := http.Header{}
	hdr.Set("x-ratelimit-remaining-tokens", "0")
	hdr.Set("x-ratelimit-reset-tokens", "30s")
	tr.UpdateRateLimitHeaders("groq", hdr, now)

	if ok, reason := tr.ReserveAttempt("groq", config.ProviderConfig{}); ok || reason != "header_token_limit" {
		t.Fatalf("expected header_token_limit, got ok=%v reason=%q", ok, reason)
	}
	snap := tr.StatusSnapshot(map[string]config.ProviderConfig{"groq": {}})
	if snap["groq"].RemainingTokensHeader == nil || *snap["groq"].RemainingTokensHeader != 0 {
		t.Fatalf("expected RemainingTokensHeader=0, got %+v", snap["groq"])
	}

	// Advance past reset window -> recovers.
	now = now.Add(31 * time.Second)
	if ok, reason := tr.ReserveAttempt("groq", config.ProviderConfig{}); !ok {
		t.Fatalf("expected recovery after reset, got %q", reason)
	}
}

func TestMetricsSummaryZeroCostTokensPct(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "metrics.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "r1", TsUTC: 100, PromptTokens: 60, CompletionTokens: 20, EstimatedCostUSD: 0,
	})
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "r2", TsUTC: 101, PromptTokens: 15, CompletionTokens: 5, EstimatedCostUSD: 0.01,
	})

	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if sum.ZeroCostTokens != 80 || sum.ZeroCostTokensPct != 80.0 {
		t.Fatalf("expected 80 zero-cost tokens (80%%), got %d (%.2f%%)", sum.ZeroCostTokens, sum.ZeroCostTokensPct)
	}
}

func TestGetProviderStats(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	ctx := context.Background()
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "s1", TsUTC: 100, RoutedProvider: "groq", StatusCode: 200, PromptTokens: 40, CompletionTokens: 10, TotalMs: 300,
	})
	_ = store.InsertRequestLog(ctx, storage.RequestLog{
		ID: "s2", TsUTC: 101, RoutedProvider: "groq", StatusCode: 429, PromptTokens: 0, CompletionTokens: 0, TotalMs: 100,
	})

	stats, err := store.GetProviderStats(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Provider != "groq" || stats[0].Requests != 2 || stats[0].ErrorRequests != 1 || stats[0].TotalTokens != 50 {
		t.Fatalf("unexpected provider stats: %+v", stats)
	}
}
