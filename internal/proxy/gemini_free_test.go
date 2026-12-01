package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGuardedGeminiClassification(t *testing.T) {
	const keyParent = "projects/123/locations/global"
	const matchingProject = "local-router-test"
	const freeBilling = `{"projectId":"local-router-test","billingEnabled":false,"billingAccountName":""}`
	for _, tc := range []struct {
		name, parent, lookupProject, billing string
		wantGeneration                       bool
	}{
		{"unlinked project", keyParent, matchingProject, freeBilling, true},
		{"wrong project", keyParent, "other-project", freeBilling, false},
		{"mismatched billing project", keyParent, matchingProject, `{"projectId":"other-project","billingEnabled":false}`, false},
		{"invalid key parent", "projects/not-a-project/locations/global", matchingProject, freeBilling, false},
		{"missing billing flag", keyParent, matchingProject, `{"projectId":"local-router-test"}`, false},
		{"billing enabled", keyParent, matchingProject, `{"projectId":"local-router-test","billingEnabled":true}`, false},
		{"inactive linked account", keyParent, matchingProject, `{"projectId":"local-router-test","billingEnabled":false,"billingAccountName":"billingAccounts/test"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var generations atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, ":generateContent") {
					generations.Add(1)
					if r.Header.Get("Authorization") != "" || r.Header.Get("x-goog-api-key") != "gemini-test-key" {
						t.Error("Gemini inference leaked OAuth or used the wrong key")
					}
					fmt.Fprint(w, `{"modelVersion":"gemini-3.1-flash-lite","candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"shipping"}]}}],"usageMetadata":{"promptTokenCount":14,"candidatesTokenCount":1}}`)
					return
				}
				if r.Header.Get("Authorization") != "Bearer read-only-token" {
					t.Error("Google control plane did not use the read-only token")
				}
				switch r.URL.Path {
				case "/v2/keys:lookupKey":
					if r.URL.Query().Get("keyString") != "gemini-test-key" {
						t.Error("lookup did not bind the exact key")
					}
					fmt.Fprintf(w, `{"parent":%q,"name":%q}`, tc.parent, tc.parent+"/keys/key-id")
				case "/v3/projects/123":
					fmt.Fprintf(w, `{"name":"projects/123","projectId":%q}`, tc.lookupProject)
				case "/v1/projects/local-router-test/billingInfo":
					fmt.Fprint(w, tc.billing)
				default:
					t.Errorf("unexpected path %q", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer upstream.Close()
			adapter := &geminiFreeAdapter{
				project: matchingProject, keysURL: upstream.URL,
				projectsURL: upstream.URL, billingURL: upstream.URL, inferenceURL: upstream.URL,
				accessToken: func() string { return "read-only-token" },
			}
			task := freeTextTask{kind: "classify", text: "The parcel arrived.", names: []string{"shipping", "billing"}}
			resp, _ := adapter.classify(context.Background(), upstream.Client(), "gemini-test-key", task)
			if resp != nil {
				defer resp.Body.Close()
			}
			if (generations.Load() == 1) != tc.wantGeneration || (resp != nil) != tc.wantGeneration {
				t.Fatalf("generation count %d response present %t", generations.Load(), resp != nil)
			}
		})
	}
}

func TestIsAllowedGeminiFreeModelAnd429RetryAfter(t *testing.T) {
	if !isAllowedGeminiFreeModel("gemini-3.1-flash-lite") || !isAllowedGeminiFreeModel("gemini-3.1-flash-lite-001") {
		t.Fatalf("expected pinned and versioned gemini-3.1-flash-lite models to be allowed")
	}
	if isAllowedGeminiFreeModel("gemini-2.5-pro") {
		t.Fatalf("expected gemini-2.5-pro to be rejected")
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ":generateContent") {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		switch r.URL.Path {
		case "/v2/keys:lookupKey":
			fmt.Fprint(w, `{"parent":"projects/123/locations/global","name":"projects/123/locations/global/keys/k1"}`)
		case "/v3/projects/123":
			fmt.Fprint(w, `{"name":"projects/123","projectId":"local-router-test"}`)
		case "/v1/projects/local-router-test/billingInfo":
			fmt.Fprint(w, `{"projectId":"local-router-test","billingEnabled":false,"billingAccountName":""}`)
		}
	}))
	defer upstream.Close()

	adapter := &geminiFreeAdapter{
		project: "local-router-test", keysURL: upstream.URL,
		projectsURL: upstream.URL, billingURL: upstream.URL, inferenceURL: upstream.URL,
		accessToken: func() string { return "read-only-token" },
	}
	task := freeTextTask{kind: "classify", text: "The parcel arrived.", names: []string{"shipping", "billing"}}
	resp, tryNext, status, retryAfter := adapter.classifyWithStatus(context.Background(), upstream.Client(), "gemini-test-key", task)
	if resp != nil || !tryNext || status != http.StatusTooManyRequests || retryAfter != "30" {
		t.Fatalf("expected 429 fallback with Retry-After=30, got resp=%v tryNext=%v status=%d retryAfter=%q", resp, tryNext, status, retryAfter)
	}
}
