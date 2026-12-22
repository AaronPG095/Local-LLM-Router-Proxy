package proxy

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func TestHedgedFreePoolSecondaryWinsAndCancelsPrimary(t *testing.T) {
	oldDelay := defaultHedgeDelay
	defaultHedgeDelay = 20 * time.Millisecond
	defer func() { defaultHedgeDelay = oldDelay }()
	primaryCanceled := make(chan struct{})
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		close(primaryCanceled)
	}))
	defer primary.Close()
	secondary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "secondary body")
	}))
	defer secondary.Close()
	candidates := []router.RouteTarget{{Provider: "primary", Model: "m"}, {Provider: "secondary", Model: "m"}}
	urls := map[string]string{"primary": primary.URL, "secondary": secondary.URL}
	header := make(http.Header)
	resp, winner, _, _, err := dispatchHedgedFreePool(context.Background(), true, false, false, candidates,
		func(target router.RouteTarget) (*http.Request, error) {
			return http.NewRequest(http.MethodGet, urls[target.Provider], nil)
		},
		http.DefaultClient, nil, nil, nil, header)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "secondary body" || winner.Provider != "secondary" {
		t.Fatalf("body=%q winner=%+v", body, winner)
	}
	if header.Get("X-Router-Hedged") != "true" {
		t.Fatalf("hedge header=%q", header.Get("X-Router-Hedged"))
	}
	select {
	case <-primaryCanceled:
	case <-time.After(time.Second):
		t.Fatal("primary request was not cancelled")
	}
}

func TestHedgedFreePoolDoesNotHedgePrivateOrSingleCandidate(t *testing.T) {
	oldDelay := defaultHedgeDelay
	defaultHedgeDelay = 10 * time.Millisecond
	defer func() { defaultHedgeDelay = oldDelay }()
	called := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called++; _, _ = io.WriteString(w, "ok") }))
	defer server.Close()
	privateRequest := httptest.NewRequest(http.MethodGet, server.URL, nil)
	privateRequest.Header.Set("X-Router-Privacy", "local")
	build := func(router.RouteTarget) (*http.Request, error) {
		return http.NewRequest(http.MethodGet, server.URL, nil)
	}
	candidates := []router.RouteTarget{{Provider: "one", Model: "m"}, {Provider: "two", Model: "m"}}
	for _, tc := range []struct {
		private    bool
		candidates []router.RouteTarget
	}{{localPrivacy(privateRequest), candidates}, {false, candidates[:1]}} {
		before := called
		resp, _, _, _, err := dispatchHedgedFreePool(context.Background(), true, tc.private, false, tc.candidates, build, http.DefaultClient, nil, nil, nil, make(http.Header))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if called-before != 1 {
			t.Fatalf("expected one dispatch, got %d", called-before)
		}
	}
}
