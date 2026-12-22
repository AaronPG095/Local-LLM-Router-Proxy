package proxy

import (
	"context"
	"log"
	"net/http"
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

// DiscoveryReport summarizes the configured and discovered model differences.
type DiscoveryReport struct {
	Provider string
	Added    []string
	Retired  []string
	Err      error
}

// DiscoverModelsOnce discovers configured providers and quarantines models no
// longer reported by a reachable provider.
func DiscoverModelsOnce(ctx context.Context, cfg *config.Config, tracker *ProviderTracker, client *http.Client) []DiscoveryReport {
	if cfg == nil {
		return nil
	}
	reports := make([]DiscoveryReport, 0, 1+len(cfg.FreeCloud.AttestedProviders))
	if p, ok := cfg.Providers["ollama"]; ok && strings.TrimSpace(p.BaseURL) != "" {
		discovered, err := DiscoverOllamaModels(ctx, p.BaseURL, client)
		if err != nil {
			log.Printf("model discovery skipped provider=ollama: %v", err)
		} else {
			configured := make([]string, 0, len(p.PricingPer1M))
			for model := range p.PricingPer1M {
				configured = append(configured, model)
			}
			reports = append(reports, recordDiscovery("ollama", configured, discovered, tracker))
		}
	}
	for _, p := range cfg.FreeCloud.AttestedProviders {
		if strings.TrimSpace(p.BaseURL) == "" {
			continue
		}
		apiKey := cfg.ResolveProviderKey(p.APIKeyEnv)
		if apiKey == "" {
			continue
		}
		discovered, err := DiscoverOpenAIModels(ctx, p.BaseURL, apiKey, client)
		if err != nil {
			log.Printf("model discovery skipped provider=%s: %v", p.Name, err)
			continue
		}
		reports = append(reports, recordDiscovery(p.Name, p.Models, discovered, tracker))
	}
	return reports
}

func recordDiscovery(provider string, configured, discovered []string, tracker *ProviderTracker) DiscoveryReport {
	added, retired := DiffModels(configured, discovered)
	if tracker != nil {
		for _, model := range retired {
			tracker.MarkModelStale(provider, model)
		}
	}
	if len(added) > 0 || len(retired) > 0 {
		log.Printf("model discovery provider=%s added=%d retired=%d", provider, len(added), len(retired))
	}
	return DiscoveryReport{Provider: provider, Added: added, Retired: retired}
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
				cfg := s.snapshot().cfg
				DiscoverModelsOnce(ctx, cfg, s.tracker, &http.Client{Timeout: 5 * time.Second})
				if _, err := EvaluateAndDemoteModels(ctx, s.store, s.tracker, cfg, 5, 0.50); err != nil {
					log.Printf("steward evaluation failed: %v", err)
				}
			}
		}
	}()
}
