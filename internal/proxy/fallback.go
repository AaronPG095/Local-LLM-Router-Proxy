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
	dispatch ...*dispatchBudget,
) (*http.Response, router.RouteTarget, int, error) {
	resp, winner, attempts, _, err := executeWithFallbackReport(ctx, candidates, tracker, providers, buildReq, client, dispatch...)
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
	dispatch ...*dispatchBudget,
) (*http.Response, router.RouteTarget, int, []string, error) {
	if len(candidates) == 0 {
		return nil, router.RouteTarget{}, 0, nil, fmt.Errorf("no upstream candidates available")
	}

	var lastErr error
	var previous *http.Response
	var previousTarget router.RouteTarget
	var skipReasons []string
	var admissionErr error
	var reservation *dispatchBudget
	if len(dispatch) > 0 {
		reservation = dispatch[0]
	}
	downgrades := make(map[router.RouteTarget]string)
	multipleCandidates := len(candidates) > 1
	attempts := 0
	for len(candidates) > 0 {
		if (reservation == nil && attempts >= config.DefaultMaxFallbackAttempts) ||
			(reservation != nil && reservation.exhausted()) {
			skipReasons = append(skipReasons, candidates[0].Provider+":attempt_limit")
			if previous == nil {
				lastErr = fmt.Errorf("upstream attempt limit reached")
			}
			break
		}
		target := candidates[0]
		candidates = candidates[1:]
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
		req = req.WithContext(ctx)

		var reason string
		if reservation == nil {
			_, reason = tracker.ReserveAttempt(target.Provider, providers[target.Provider])
		} else {
			decision, skipped, reserveErr := reservation.reserve(req, target, downgrades[target], false)
			reason = skipped
			switch {
			case reserveErr != nil:
				admissionErr = reserveErr
			case decision.Action == "block":
				admissionErr = &dispatchBudgetError{http.StatusTooManyRequests, decision.BlockReason}
			case decision.Action == "downgrade":
				admissionErr = &dispatchBudgetError{http.StatusTooManyRequests, decision.WarningMsg}
				if next, ok := reservation.downgrade(decision.DowngradeTarget); ok && downgrades[next] == "" {
					downgrades[next] = decision.DowngradeTarget
					remaining := []router.RouteTarget{next}
					for _, candidate := range candidates {
						if candidate != next {
							remaining = append(remaining, candidate)
						}
					}
					candidates = remaining
					multipleCandidates = multipleCandidates || len(candidates) > 1
					if reservation.header != nil {
						reservation.header.Set("X-Router-Budget-Warning", decision.WarningMsg)
					}
				}
			}
		}
		if reason != "" {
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
			if reservation != nil {
				reservation.settle(0, 0, false)
			}
			lastErr = err
			skipReasons = append(skipReasons, target.Provider+":transport_error")
			if ctx.Err() != nil {
				return nil, target, attempts - 1, skipReasons, err
			}
			continue
		}

		tracker.UpdateRateLimitHeaders(target.Provider, resp.Header, time.Now().UTC())
		retry := isRetryableStatus(resp.StatusCode)
		switch {
		case multipleCandidates && resp.StatusCode == http.StatusPaymentRequired:
			tracker.MarkBillingBlocked(target.Provider, time.Now().UTC())
			retry = true
		case multipleCandidates && (resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone):
			tracker.RecordModelFailure(target.Provider, target.Model, resp.StatusCode, "", time.Now().UTC())
			retry = true
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 529:
			tracker.markCooldown(ctx, target.Provider, resp.Header.Get("Retry-After"), time.Now().UTC())
		}
		if retry {
			skipReasons = append(skipReasons, fmt.Sprintf("%s:http_%d", target.Provider, resp.StatusCode))
			previous, previousTarget = resp, target
			if reservation != nil {
				reservation.settle(0, 0, false)
			}
			continue
		}

		tracker.RecordModelSuccess(target.Provider, target.Model, time.Since(attemptStart))
		return resp, target, attempts - 1, skipReasons, nil
	}
	if previous != nil {
		if previous.StatusCode == http.StatusTooManyRequests || previous.StatusCode == 529 {
			clampRetryAfter(ctx, previous.Header, time.Now().UTC())
		}
		return previous, previousTarget, attempts - 1, skipReasons, nil
	}
	if lastErr == nil {
		lastErr = admissionErr
		if lastErr == nil {
			lastErr = fmt.Errorf("all upstream candidates are cooling down or at their configured limits")
		}
	}
	return nil, router.RouteTarget{}, max(0, attempts-1), skipReasons, lastErr
}
