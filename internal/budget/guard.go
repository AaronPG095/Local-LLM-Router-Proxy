package budget

import (
	"context"
	"fmt"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// Decision describes the outcome of a pre-flight budget check.
type Decision struct {
	Allowed         bool
	SoftWarn        bool
	WarningMsg      string
	Action          string // "allow" | "block" | "downgrade"
	DowngradeTarget string
	BlockReason     string
}

// Guard enforces per-session and per-project-daily token and cost budgets.
type Guard struct {
	store *storage.Store
	cfg   config.BudgetsConfig
}

// NewGuard creates a budget Guard backed by SQLite storage.
func NewGuard(store *storage.Store, cfg config.BudgetsConfig) *Guard {
	return &Guard{store: store, cfg: cfg}
}

// Reserve claims estimated usage before dispatch.
func (g *Guard) Reserve(ctx context.Context, attemptID, projectID, sessionID string,
	estTokens int64, estCost float64, neverDowngrade bool,
) (Decision, error) {
	return g.ReserveForTarget(ctx, attemptID, projectID, sessionID, estTokens, estCost, neverDowngrade, "")
}

// ReserveForTarget permits a configured downgrade target to cross its own downgrade threshold.
func (g *Guard) ReserveForTarget(ctx context.Context, attemptID, projectID, sessionID string,
	estTokens int64, estCost float64, neverDowngrade bool, target string,
) (Decision, error) {
	session, daily := g.cfg.Session, g.cfg.ProjectDaily
	for _, scope := range []*config.BudgetScopeConfig{&session, &daily} {
		if !neverDowngrade && target != "" && scope.HardAction == "downgrade" && scope.DowngradeTarget == target {
			scope.MaxTokens, scope.MaxCostUSD = 0, 0
		}
	}
	reservation, err := g.store.ReserveBudget(ctx, attemptID, projectID, sessionID, estTokens, estCost,
		session.MaxTokens, session.MaxCostUSD, daily.MaxTokens, daily.MaxCostUSD, neverDowngrade)
	if err != nil {
		return Decision{}, fmt.Errorf("reserve budget: %w", err)
	}

	decision := Decision{Allowed: true, Action: "allow"}
	for _, scope := range []struct {
		name  string
		cfg   config.BudgetScopeConfig
		usage storage.BudgetUsage
	}{
		{"session", session, reservation.Session},
		{"project_daily", daily, reservation.ProjectDaily},
	} {
		ratio := usageRatio(scope.usage, scope.cfg)
		if scope.usage.Exceeds(scope.cfg.MaxTokens, scope.cfg.MaxCostUSD) {
			if scope.cfg.HardAction != "downgrade" || neverDowngrade {
				return Decision{Action: "block", BlockReason: fmt.Sprintf("%s budget would be exceeded (tokens=%d/%d, cost=$%.4f/$%.4f)",
					scope.name, scope.usage.TotalTokens, scope.cfg.MaxTokens, scope.usage.TotalCostUSD, scope.cfg.MaxCostUSD)}, nil
			}
			if decision.Action != "downgrade" {
				decision = Decision{Action: "downgrade", DowngradeTarget: scope.cfg.DowngradeTarget, SoftWarn: true,
					WarningMsg: fmt.Sprintf("%s budget would be exceeded (%.0f%%); downgrade to %s",
						scope.name, ratio*100, scope.cfg.DowngradeTarget)}
			}
		} else if decision.Action == "allow" && scope.cfg.SoftWarnPct > 0 && ratio >= scope.cfg.SoftWarnPct {
			decision.SoftWarn = true
			decision.WarningMsg = fmt.Sprintf("%s budget at %.0f%%", scope.name, ratio*100)
		}
	}
	return decision, nil
}

// Settle replaces the reservation with actual usage. The stored attempt owns its scopes.
func (g *Guard) Settle(ctx context.Context, attemptID, _, _ string, actualTokens int64, actualCost float64) error {
	return g.store.SettleBudget(ctx, attemptID, actualTokens, actualCost)
}

// Check evaluates session and project_daily budgets before forwarding a request.
// Invariant: if neverDowngrade is true, an exceeded budget with hard_action="downgrade"
// MUST still return Allowed=false, Action="block".
func (g *Guard) Check(ctx context.Context, projectID, sessionID string, neverDowngrade bool) (Decision, error) {
	if projectID == "" {
		projectID = "default"
	}
	if sessionID == "" {
		sessionID = "default"
	}

	scopes := []struct {
		scopeType string
		scopeKey  string
		window    int64
		cfg       config.BudgetScopeConfig
	}{
		{"session", sessionID, 0, g.cfg.Session},
		{"project_daily", projectID, utcDayStartMs(time.Now().UTC()), g.cfg.ProjectDaily},
	}

	decision := Decision{Allowed: true, Action: "allow"}

	for _, sc := range scopes {
		if sc.cfg.MaxTokens <= 0 && sc.cfg.MaxCostUSD <= 0 {
			continue
		}

		usage, err := g.store.GetBudgetUsage(ctx, sc.scopeType, sc.scopeKey, sc.window)
		if err != nil {
			return Decision{}, fmt.Errorf("get %s budget usage: %w", sc.scopeType, err)
		}

		maxRatio := usageRatio(usage, sc.cfg)

		if maxRatio >= 1.0 {
			if sc.cfg.HardAction == "downgrade" && !neverDowngrade {
				return Decision{
					Allowed:         true,
					SoftWarn:        true,
					WarningMsg:      fmt.Sprintf("%s budget exceeded (%.0f%%); downgraded to %s", sc.scopeType, maxRatio*100, sc.cfg.DowngradeTarget),
					Action:          "downgrade",
					DowngradeTarget: sc.cfg.DowngradeTarget,
				}, nil
			}
			return Decision{
				Allowed:     false,
				Action:      "block",
				BlockReason: fmt.Sprintf("%s budget exceeded (tokens=%d/%d, cost=$%.4f/$%.4f)", sc.scopeType, usage.TotalTokens, sc.cfg.MaxTokens, usage.TotalCostUSD, sc.cfg.MaxCostUSD),
			}, nil
		}

		if sc.cfg.SoftWarnPct > 0 && maxRatio >= sc.cfg.SoftWarnPct {
			decision.SoftWarn = true
			decision.WarningMsg = fmt.Sprintf("%s budget at %.0f%%", sc.scopeType, maxRatio*100)
			if g.cfg.AlertWebhookURL != "" {
				alert := BudgetAlert{Scope: sc.scopeType, Key: sc.scopeKey, SpentUSD: usage.TotalCostUSD, LimitUSD: sc.cfg.MaxCostUSD, Pct: maxRatio * 100}
				go func() { _ = SendWebhookAlert(context.Background(), g.cfg.AlertWebhookURL, nil, alert) }()
			}
		}
	}

	return decision, nil
}

func usageRatio(usage storage.BudgetUsage, cfg config.BudgetScopeConfig) float64 {
	var tokens, cost float64
	if cfg.MaxTokens > 0 {
		tokens = float64(usage.TotalTokens) / float64(cfg.MaxTokens)
	}
	if cfg.MaxCostUSD > 0 {
		cost = usage.TotalCostUSD / cfg.MaxCostUSD
	}
	return max(tokens, cost)
}

// Record increments both session and project_daily budget counters after a request completes.
func (g *Guard) Record(ctx context.Context, projectID, sessionID string, tokens int64, costUSD float64) error {
	if projectID == "" {
		projectID = "default"
	}
	if sessionID == "" {
		sessionID = "default"
	}
	if err := g.store.AddBudgetUsage(ctx, "session", sessionID, 0, tokens, costUSD); err != nil {
		return err
	}
	return g.store.AddBudgetUsage(ctx, "project_daily", projectID, utcDayStartMs(time.Now().UTC()), tokens, costUSD)
}

func utcDayStartMs(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).UnixMilli()
}
