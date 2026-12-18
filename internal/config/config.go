package config

import (
	"crypto/subtle"
	"fmt"
	"math"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config represents the root configuration for the LLM router proxy.
type Config struct {
	Server      ServerConfig              `yaml:"server"`
	Providers   map[string]ProviderConfig `yaml:"providers"`
	FreeCloud   FreeCloudConfig           `yaml:"free_cloud"`
	Routing     RoutingConfig             `yaml:"routing"`
	Cache       CacheConfig               `yaml:"cache"`
	Compression CompressionConfig         `yaml:"compression"`
	Budgets     BudgetsConfig             `yaml:"budgets"`
	Telemetry   TelemetryConfig           `yaml:"telemetry"`
	VirtualKeys []VirtualKeyConfig        `yaml:"virtual_keys"`
	desktopKeys map[string]string
}

// VirtualKeyConfig defines a scoped client key with optional budget overrides.
type VirtualKeyConfig struct {
	Key              string  `yaml:"key"`
	ClientID         string  `yaml:"client_id"`
	ProjectID        string  `yaml:"project_id"`
	MaxSessionTokens int64   `yaml:"max_session_tokens"`
	MaxDailyTokens   int64   `yaml:"max_daily_tokens"`
	MaxDailyCostUSD  float64 `yaml:"max_daily_cost_usd"`
}

// ResolveVirtualKey matches token against configured virtual keys in constant time.
func (c *Config) ResolveVirtualKey(token string) (VirtualKeyConfig, bool) {
	if c == nil || token == "" {
		return VirtualKeyConfig{}, false
	}
	for _, vk := range c.VirtualKeys {
		if vk.Key == "" {
			continue
		}
		if len(token) == len(vk.Key) && subtle.ConstantTimeCompare([]byte(token), []byte(vk.Key)) == 1 {
			return vk, true
		}
	}
	return VirtualKeyConfig{}, false
}

type CompressionConfig struct {
	Enabled               bool `yaml:"enabled"`
	KeepRecentMessages    int  `yaml:"keep_recent_messages"`
	MinToolResultChars    int  `yaml:"min_tool_result_chars"`
	HeadChars             int  `yaml:"head_chars"`
	TailChars             int  `yaml:"tail_chars"`
	AnthropicCacheControl bool `yaml:"anthropic_cache_control"`
}

type ServerConfig struct {
	Host                string `yaml:"host"`
	Port                int    `yaml:"port"`
	ConnectTimeoutMs    int    `yaml:"connect_timeout_ms"`
	FirstByteTimeoutMs  int    `yaml:"first_byte_timeout_ms"`
	MaxFallbackAttempts int    `yaml:"max_fallback_attempts"`
}

const DefaultMaxFallbackAttempts = 4

type ProviderConfig struct {
	Enabled      bool                    `yaml:"enabled"`
	Type         string                  `yaml:"type"`
	BaseURL      string                  `yaml:"base_url"`
	APIKeyEnv    string                  `yaml:"api_key_env"`
	MaxRPM       int                     `yaml:"max_rpm"`
	MaxRPD       int                     `yaml:"max_rpd"`
	MaxTPM       int                     `yaml:"max_tpm"`
	MaxTPD       int                     `yaml:"max_tpd"`
	PricingPer1M map[string]ModelPricing `yaml:"pricing_per_1m"`
}

type ModelPricing struct {
	Input       float64 `yaml:"input"`
	Output      float64 `yaml:"output"`
	CachedInput float64 `yaml:"cached_input"`
}

type RoutingConfig struct {
	DefaultTarget  string               `yaml:"default_target"`
	NeverDowngrade NeverDowngradeConfig `yaml:"never_downgrade"`
	Rules          []RoutingRule        `yaml:"rules"`
}

type NeverDowngradeConfig struct {
	Headers                    map[string]string `yaml:"headers"`
	ModelAliases               []string          `yaml:"model_aliases"`
	WhenReasoningParamsPresent bool              `yaml:"when_reasoning_params_present"`
}

type RoutingRule struct {
	Name          string    `yaml:"name"`
	Match         MatchRule `yaml:"match"`
	Target        string    `yaml:"target"`
	FallbackChain []string  `yaml:"fallback_chain"`
	SemanticCache bool      `yaml:"semantic_cache"`
}

type MatchRule struct {
	Headers            map[string][]string `yaml:"headers"`
	ModelAlias         string              `yaml:"model_alias"`
	MaxEstimatedTokens int                 `yaml:"max_estimated_tokens"`
	SystemPromptRegex  string              `yaml:"system_prompt_regex"`
	HasTools           *bool               `yaml:"has_tools"`
}

type CacheConfig struct {
	L1Exact    L1CacheConfig `yaml:"l1_exact"`
	L2Semantic L2CacheConfig `yaml:"l2_semantic"`
}

type L1CacheConfig struct {
	Enabled              bool `yaml:"enabled"`
	TTLSeconds           int  `yaml:"ttl_seconds"`
	MaxEntries           int  `yaml:"max_entries"`
	RequireDeterministic bool `yaml:"require_deterministic"`
}

type L2CacheConfig struct {
	Enabled             bool    `yaml:"enabled"`
	EmbeddingProvider   string  `yaml:"embedding_provider"`
	SimilarityThreshold float64 `yaml:"similarity_threshold"`
	TTLSeconds          int     `yaml:"ttl_seconds"`
	MaxCandidates       int     `yaml:"max_candidates"`
}

type BudgetsConfig struct {
	Session         BudgetScopeConfig `yaml:"session"`
	ProjectDaily    BudgetScopeConfig `yaml:"project_daily"`
	AlertWebhookURL string            `yaml:"alert_webhook_url"`
}

type BudgetScopeConfig struct {
	MaxTokens       int64   `yaml:"max_tokens"`
	MaxCostUSD      float64 `yaml:"max_cost_usd"`
	SoftWarnPct     float64 `yaml:"soft_warn_pct"`
	HardAction      string  `yaml:"hard_action"`
	DowngradeTarget string  `yaml:"downgrade_target"`
}

type TelemetryConfig struct {
	SQLitePath           string       `yaml:"sqlite_path"`
	JSONLPath            string       `yaml:"jsonl_path"`
	OTLPEndpoint         string       `yaml:"otlp_endpoint"`
	BaselinePricingPer1M ModelPricing `yaml:"baseline_pricing_per_1m"`
}

// Load reads a YAML configuration file, applies defaults, and validates fields.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml config %q: %w", path, err)
	}

	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Host == "" {
		c.Server.Host = "127.0.0.1"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 8787
	}
	if c.Server.ConnectTimeoutMs <= 0 {
		c.Server.ConnectTimeoutMs = 5000
	}
	if c.Server.FirstByteTimeoutMs <= 0 {
		c.Server.FirstByteTimeoutMs = 30000
	}
	if c.Server.MaxFallbackAttempts <= 0 {
		c.Server.MaxFallbackAttempts = DefaultMaxFallbackAttempts
	}
	if c.Telemetry.SQLitePath == "" {
		c.Telemetry.SQLitePath = "./data/router.db"
	}
	if c.Telemetry.JSONLPath == "" {
		c.Telemetry.JSONLPath = "./data/telemetry.jsonl"
	}
	applyBudgetDefaults(&c.Budgets.Session)
	applyBudgetDefaults(&c.Budgets.ProjectDaily)
	if c.Compression.KeepRecentMessages <= 0 {
		c.Compression.KeepRecentMessages = 6
	}
	if c.Compression.MinToolResultChars <= 0 {
		c.Compression.MinToolResultChars = 4000
	}
	if c.Compression.HeadChars <= 0 {
		c.Compression.HeadChars = 800
	}
	if c.Compression.TailChars <= 0 {
		c.Compression.TailChars = 800
	}
}

