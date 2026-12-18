package proxy

import (
	"context"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// MarkModelStale places provider/model in the 24-hour stale quarantine.
func (t *ProviderTracker) MarkModelStale(provider, model string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now().UTC()
	st := t.modelStateLocked(provider, model)
	st.stale = true
	until := now.Add(staleCooldown)
	if until.After(st.cooldownUntil) {
		st.cooldownUntil = until
	}
}

// EvaluateAndDemoteModels marks models stale when enough evaluation runs exist
// and their pass rate falls below the requested threshold.
func EvaluateAndDemoteModels(ctx context.Context, store *storage.Store, tracker *ProviderTracker, cfg *config.Config, minRuns int64, minPassRate float64) ([]string, error) {
	if store == nil || tracker == nil {
		return nil, nil
	}
	if minRuns <= 0 {
		minRuns = 5
	}
	if minPassRate <= 0 {
		minPassRate = 0.50
	}

	summaries, err := store.GetEvalSummary(ctx, 0)
	if err != nil {
		return nil, err
	}
	var demoted []string
	for _, s := range summaries {
		if s.Runs < minRuns || s.PassRate >= minPassRate {
			continue
		}
		provider, model, found := strings.Cut(s.Model, ":")
		if !found {
			provider, model = "", s.Model
		}
		tracker.MarkModelStale(provider, model)
		if !found && cfg != nil {
			for _, attestedProvider := range cfg.FreeCloud.AttestedProviders {
				for _, attestedModel := range attestedProvider.Models {
					if attestedModel == s.Model {
						tracker.MarkModelStale(attestedProvider.Name, s.Model)
					}
				}
			}
		}
		demoted = append(demoted, s.Model)
	}
	return demoted, nil
}

// StartStewardLoop periodically evaluates model quality until ctx is canceled.
func StartStewardLoop(ctx context.Context, interval time.Duration, s *Server) {
	if s == nil {
		return
	}
	if interval <= 0 {
		interval = 6 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = EvaluateAndDemoteModels(ctx, s.store, s.tracker, s.snapshot().cfg, 5, 0.50)
			}
		}
	}()
}
