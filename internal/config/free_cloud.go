package config

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const openRouterKeyEnv = "OPENROUTER_API_KEY"
const geminiKeyEnv = "GEMINI_API_KEY"
const geminiOAuthCredential = "GEMINI_READONLY_OAUTH"

var openRouterFreeModel = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._-]*:free$`)

type AttestedFreeProviderConfig struct {
	Name                string   `yaml:"name"`
	BaseURL             string   `yaml:"base_url"`
	APIKeyEnv           string   `yaml:"api_key_env"`
	NoBillingAttested   bool     `yaml:"no_billing_attested"`
	TrialExpiresAt      string   `yaml:"trial_expires_at"`
	ExcludeFromFreePool bool     `yaml:"exclude_from_free_pool"`
	Models              []string `yaml:"models"`
	Tasks               []string `yaml:"tasks"`
}

type AdaptiveRoutingConfig struct {
	Enabled          bool     `yaml:"enabled"`
	ProfileVersion   string   `yaml:"profile_version"`
	CanaryTasks      []string `yaml:"canary_tasks"`
	PromotedTasks    []string `yaml:"promoted_tasks"`
	RollbackToStatic bool     `yaml:"rollback_to_static"`
	MinSamples       int      `yaml:"min_samples"`
	MaxFallbackRate  float64  `yaml:"max_fallback_rate"`
	MaxErrorRate     float64  `yaml:"max_error_rate"`
	ExplorePct       float64  `yaml:"explore_pct"`
}

// IsTrialExpired reports whether the configured expiry has been reached.
func (p AttestedFreeProviderConfig) IsTrialExpired(now time.Time) bool {
	if p.TrialExpiresAt == "" {
		return false
	}
	expiry, err := parseTrialExpiry(p.TrialExpiresAt)
	return err != nil || !now.Before(expiry)
}

func parseTrialExpiry(value string) (time.Time, error) {
	if expiry, err := time.Parse(time.RFC3339, value); err == nil {
		return expiry, nil
	}
	return time.Parse(time.DateOnly, value)
}

type FreeCloudConfig struct {
	OpenRouterModel          string                       `yaml:"openrouter_model"`
	OpenRouterClassifyModels []string                     `yaml:"openrouter_classify_models"`
	VerifiedOnly             bool                         `yaml:"verified_only"`
	Automatic                bool                         `yaml:"automatic"`
	OpenRouterTaskModels     map[string][]string          `yaml:"openrouter_task_models"`
	GeminiProject            string                       `yaml:"gemini_project"`
	GeminiNoBillingAttested  bool                         `yaml:"gemini_no_billing_attested"`
	GeminiModels             []string                     `yaml:"gemini_models"`
	AttestedProviders        []AttestedFreeProviderConfig `yaml:"attested_providers"`
	AdaptiveRouting          AdaptiveRoutingConfig        `yaml:"adaptive_routing"`
}

var googleProjectID = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)

func (c FreeCloudConfig) validateGemini() error {
	if c.GeminiProject == "" {
		return nil
	}
	if (!c.VerifiedOnly && !c.GeminiNoBillingAttested) || !googleProjectID.MatchString(c.GeminiProject) {
		return fmt.Errorf("guarded Gemini requires verified_only (or gemini_no_billing_attested) and a valid gemini_project ID")
	}
	return nil
}

func (c FreeCloudConfig) validateAttestedProviders() error {
	for i, p := range c.AttestedProviders {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("attested_providers[%d]: name is required", i)
		}
		if !p.NoBillingAttested {
			return fmt.Errorf("attested_providers[%d] (%s): no_billing_attested must be true", i, p.Name)
		}
		if p.TrialExpiresAt != "" {
			if _, err := parseTrialExpiry(p.TrialExpiresAt); err != nil {
				return fmt.Errorf("attested_providers[%d] (%s): trial_expires_at must be RFC3339 or YYYY-MM-DD", i, p.Name)
			}
		}
		u, err := url.Parse(strings.TrimSpace(p.BaseURL))
		if err != nil || u.Host == "" {
			return fmt.Errorf("attested_providers[%d] (%s): valid base_url is required", i, p.Name)
		}
		host := strings.ToLower(u.Hostname())
		isLoopback := host == "127.0.0.1" || host == "localhost"
		if u.Scheme != "https" && !(u.Scheme == "http" && isLoopback) {
			return fmt.Errorf("attested_providers[%d] (%s): base_url must use https (or http on loopback)", i, p.Name)
		}
		if strings.TrimSpace(p.APIKeyEnv) == "" {
			return fmt.Errorf("attested_providers[%d] (%s): api_key_env is required", i, p.Name)
		}
		if len(p.Models) == 0 {
			return fmt.Errorf("attested_providers[%d] (%s): at least one model is required", i, p.Name)
		}
	}
	return nil
}

func (c FreeCloudConfig) HasTaskModel(task string) bool {
	if c.GeminiNoBillingAttested {
		return true
	}
	for _, p := range c.AttestedProviders {
		if len(p.Tasks) == 0 || slices.Contains(p.Tasks, task) {
			return true
		}
	}
	return (task == "classify" && c.GeminiProject != "") || len(c.TaskModels(task)) > 0
}

func (c FreeCloudConfig) TaskModels(task string) []string {
	if models := c.OpenRouterTaskModels[task]; len(models) > 0 {
		return models
	}
	if task == "classify" {
		return c.ClassifyModels()
	}
	return nil
}

func (c FreeCloudConfig) ClassifyModels() []string {
	if len(c.OpenRouterClassifyModels) > 0 {
		return c.OpenRouterClassifyModels
	}
	if c.OpenRouterModel != "" {
		return []string{c.OpenRouterModel}
	}
	return nil
}

func IsOpenRouterFreeModel(model string) bool {
	return openRouterFreeModel.MatchString(model)
}

func (c *Config) ResolveOpenRouterKey() string {
	return c.resolveKey(openRouterKeyEnv)
}

func (c *Config) ResolveGeminiFreeKey() string {
	return c.resolveKey(geminiKeyEnv)
}

func (c *Config) GeminiReadOnlyOAuth() string {
	return c.desktopKeys[geminiOAuthCredential]
}

func (c *Config) ResolveProviderKey(envName string) string {
	return c.resolveKey(envName)
}