func applyBudgetDefaults(b *BudgetScopeConfig) {
	if b.SoftWarnPct <= 0 {
		b.SoftWarnPct = 0.80
	}
	if b.HardAction == "" {
		b.HardAction = "block"
	}
}

// Validate checks required configuration fields and invariants.
func (c *Config) Validate() error {
	pricing := c.Telemetry.BaselinePricingPer1M
	for _, rate := range []float64{pricing.Input, pricing.Output, pricing.CachedInput} {
		if rate < 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
			return fmt.Errorf("telemetry.baseline_pricing_per_1m rates must be finite and non-negative")
		}
	}
	if err := c.FreeCloud.validateGemini(); err != nil {
		return err
	}
	if err := c.FreeCloud.validateAttestedProviders(); err != nil {
		return err
	}
	if c.FreeCloud.Automatic && !c.FreeCloud.VerifiedOnly {
		return fmt.Errorf("free_cloud.automatic requires verified_only")
	}
	for task, models := range c.FreeCloud.OpenRouterTaskModels {
		switch task {
		case "classify":
			if len(c.FreeCloud.ClassifyModels()) > 0 {
				return fmt.Errorf("free_cloud: classifier models configured twice")
			}
		case "summarize", "extract":
		default:
			return fmt.Errorf("free_cloud: unsupported task %q", task)
		}
		if err := validateFreeModels(models); err != nil {
			return err
		}
	}
	if c.FreeCloud.OpenRouterModel != "" && len(c.FreeCloud.OpenRouterClassifyModels) > 0 {
		return fmt.Errorf("free_cloud: configure openrouter_model or openrouter_classify_models, not both")
	}
	if err := validateFreeModels(c.FreeCloud.ClassifyModels()); err != nil {
		return err
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server.port %d: must be between 1 and 65535", c.Server.Port)
	}
	if len(c.Providers) == 0 {
		return fmt.Errorf("providers must not be empty")
	}
	for name, p := range c.Providers {
		if strings.TrimSpace(p.BaseURL) == "" {
			return fmt.Errorf("provider %q: base_url is required", name)
		}
		if strings.TrimSpace(p.Type) == "" {
			return fmt.Errorf("provider %q: type is required", name)
		}
	}
	if err := validateBudgetScope("budgets.session", c.Budgets.Session); err != nil {
		return err
	}
	if err := validateBudgetScope("budgets.project_daily", c.Budgets.ProjectDaily); err != nil {
		return err
	}
	return nil
}

