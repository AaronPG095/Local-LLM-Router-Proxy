package proxy

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

var defaultHedgeDelay = 2500 * time.Millisecond

// dispatchHedgedFreePool hedges the first two free-pool candidates, then keeps
// the normal fallback path for all requests that do not qualify.
func dispatchHedgedFreePool(
	ctx context.Context, expandedFreePool, private, isStream bool,
	candidates []router.RouteTarget,
	buildReq func(router.RouteTarget) (*http.Request, error), client *http.Client,
	tracker *ProviderTracker, providers map[string]config.ProviderConfig,
	dispatch *dispatchBudget, header http.Header,
) (*http.Response, router.RouteTarget, int, []string, error) {
	if !expandedFreePool || private || isStream || len(candidates) < 2 {
		return executeWithFallbackReport(ctx, candidates, tracker, providers, buildReq, client, dispatch)
	}
	started := time.Now()
	var responseMu sync.Mutex
	var responses []*http.Response
	var pendingMu sync.Mutex
	pendingByResp := make(map[*http.Response]*dispatchBudget, 2)
	attempt := func(target router.RouteTarget) func(context.Context) (*http.Response, error) {
		return func(attemptCtx context.Context) (*http.Response, error) {
			req, err := buildReq(target)
			if err != nil {
				return nil, err
			}
			req = req.WithContext(attemptCtx)
			var localDispatch *dispatchBudget
			if dispatch != nil {
				local := *dispatch
				local.ctx = attemptCtx
				local.pending = nil
				localDispatch = &local
				if _, reason, reserveErr := localDispatch.reserve(req, target, "", true); reason != "" || reserveErr != nil {
					if req.Body != nil {
						_ = req.Body.Close()
					}
					if reserveErr != nil {
						return nil, reserveErr
					}
					return nil, fmt.Errorf("candidate admission rejected: %s", reason)
				}
			}
			resp, err := client.Do(req)
			if err != nil {
				if localDispatch != nil {
					localDispatch.settle(0, 0, true)
				}
				return nil, err
			}
			responseMu.Lock()
			responses = append(responses, resp)
			responseMu.Unlock()
			if attemptCtx.Err() != nil {
				_ = resp.Body.Close()
				if localDispatch != nil {
					localDispatch.settle(0, 0, true)
				}
				return nil, attemptCtx.Err()
			}
			if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
				_ = resp.Body.Close()
				if localDispatch != nil {
					localDispatch.settle(0, 0, true)
				}
				return nil, fmt.Errorf("hedge candidate returned HTTP %d", resp.StatusCode)
			}
			if localDispatch != nil {
				pendingMu.Lock()
				pendingByResp[resp] = localDispatch
				pendingMu.Unlock()
			}
			return resp, nil
		}
	}
	resp, fromBackup, err := ExecuteHedged(ctx, defaultHedgeDelay, attempt(candidates[0]), attempt(candidates[1]))
	responseMu.Lock()
	for _, candidateResp := range responses {
		if candidateResp != resp {
			_ = candidateResp.Body.Close()
			pendingMu.Lock()
			if loser := pendingByResp[candidateResp]; loser != nil {
				loser.settle(0, 0, true)
			}
			pendingMu.Unlock()
		}
	}
	responseMu.Unlock()
	if err == nil && dispatch != nil {
		pendingMu.Lock()
		if winBudget := pendingByResp[resp]; winBudget != nil {
			dispatch.pending = winBudget.pending
		}
		pendingMu.Unlock()
	}
	if err != nil {
		return executeWithFallbackReport(ctx, candidates, tracker, providers, buildReq, client, dispatch)
	}
	winner := candidates[0]
	if fromBackup {
		winner = candidates[1]
		header.Set("X-Router-Hedged", "true")
	}
	tracker.RecordModelSuccess(winner.Provider, winner.Model, time.Since(started))
	return resp, winner, 1, nil, nil
}
