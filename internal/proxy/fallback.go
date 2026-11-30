package proxy

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

func isRetryableStatus(code int) bool {
	switch code {
	case http.StatusTooManyRequests, // 429
		529, // Anthropic Overloaded
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	}
	return false
}

func executeWithFallback(
	ctx context.Context,
	candidates []router.RouteTarget,
	buildReq func(target router.RouteTarget) (*http.Request, error),
	client *http.Client,
) (*http.Response, router.RouteTarget, int, error) {
	return executeWithFallbackTracked(ctx, candidates, nil, nil, buildReq, client)
}

// executeWithFallbackTracked reserves provider capacity immediately before dispatch.
func executeWithFallbackTracked(
	ctx context.Context,
	candidates []router.RouteTarget,
	tracker *ProviderTracker,
	providers map[string]config.ProviderConfig,
	buildReq func(target router.RouteTarget) (*http.Request, error),
	client *http.Client,
) (*http.Response, router.RouteTarget, int, error) {
	if len(candidates) == 0 {
		return nil, router.RouteTarget{}, 0, fmt.Errorf("no upstream candidates available")
	}

	var lastErr error
	var previous *http.Response
	var previousTarget router.RouteTarget
	attempts := 0
	for _, target := range candidates {
		if err := ctx.Err(); err != nil {
			if previous != nil {
				_ = previous.Body.Close()
			}
			return nil, target, max(0, attempts-1), err
		}
		req, err := buildReq(target)
		if err != nil {
			lastErr = err
			continue
		}

		if ok, _ := tracker.ReserveAttempt(target.Provider, providers[target.Provider], time.Now().UTC()); !ok {
			if req.Body != nil {
				_ = req.Body.Close()
			}
			continue
		}
		if previous != nil {
			_ = previous.Body.Close()
			previous = nil
		}
		attempts++
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, target, attempts - 1, err
			}
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 529 {
			tracker.MarkCooldown(target.Provider, resp.Header.Get("Retry-After"), time.Now().UTC())
		}

		if isRetryableStatus(resp.StatusCode) {
			previous, previousTarget = resp, target
			continue
		}

		return resp, target, attempts - 1, nil
	}
	if previous != nil {
		return previous, previousTarget, attempts - 1, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("all upstream candidates are cooling down or at their configured limits")
	}
	return nil, router.RouteTarget{}, max(0, attempts-1), lastErr
}
