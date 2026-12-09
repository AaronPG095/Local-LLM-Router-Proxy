package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestDoctorLoopbackDiagnostics(t *testing.T) {
	const secret = "doctor-fixture-secret"
	t.Setenv("DOCTOR_PRESENT_KEY", secret)
	t.Setenv("DOCTOR_MISSING_KEY", "")
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("doctor sent authorization on a probe")
		}
		switch r.URL.Path {
		case "/metrics/summary":
			_, _ = w.Write([]byte(`{"provider_health":{
				"ready":{"day_requests":2,"max_rpd":10,"day_headroom_pct":80},
				"cooling":{"cooling_down":true,"cooldown_remaining_sec":5},
				"blocked":{"billing_blocked":true},
				"limited":{"minute_tokens":100,"max_tpm":100},
				"stale":{"stale_models":["model"]}
			}}`))
		case "/api/version":
			_, _ = w.Write([]byte(`{"version":"fixture"}`))
		case "/compatible/v1/models":
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer fixture.Close()
	u, _ := url.Parse(fixture.URL)
	port, _ := strconv.Atoi(u.Port())
	cfg := &config.Config{
		Server: config.ServerConfig{Host: u.Hostname(), Port: port},
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: fixture.URL + "/unavailable/v1"},
		},
		Routing: config.RoutingConfig{DefaultTarget: "ollama:local-model"},
	}
	want := map[string]string{
		"ready": "eligible", "missing": "missing_key", "subq": "excluded_from_free_pool",
		"paid": "not_attested", "ollama": "not_attested", "blocked": "billing_blocked",
		"cooling": "cooldown", "limited": "max_tpm", "stale": "no_available_models",
	}
	for name := range want {
		if name == "ollama" {
			continue
		}
		cfg.Providers[name] = config.ProviderConfig{BaseURL: "https://example.invalid", APIKeyEnv: "DOCTOR_PRESENT_KEY"}
		if name == "paid" {
			continue
		}
		p := config.AttestedFreeProviderConfig{Name: name, NoBillingAttested: true, Models: []string{"model"}, APIKeyEnv: "DOCTOR_PRESENT_KEY", ExcludeFromFreePool: name == "subq"}
		if name == "missing" {
			p.APIKeyEnv = "DOCTOR_MISSING_KEY"
		}
		cfg.FreeCloud.AttestedProviders = append(cfg.FreeCloud.AttestedProviders, p)
	}

	report := Doctor(context.Background(), cfg)
	if !report.LiveHealthAvailable || len(report.Providers) != len(want) {
		t.Fatalf("unexpected report: %+v", report)
	}
	if fallback := report.LocalFallback; fallback.Provider != "ollama" || fallback.Model != "local-model" || fallback.Ready || fallback.Reason != "local_unreachable" {
		t.Errorf("unexpected local fallback: %+v", fallback)
	}
	for _, p := range report.Providers {
		if p.Reason != want[p.Name] || p.FreePoolEligible != (p.Reason == "eligible") || p.CredentialPresent != (p.Name != "missing" && p.Name != "ollama") {
			t.Errorf("unexpected diagnostics: %+v", p)
		}
		if p.Name == "ready" && (p.Health == nil || p.Health.DayHeadroomPct == nil || *p.Health.DayHeadroomPct != 80) {
			t.Errorf("missing quota headroom: %+v", p.Health)
		}
	}
	encoded, err := json.Marshal(report)
	if err != nil || strings.Contains(string(encoded), secret) {
		t.Fatal("doctor JSON failed or contained a secret")
	}

	cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: fixture.URL + "/v1"}
	cfg.Server.Host = "example.invalid"
	report = Doctor(context.Background(), cfg)
	if report.LiveHealthAvailable || !report.LocalFallback.Ready {
		t.Errorf("expected static diagnostics and a reachable local fallback: %+v", report)
	}

	cfg.Providers["ollama"] = config.ProviderConfig{Type: "openai_compatible", BaseURL: fixture.URL + "/compatible/v1"}
	report = Doctor(context.Background(), cfg)
	if !report.LocalFallback.Ready {
		t.Errorf("expected a reachable OpenAI-compatible fallback: %+v", report.LocalFallback)
	}
}
