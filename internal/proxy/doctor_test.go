package proxy

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestBuildDoctorReport(t *testing.T) {
	const keyEnv = "LLRP_DOCTOR_TEST_KEY"
	const secret = "doctor-fixture-credential"
	const localURL = "http://127.0.0.1:11434/v1"
	t.Setenv(keyEnv, secret)
	t.Setenv("LLRP_DOCTOR_TEST_MISSING", "")

	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"billing": {}, "cooling": {}, "missing": {}, "subq": {},
			"ready":  {MaxRPD: 4},
			"paid":   {APIKeyEnv: keyEnv},
			"ollama": {Type: "openai_compatible", BaseURL: localURL},
		},
	}
	for _, name := range []string{"billing", "cooling", "missing", "ready", "subq"} {
		p := config.AttestedFreeProviderConfig{
			Name: name, APIKeyEnv: keyEnv, NoBillingAttested: true,
			Models: []string{"test-model"},
		}
		if name == "missing" {
			p.APIKeyEnv = "LLRP_DOCTOR_TEST_MISSING"
		}
		p.ExcludeFromFreePool = name == "subq"
		cfg.FreeCloud.AttestedProviders = append(cfg.FreeCloud.AttestedProviders, p)
	}
	cfg.FreeCloud.AttestedProviders = append(cfg.FreeCloud.AttestedProviders, config.AttestedFreeProviderConfig{
		Name: "expired", APIKeyEnv: keyEnv, NoBillingAttested: true, TrialExpiresAt: "2000-01-01",
	})

	tracker := NewProviderTracker()
	now := time.Now()
	tracker.MarkCooldown("cooling", "60", now)
	tracker.MarkCooldown("billing", "60", now)
	tracker.MarkBillingBlocked("billing", now)
	if ok, reason := tracker.ReserveAttempt("ready", cfg.Providers["ready"]); !ok {
		t.Fatalf("reserve fixture request: %s", reason)
	}
	probes := 0
	report := BuildDoctorReport(cfg, tracker, func(baseURL string) bool {
		probes++
		if baseURL != localURL {
			t.Errorf("probed %q, want %q", baseURL, localURL)
		}
		return false
	})
	if !report.LiveHealthAvailable || probes != 1 || report.LocalFallback.Ready ||
		report.LocalFallback.Provider != "ollama" || report.LocalFallback.Reason != "local_unreachable" {
		t.Fatalf("unexpected report or probe count %d: %+v", probes, report)
	}

	want := []struct {
		name, reason string
		credential   bool
	}{
		{"billing", "billing_blocked", true},
		{"cooling", "cooldown", true},
		{"expired", "trial_expired", true},
		{"missing", "missing_key", false},
		{"ollama", "not_attested", false},
		{"paid", "not_attested", true},
		{"ready", "eligible", true},
		{"subq", "excluded_from_free_pool", true},
	}
	if len(report.Providers) != len(want) {
		t.Fatalf("got %d provider rows, want %d", len(report.Providers), len(want))
	}
	for i, w := range want {
		p := report.Providers[i]
		if p.Name != w.name || p.Reason != w.reason || p.CredentialPresent != w.credential ||
			p.FreePoolEligible != (w.reason == "eligible") {
			t.Errorf("row %d: got %+v, want %+v", i, p, w)
		}
		if w.name == "ready" && (p.Health == nil || p.Health.DayHeadroomPct == nil || *p.Health.DayHeadroomPct != 75) {
			t.Errorf("expected 75%% daily headroom, got %+v", p.Health)
		}
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), secret) {
		t.Fatal("doctor JSON exposed a credential")
	}

	offline := BuildDoctorReport(cfg, nil, func(string) bool { return true })
	if offline.LiveHealthAvailable || !offline.LocalFallback.Ready || offline.LocalFallback.Reason != "eligible" {
		t.Fatalf("unexpected offline report: %+v", offline)
	}
}

func TestDoctorReportReadyForStrict(t *testing.T) {
	ready := DoctorReport{LocalFallback: DoctorLocalFallback{Ready: true}, Providers: []DoctorProvider{{Status: "ok"}}}
	if !ready.ReadyForStrict() {
		t.Fatal("strict readiness should pass when every check is ok")
	}
	for _, status := range []string{"warn", "fail"} {
		report := ready
		report.Providers = []DoctorProvider{{Status: status}}
		if report.ReadyForStrict() {
			t.Errorf("strict readiness passed with %s check", status)
		}
	}
	withError := ready
	withError.Error = "probe failed"
	if withError.ReadyForStrict() {
		t.Fatal("strict readiness passed with report error")
	}
}

func TestDoctorStrictAllowsHealthyLocalAndExcludedProviders(t *testing.T) {
	const keyEnv = "LLRP_DOCTOR_STRICT_KEY"
	t.Setenv(keyEnv, "fixture-key")
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"ollama": {Type: "openai_compatible", BaseURL: "http://127.0.0.1:11434/v1"},
			"cloud":  {APIKeyEnv: keyEnv},
			"subq":   {APIKeyEnv: keyEnv},
		},
	}
	for _, name := range []string{"cloud", "subq"} {
		cfg.FreeCloud.AttestedProviders = append(cfg.FreeCloud.AttestedProviders, config.AttestedFreeProviderConfig{
			Name: name, APIKeyEnv: keyEnv, NoBillingAttested: true, Models: []string{"test-model"},
			ExcludeFromFreePool: name == "subq",
		})
	}
	ready := BuildDoctorReport(cfg, nil, func(string) bool { return true })
	if !ready.ReadyForStrict() {
		t.Fatalf("healthy local, eligible cloud, and excluded provider should pass strict: %+v", ready)
	}
	for _, provider := range ready.Providers {
		if provider.Status != "ok" {
			t.Errorf("%s status = %q, want ok", provider.Name, provider.Status)
		}
	}

	cfg.Providers["missing"] = config.ProviderConfig{}
	cfg.FreeCloud.AttestedProviders = append(cfg.FreeCloud.AttestedProviders, config.AttestedFreeProviderConfig{
		Name: "missing", APIKeyEnv: "LLRP_DOCTOR_STRICT_MISSING", NoBillingAttested: true, Models: []string{"test-model"},
	})
	t.Setenv("LLRP_DOCTOR_STRICT_MISSING", "")
	missing := BuildDoctorReport(cfg, nil, func(string) bool { return true })
	if missing.ReadyForStrict() {
		t.Fatal("missing cloud credential should fail strict readiness")
	}

	cfg.Providers["unattested-cloud"] = config.ProviderConfig{APIKeyEnv: keyEnv}
	unattested := BuildDoctorReport(cfg, nil, func(string) bool { return true })
	if unattested.ReadyForStrict() {
		t.Fatal("unattested cloud provider should fail strict readiness")
	}
}
