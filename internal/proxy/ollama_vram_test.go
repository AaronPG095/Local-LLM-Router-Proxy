package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestQueryOllamaWarmModels(t *testing.T) {
	t.Run("parses models and strips v1", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/api/ps" {
				t.Errorf("request = %s %s, want GET /api/ps", r.Method, r.URL.Path)
			}
			_, _ = w.Write([]byte(`{"models":[{"name":"gemma4:e4b"}]}`))
		}))
		defer srv.Close()

		got := QueryOllamaWarmModels(context.Background(), srv.URL+"/v1", srv.Client())
		if !reflect.DeepEqual(got, map[string]bool{"gemma4:e4b": true}) {
			t.Fatalf("got %#v", got)
		}
	})

	for _, tc := range []struct {
		name string
		code int
		body string
	}{{"http 500", http.StatusInternalServerError, `{"models":[]}`}, {"invalid json", http.StatusOK, `{`}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			if got := QueryOllamaWarmModels(context.Background(), srv.URL, srv.Client()); len(got) != 0 {
				t.Fatalf("expected empty map, got %#v", got)
			}
		})
	}
}

func TestPreferWarmOllamaModels(t *testing.T) {
	models := []string{"cold-a", "warm-a", "cold-b", "warm-b"}
	warm := map[string]bool{"warm-a": true, "warm-b": true}
	want := []string{"warm-a", "warm-b", "cold-a", "cold-b"}
	got := PreferWarmOllamaModels(models, warm)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if reflect.DeepEqual(got, models) {
		t.Fatal("expected a new reordered slice")
	}
}
