package proxy

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

type DoctorReport struct {
	LiveHealthAvailable bool                `json:"live_health_available"`
	Error               string              `json:"error,omitempty"`
	Providers           []DoctorProvider    `json:"providers"`
	LocalFallback       DoctorLocalFallback `json:"local_fallback"`
}

// ReadyForStrict reports whether every doctor check passed without warnings or errors.
func (r DoctorReport) ReadyForStrict() bool {
	if r.Error != "" || !r.LocalFallback.Ready {
		return false
	}
	for _, provider := range r.Providers {
		if provider.Status != "ok" || provider.Error != "" {
			return false
		}
	}
	return true
}

type DoctorProvider struct {
	Status            string          `json:"status"`
	Error             string          `json:"error,omitempty"`
	Name              string          `json:"name"`
	CredentialPresent bool            `json:"credential_present"`
	FreePoolEligible  bool            `json:"free_pool_eligible"`
	Reason            string          `json:"reason"`
	Health            *ProviderHealth `json:"health,omitempty"`
}

type DoctorLocalFallback struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Ready    bool   `json:"ready"`
	Reason   string `json:"reason"`
}

// Doctor evaluates configured pool membership and reads health from the local daemon when available.
func Doctor(ctx context.Context, cfg *config.Config) DoctorReport {
	client := newLoopbackClient(&http.Transport{}, net.Dialer{})
	client.Timeout = 2 * time.Second
	defer client.CloseIdleConnections()

	return buildDoctorReport(cfg, doctorHealth(ctx, client, cfg.Server), func(baseURL string) bool {
		probeCtx, cancel := context.WithTimeout(ctx, client.Timeout)
		defer cancel()
		baseURL = strings.TrimRight(baseURL, "/")
		for _, endpoint := range []string{
			strings.TrimSuffix(baseURL, "/v1") + "/api/version",
			baseURL + "/models",
		} {
			if resp := doctorGet(probeCtx, client, endpoint); resp != nil {
				resp.Body.Close()
				return true
			}
		}
		return false
	})
}

// BuildDoctorReport evaluates pool eligibility with an optional tracker and local reachability check.
func BuildDoctorReport(cfg *config.Config, tracker *ProviderTracker, checkLocal func(baseURL string) bool) DoctorReport {
	var health map[string]ProviderHealth
	if tracker != nil {
		health = tracker.StatusSnapshot(cfg.Providers)
	}
	return buildDoctorReport(cfg, health, checkLocal)
}

func buildDoctorReport(cfg *config.Config, health map[string]ProviderHealth, checkLocal func(string) bool) DoctorReport {
	report := DoctorReport{
		LiveHealthAvailable: health != nil,
		Providers:           make([]DoctorProvider, 0, len(cfg.Providers)),
		LocalFallback:       DoctorLocalFallback{Reason: "local_unreachable"},
	}
	attested := make(map[string]config.AttestedFreeProviderConfig, len(cfg.FreeCloud.AttestedProviders))
	for _, provider := range cfg.FreeCloud.AttestedProviders {
		if _, exists := attested[provider.Name]; !exists {
			attested[provider.Name] = provider
		}
	}
	now := time.Now()
	if target, ok := freePoolLocalFallback(cfg); ok {
		report.LocalFallback.Provider = target.Provider
		report.LocalFallback.Model = target.Model
		if checkLocal != nil && checkLocal(cfg.Providers[target.Provider].BaseURL) {
			report.LocalFallback.Ready = true
			report.LocalFallback.Reason = "eligible"
		}
	}
	providerNames := make(map[string]struct{}, len(cfg.Providers))
	for name := range cfg.Providers {
		providerNames[name] = struct{}{}
	}
	for name := range attested {
		providerNames[name] = struct{}{}
	}
	for name := range providerNames {
		p := DoctorProvider{Name: name, CredentialPresent: cfg.ResolveAPIKey(name) != ""}
		attestation, hasAttestation := attested[name]
		if hasAttestation {
			p.CredentialPresent = cfg.ResolveProviderKey(attestation.APIKeyEnv) != ""
		}
		p.Reason = freePoolReason(attestation, p.CredentialPresent, now)
		if h, ok := health[name]; ok {
			p.Health = &h
			if p.Reason == "eligible" {
				p.Reason = doctorHealthReason(h, attestation.Models)
			}
		}
		p.FreePoolEligible = p.Reason == "eligible"
		p.Status = "warn"
		localFallback := name == "ollama" && report.LocalFallback.Ready
		if provider, ok := cfg.Providers[name]; ok && p.Reason == "not_attested" && isLoopbackBaseURL(provider.BaseURL) {
			localFallback = true
		}
		if p.FreePoolEligible || localFallback || p.Reason == "excluded_from_free_pool" {
			p.Status = "ok"
		}
		report.Providers = append(report.Providers, p)
	}
	slices.SortFunc(report.Providers, func(a, b DoctorProvider) int { return strings.Compare(a.Name, b.Name) })

	return report
}

func isLoopbackBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	host := strings.Trim(u.Hostname(), "[]")
	return strings.EqualFold(host, "localhost") || net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()
}

func doctorHealth(ctx context.Context, client *http.Client, server config.ServerConfig) map[string]ProviderHealth {
	host := strings.Trim(server.Host, "[]")
	switch host {
	case "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	if !strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback() {
		return nil
	}
	endpoint := url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(server.Port)), Path: "/metrics/summary"}
	resp := doctorGet(ctx, client, endpoint.String())
	if resp == nil {
		return nil
	}
	defer resp.Body.Close()
	var metrics struct {
		Health map[string]ProviderHealth `json:"provider_health"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&metrics); err != nil {
		return nil
	}
	return metrics.Health
}

func doctorGet(ctx context.Context, client *http.Client, endpoint string) *http.Response {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil
	}
	return resp
}

func doctorHealthReason(h ProviderHealth, models []string) string {
	switch {
	case h.BillingBlocked:
		return "billing_blocked"
	case h.CoolingDown:
		return "cooldown"
	case h.MaxRPM > 0 && h.MinuteRequests >= h.MaxRPM:
		return "max_rpm"
	case h.MaxRPD > 0 && h.DayRequests >= h.MaxRPD:
		return "max_rpd"
	case h.RemainingTokensHeader != nil && *h.RemainingTokensHeader <= 0:
		return "header_token_limit"
	case h.MaxTPM > 0 && h.MinuteTokens >= h.MaxTPM:
		return "max_tpm"
	case h.MaxTPD > 0 && h.DayTokens >= h.MaxTPD:
		return "max_tpd"
	}
	for _, model := range models {
		if !slices.Contains(h.StaleModels, model) {
			return "eligible"
		}
	}
	return "no_available_models"
}
