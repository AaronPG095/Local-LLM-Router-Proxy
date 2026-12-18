package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestDiscoverOllamaModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"llama3:latest"},{"name":"qwen2"}]}`))
	}))
	defer server.Close()

	models, err := DiscoverOllamaModels(context.Background(), server.URL+"/v1", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"llama3:latest", "qwen2"}; !reflect.DeepEqual(models, want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
}

func TestDiscoverOpenAIModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("request path = %q, want /v1/models", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want Bearer test-key", got)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4.1"},{"id":"gpt-4.1-mini"}]}`))
	}))
	defer server.Close()

	models, err := DiscoverOpenAIModels(context.Background(), server.URL+"/v1", "test-key", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"gpt-4.1", "gpt-4.1-mini"}; !reflect.DeepEqual(models, want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
}

func TestDiscoverOpenAIModelsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	if _, err := DiscoverOpenAIModels(context.Background(), server.URL, "", server.Client()); err == nil {
		t.Fatal("expected an error for HTTP 500")
	}
}

func TestDiffModels(t *testing.T) {
	added, retired := DiffModels(
		[]string{"stable", "old-z", "old-a"},
		[]string{"new-z", "stable", "new-a"},
	)
	if want := []string{"new-a", "new-z"}; !reflect.DeepEqual(added, want) {
		t.Errorf("added = %v, want %v", added, want)
	}
	if want := []string{"old-a", "old-z"}; !reflect.DeepEqual(retired, want) {
		t.Errorf("retired = %v, want %v", retired, want)
	}
}
