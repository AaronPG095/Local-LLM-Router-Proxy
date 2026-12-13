package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTriggerAdminReload_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/admin/reload" {
			t.Errorf("expected /admin/reload, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	if err := TriggerAdminReload(context.Background(), srv.Client(), srv.URL); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestTriggerAdminReload_BadRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	if err := TriggerAdminReload(context.Background(), srv.Client(), srv.URL); err == nil {
		t.Fatal("expected error on 400 Bad Request, got nil")
	}
}

func TestRunStewardApply_SuccessAndFailOn500(t *testing.T) {
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srvOK.Close()

	if err := RunStewardApply(context.Background(), srvOK.Client(), srvOK.URL); err != nil {
		t.Fatalf("expected RunStewardApply to pass, got %v", err)
	}

	srvErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srvErr.Close()

	if err := RunStewardApply(context.Background(), srvErr.Client(), srvErr.URL); err == nil {
		t.Fatal("expected error when /admin/reload returns 500")
	}
}
