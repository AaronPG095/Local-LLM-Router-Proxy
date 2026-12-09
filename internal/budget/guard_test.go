package budget

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestGuardReservesBothScopesConcurrently(t *testing.T) {
	for _, scope := range []string{"session", "project_daily"} {
		t.Run(scope, func(t *testing.T) {
			store, err := storage.Open(filepath.Join(t.TempDir(), "router.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			caps := config.BudgetsConfig{Session: config.BudgetScopeConfig{MaxTokens: 50},
				ProjectDaily: config.BudgetScopeConfig{MaxCostUSD: .5}}
			guard := NewGuard(store, caps)
			ctx := context.Background()
			type reservation struct{ id, project, session string }
			var wg sync.WaitGroup
			accepted := make(chan reservation, 12)
			for i := range cap(accepted) {
				wg.Add(1)
				go func() {
					defer wg.Done()
					id := fmt.Sprint(i)
					project, session := id, id
					if scope == "session" {
						session = "shared"
					} else {
						project = "shared"
					}
					decision, err := guard.Reserve(ctx, id, project, session, 25, .25, false)
					if err != nil {
						t.Error(err)
					} else if decision.Allowed {
						accepted <- reservation{id, project, session}
					} else if decision.Action != "block" {
						t.Errorf("expected block, got %+v", decision)
					}
				}()
			}
			wg.Wait()
			close(accepted)
			if len(accepted) != 2 {
				t.Fatalf("admitted %d reservations, want 2", len(accepted))
			}
			for res := range accepted {
				if err := guard.Settle(ctx, res.id, res.project, res.session, 0, 0); err != nil {
					t.Fatal(err)
				}
				next, err := guard.Reserve(ctx, res.id+"-replacement", res.project, res.session, 25, .25, false)
				if err != nil || !next.Allowed {
					t.Fatalf("cancellation should restore headroom: %+v, %v", next, err)
				}
			}
		})
	}
}

func TestGuardReservationDowngrade(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "router.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	guard := NewGuard(store, config.BudgetsConfig{
		Session:      config.BudgetScopeConfig{MaxTokens: 50, HardAction: "downgrade", DowngradeTarget: "ollama:small"},
		ProjectDaily: config.BudgetScopeConfig{MaxTokens: 100},
	})
	ctx := context.Background()
	decision, err := guard.Reserve(ctx, "frontier", "p", "s", 51, 0, true)
	if err != nil || decision.Allowed || decision.Action != "block" {
		t.Fatalf("expected frontier block: %+v, %v", decision, err)
	}
	decision, err = guard.Reserve(ctx, "routine", "p", "s", 51, 0, false)
	if err != nil || decision.Allowed || decision.Action != "downgrade" || decision.DowngradeTarget != "ollama:small" {
		t.Fatalf("expected downgrade without reservation: %+v, %v", decision, err)
	}
	decision, err = guard.ReserveForTarget(ctx, "routine", "p", "s", 51, 0, false, "ollama:small")
	if err != nil || !decision.Allowed {
		t.Fatalf("expected the downgrade target to reserve: %+v, %v", decision, err)
	}
	decision, err = guard.ReserveForTarget(ctx, "blocked", "p", "s", 50, 0, false, "ollama:small")
	if err != nil || decision.Allowed || decision.Action != "block" {
		t.Fatalf("expected the project cap to block the downgrade target: %+v, %v", decision, err)
	}
}

func TestBudgetGuardThresholdsAndNeverDowngrade(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "router.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	guard := NewGuard(store, config.BudgetsConfig{
		Session: config.BudgetScopeConfig{
			MaxTokens:       1000,
			MaxCostUSD:      1.00,
			SoftWarnPct:     0.80,
			HardAction:      "downgrade",
			DowngradeTarget: "ollama:qwen2.5-coder:7b",
		},
		ProjectDaily: config.BudgetScopeConfig{
			MaxTokens:   5000,
			MaxCostUSD:  5.00,
			SoftWarnPct: 0.80,
			HardAction:  "block",
		},
	})

	ctx := context.Background()

	// Under soft warn
	d, err := guard.Check(ctx, "p1", "s1", false)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Allowed || d.SoftWarn || d.Action != "allow" {
		t.Fatalf("unexpected initial decision: %+v", d)
	}

	// Hit soft warn (>= 80%)
	if err := guard.Record(ctx, "p1", "s1", 850, 0.10); err != nil {
		t.Fatal(err)
	}
	d, err = guard.Check(ctx, "p1", "s1", false)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Allowed || !d.SoftWarn || d.WarningMsg == "" {
		t.Fatalf("expected soft warn decision, got %+v", d)
	}

	// Exceed session cap (>= 100%) with neverDowngrade=false -> downgrade
	if err := guard.Record(ctx, "p1", "s1", 200, 0.05); err != nil {
		t.Fatal(err)
	}
	d, err = guard.Check(ctx, "p1", "s1", false)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Allowed || d.Action != "downgrade" || d.DowngradeTarget != "ollama:qwen2.5-coder:7b" {
		t.Fatalf("expected downgrade decision, got %+v", d)
	}

	// Exceed session cap with neverDowngrade=true -> MUST hard block, never silently downgrade
	d, err = guard.Check(ctx, "p1", "s1", true)
	if err != nil {
		t.Fatal(err)
	}
	if d.Allowed || d.Action != "block" {
		t.Fatalf("expected hard block when neverDowngrade=true, got %+v", d)
	}
}
