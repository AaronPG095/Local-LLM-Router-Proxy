package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunDraftAndVerifyPassingVerification(t *testing.T) {
	const expectedDraft = "Short PR summary"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Router-Task"); got != "pr_summary" {
			t.Errorf("X-Router-Task = %q, want pr_summary", got)
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Short PR summary"}}]}`))
	}))
	defer server.Close()

	draft, escalated, err := RunDraftAndVerify(context.Background(), server.URL, server.Client(), "pr_summary", "changes", func(got string) error {
		if got != expectedDraft {
			t.Errorf("verifyFn draft = %q, want %q", got, expectedDraft)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("RunDraftAndVerify() error = %v", err)
	}
	if draft != expectedDraft || escalated {
		t.Fatalf("RunDraftAndVerify() = (%q, %t, nil), want (%q, false, nil)", draft, escalated, expectedDraft)
	}
}

func TestRunDraftAndVerifyFailingVerification(t *testing.T) {
	const expectedDraft = "Short PR summary"
	verifyErr := errors.New("draft failed verification")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Short PR summary"}}]}`))
	}))
	defer server.Close()

	draft, escalated, err := RunDraftAndVerify(context.Background(), server.URL, server.Client(), "pr_summary", "changes", func(string) error {
		return verifyErr
	})
	if draft != expectedDraft || !escalated || !errors.Is(err, verifyErr) {
		t.Fatalf("RunDraftAndVerify() = (%q, %t, %v), want (%q, true, %v)", draft, escalated, err, expectedDraft, verifyErr)
	}
}