func validateFreeModels(models []string) error {
	seen := make(map[string]bool, len(models))
	for _, model := range models {
		if !IsOpenRouterFreeModel(model) || seen[model] {
			return fmt.Errorf("free_cloud models must be distinct pinned OpenRouter :free models")
		}
		seen[model] = true
	}
	return nil
}

func validateBudgetScope(name string, b BudgetScopeConfig) error {
	switch b.HardAction {
	case "block", "downgrade":
	default:
		return fmt.Errorf("%s.hard_action %q: must be 'block' or 'downgrade'", name, b.HardAction)
	}
	if b.SoftWarnPct < 0 || b.SoftWarnPct > 1 {
		return fmt.Errorf("%s.soft_warn_pct %.2f: must be between 0 and 1", name, b.SoftWarnPct)
	}
	if b.HardAction == "downgrade" && strings.TrimSpace(b.DowngradeTarget) == "" {
		return fmt.Errorf("%s.downgrade_target is required when hard_action is 'downgrade'", name)
	}
	return nil
}

// ResolveAPIKey prefers the provider's environment variable over its desktop credential.
func (c *Config) ResolveAPIKey(providerName string) string {
	p, ok := c.Providers[providerName]
	if !ok || p.APIKeyEnv == "" {
		return ""
	}
	return c.resolveKey(p.APIKeyEnv)
}

func (c *Config) resolveKey(name string) string {
	if key := os.Getenv(name); key != "" {
		return key
	}
	return c.desktopKeys[name]
}

// LookupPricing returns the model pricing if configured for the provider and model.
func (c *Config) LookupPricing(providerName, model string) (ModelPricing, bool) {
	p, ok := c.Providers[providerName]
	if !ok || p.PricingPer1M == nil {
		return ModelPricing{}, false
	}
	if pricing, exists := p.PricingPer1M[model]; exists {
		return pricing, true
	}
	return ModelPricing{}, false
}
