package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
)

func TestDiscoverModelsOnce(t *testing.T) {
	cloud := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer discovery-test-key" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"cloud-new"},{"id":"cloud-kept"}]}`))
	}))
	defer cloud.Close()
	os.Setenv("LLRP_DISCOVERY_TEST_KEY", "discovery-test-key")
	defer os.Unsetenv("LLRP_DISCOVERY_TEST_KEY")

	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"local-new"},{"name":"local-kept"}]}`))
	}))
	defer ollama.Close()

	cfg := &config.Config{Providers: map[string]config.ProviderConfig{
		"ollama": {BaseURL: ollama.URL, PricingPer1M: map[string]config.ModelPricing{"local-old": {}, "local-kept": {}}},
	}, FreeCloud: config.FreeCloudConfig{AttestedProviders: []config.AttestedFreeProviderConfig{{
		Name: "cloud", BaseURL: cloud.URL + "/v1", APIKeyEnv: "LLRP_DISCOVERY_TEST_KEY", Models: []string{"cloud-old", "cloud-kept"},
	}}}}
	tracker := NewProviderTracker()
	reports := DiscoverModelsOnce(context.Background(), cfg, tracker, cloud.Client())
	if len(reports) != 2 {
		t.Fatalf("got %d reports, want 2", len(reports))
	}
	want := map[string]DiscoveryReport{
		"ollama": {Provider: "ollama", Added: []string{"local-new"}, Retired: []string{"local-old"}},
		"cloud":  {Provider: "cloud", Added: []string{"cloud-new"}, Retired: []string{"cloud-old"}},
	}
	for _, report := range reports {
		if expected := want[report.Provider]; !reflect.DeepEqual(report, expected) {
			t.Errorf("report for %s = %+v, want %+v", report.Provider, report, expected)
		}
	}
	if !tracker.IsModelStale("ollama", "local-old") || !tracker.IsModelStale("cloud", "cloud-old") {
		t.Fatal("retired models were not marked stale")
	}
	if tracker.IsModelStale("ollama", "local-kept") || tracker.IsModelStale("cloud", "cloud-kept") {
		t.Fatal("retained models were marked stale")
	}
}

func TestDiscoverModelsOnceSkipsUnreachableProvider(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	baseURL := server.URL
	server.Close()
	os.Setenv("LLRP_DISCOVERY_UNREACHABLE_KEY", "key")
	defer os.Unsetenv("LLRP_DISCOVERY_UNREACHABLE_KEY")
	tracker := NewProviderTracker()
	cfg := &config.Config{FreeCloud: config.FreeCloudConfig{AttestedProviders: []config.AttestedFreeProviderConfig{{
		Name: "offline", BaseURL: baseURL, APIKeyEnv: "LLRP_DISCOVERY_UNREACHABLE_KEY", Models: []string{"configured"},
	}}}}
	if reports := DiscoverModelsOnce(context.Background(), cfg, tracker, &http.Client{}); len(reports) != 0 {
		t.Fatalf("unreachable provider produced reports: %+v", reports)
	}
	if tracker.IsModelStale("offline", "configured") {
		t.Fatal("unreachable provider's model was marked stale")
	}
}
