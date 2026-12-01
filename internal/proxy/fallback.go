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
	resp, winner, attempts, _, err := executeWithFallbackReport(ctx, candidates, tracker, providers, buildReq, client)
	return resp, winner, attempts, err
}

// executeWithFallbackReport reserves provider capacity and returns per-candidate skip reasons.
func executeWithFallbackReport(
	ctx context.Context,
	candidates []router.RouteTarget,
	tracker *ProviderTracker,
	providers map[string]config.ProviderConfig,
	buildReq func(target router.RouteTarget) (*http.Request, error),
	client *http.Client,
) (*http.Response, router.RouteTarget, int, []string, error) {
	if len(candidates) == 0 {
		return nil, router.RouteTarget{}, 0, nil, fmt.Errorf("no upstream candidates available")
	}

	var lastErr error
	var previous *http.Response
	var previousTarget router.RouteTarget
	var skipReasons []string
	attempts := 0
	for _, target := range candidates {
		if err := ctx.Err(); err != nil {
			if previous != nil {
				_ = previous.Body.Close()
			}
			return nil, target, max(0, attempts-1), skipReasons, err
		}
		req, err := buildReq(target)
		if err != nil {
			lastErr = err
			skipReasons = append(skipReasons, target.Provider+":build_error")
			continue
		}

		if ok, reason := tracker.ReserveAttempt(target.Provider, providers[target.Provider]); !ok {
			if req.Body != nil {
				_ = req.Body.Close()
			}
			skipReasons = append(skipReasons, target.Provider+":"+reason)
			continue
		}
		if previous != nil {
			_ = previous.Body.Close()
			previous = nil
		}
		attempts++
		attemptStart := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			skipReasons = append(skipReasons, target.Provider+":transport_error")
			if ctx.Err() != nil {
				return nil, target, attempts - 1, skipReasons, err
			}
			continue
		}

		if resp != nil {
			tracker.UpdateRateLimitHeaders(target.Provider, resp.Header, time.Now().UTC())
		}
		if len(candidates) > 1 && resp.StatusCode == http.StatusPaymentRequired {
			tracker.MarkBillingBlocked(target.Provider, time.Now().UTC())
			skipReasons = append(skipReasons, target.Provider+":http_402")
			previous, previousTarget = resp, target
			continue
		}
		if len(candidates) > 1 && (resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone) {
			tracker.RecordModelFailure(target.Provider, target.Model, resp.StatusCode, "", time.Now().UTC())
			skipReasons = append(skipReasons, fmt.Sprintf("%s:http_%d", target.Provider, resp.StatusCode))
			previous, previousTarget = resp, target
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 529 {
			tracker.MarkCooldown(target.Provider, resp.Header.Get("Retry-After"), time.Now().UTC())
		}

		if isRetryableStatus(resp.StatusCode) {
			skipReasons = append(skipReasons, fmt.Sprintf("%s:http_%d", target.Provider, resp.StatusCode))
			previous, previousTarget = resp, target
			continue
		}

		tracker.RecordModelSuccess(target.Provider, target.Model, time.Since(attemptStart))
		return resp, target, attempts - 1, skipReasons, nil
	}
	if previous != nil {
		return previous, previousTarget, attempts - 1, skipReasons, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("all upstream candidates are cooling down or at their configured limits")
	}
	return nil, router.RouteTarget{}, max(0, attempts-1), skipReasons, lastErr
}
