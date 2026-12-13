package proxy

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

const defaultAttemptOutputTokens = 1024

type dispatchBudget struct {
	server      *Server
	ctx         context.Context
	header      http.Header
	project     string
	session     string
	never       bool
	downgrade   func(string) (router.RouteTarget, bool)
	pending     *attemptReservation
	dispatched  int
	maxAttempts int
}

type attemptReservation struct {
	ctx      context.Context
	id       string
	provider string
	tokens   int64
	cost     float64
}

type dispatchBudgetError struct {
	status int
	reason string
}

func (e *dispatchBudgetError) Error() string { return e.reason }

func writeDispatchError(w http.ResponseWriter, err error) {
	if rejection, ok := err.(*dispatchBudgetError); ok {
		if rejection.status == http.StatusTooManyRequests {
			w.Header().Set("X-Router-Budget-Blocked", "true")
		}
		writeJSONError(w, rejection.status, rejection.reason)
		return
	}
	writeJSONError(w, http.StatusBadGateway, "upstream request failed: "+err.Error())
}

func (s *Server) newDispatchBudget(r *http.Request, header http.Header, route router.Decision) *dispatchBudget {
	project, session, _ := s.resolveClientScope(r)
	limit := s.cfg.Server.MaxFallbackAttempts
	if limit <= 0 {
		limit = config.DefaultMaxFallbackAttempts
	}
	return &dispatchBudget{
		server: s, ctx: r.Context(), header: header, project: project, session: session, never: route.NeverDowngrade,
		maxAttempts: limit,
		downgrade: func(spec string) (router.RouteTarget, bool) {
			target, valid := router.ParseTarget(spec)
			if !valid {
				return router.RouteTarget{}, false
			}
			candidates := s.buildCandidates(r, route, budget.Decision{Action: "downgrade", DowngradeTarget: spec})
			if len(candidates) > 0 && (candidates[0] == target ||
				(s.loopbackOnly(r) && router.IsLocalProvider(s.cfg.Providers[candidates[0].Provider]))) {
				return candidates[0], true
			}
			return router.RouteTarget{}, false
		},
	}
}

func (d *dispatchBudget) exhausted() bool {
	return d.dispatched >= d.maxAttempts
}

func (d *dispatchBudget) reserve(req *http.Request, target router.RouteTarget, downgradeSpec string, free bool) (budget.Decision, string, error) {
	if d.exhausted() {
		return budget.Decision{}, "attempt_limit", nil
	}
	if err := req.Context().Err(); err != nil {
		return budget.Decision{}, "request_canceled", err
	}
	for _, provider := range d.server.cfg.FreeCloud.AttestedProviders {
		if provider.Name == target.Provider {
			credentialPresent := d.server.cfg.ResolveProviderKey(provider.APIKeyEnv) != ""
			if reason := attestedDispatchReason(provider, credentialPresent, time.Now()); reason != "" {
				return budget.Decision{}, reason, nil
			}
			break
		}
	}
	pCfg := d.server.cfg.Providers[target.Provider]
	input, output, err := boundAttemptTokens(req, pCfg.Type == "openai")
	if err != nil {
		return budget.Decision{}, "estimate_error", err
	}
	attempt := &attemptReservation{ctx: req.Context(), id: rand.Text(), provider: target.Provider, tokens: input + output}
	if !free {
		pricing, _ := d.server.cfg.LookupPricing(target.Provider, target.Model)
		attempt.cost = telemetry.CalculateCost(pricing, input, output, 0)
	}
	decision := budget.Decision{Allowed: true, Action: "allow"}
	if d.server.guard != nil {
		decision, err = d.server.guard.ReserveForTarget(req.Context(), attempt.id, d.project, d.session, attempt.tokens, attempt.cost, d.never, downgradeSpec)
		if err != nil {
			return decision, "budget_error", &dispatchBudgetError{http.StatusInternalServerError, "budget reservation failed"}
		}
		if !decision.Allowed {
			return decision, "budget_limit", nil
		}
	}
	d.pending = attempt
	if ok, reason := d.server.tracker.ReserveAttemptWithTokens(target.Provider, pCfg, attempt.id, int(attempt.tokens)); !ok {
		d.settle(0, 0, false)
		return decision, reason, nil
	}
	if decision.SoftWarn && d.header != nil && d.header.Get("X-Router-Budget-Warning") == "" {
		d.header.Set("X-Router-Budget-Warning", decision.WarningMsg)
	}
	d.dispatched++
	return decision, "", nil
}

func (d *dispatchBudget) settle(tokens int64, cost float64, useEstimate bool) {
	attempt := d.pending
	if attempt == nil {
		return
	}
	d.pending = nil
	if useEstimate && tokens == 0 && cost == 0 && attempt.ctx.Err() == nil {
		tokens, cost = attempt.tokens, attempt.cost
	}
	d.server.tracker.SettleAttemptTokens(attempt.provider, attempt.id, int(tokens))
	if d.server.guard == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(d.ctx), 5*time.Second)
	defer cancel()
	if err := d.server.guard.Settle(ctx, attempt.id, d.project, d.session, tokens, cost); err != nil {
		slog.Error("settle upstream budget", "attempt_id", attempt.id, "error", err)
	}
}

// boundAttemptTokens supplies an output limit when omitted and estimates the outbound payload.
func boundAttemptTokens(req *http.Request, nativeOpenAI bool) (int64, int64, error) {
	if req.GetBody == nil {
		return 0, 0, fmt.Errorf("upstream request body cannot be replayed")
	}
	body, err := req.GetBody()
	if err != nil {
		return 0, 0, err
	}
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		return 0, 0, err
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil || payload == nil {
		return 0, 0, fmt.Errorf("invalid upstream JSON body")
	}

	outputFields := []string{"max_tokens"}
	if strings.HasSuffix(req.URL.Path, "/chat/completions") {
		if nativeOpenAI {
			outputFields = []string{"max_tokens", "max_completion_tokens"}
		} else {
			outputFields = []string{"max_completion_tokens", "max_tokens"}
		}
	}
	settings := payload
	gemini := strings.Contains(req.URL.Path, ":generateContent") || strings.Contains(req.URL.Path, ":streamGenerateContent")
	if gemini {
		outputFields = []string{"maxOutputTokens"}
		settings = make(map[string]json.RawMessage)
		if data := payload["generationConfig"]; len(data) > 0 {
			if err := json.Unmarshal(data, &settings); err != nil {
				return 0, 0, err
			}
		}
	} else if strings.HasSuffix(req.URL.Path, "/responses") {
		outputFields = []string{"max_output_tokens"}
	}
	var output int64
	for _, field := range outputFields {
		output = max(output, positiveJSONInt(settings[field]))
	}
	if output == 0 {
		output = defaultAttemptOutputTokens
		if settings == nil {
			settings = make(map[string]json.RawMessage)
		}
		field := outputFields[len(outputFields)-1]
		settings[field], _ = json.Marshal(output)
		if gemini {
			payload["generationConfig"], _ = json.Marshal(settings)
		}
		raw, _ = json.Marshal(payload)
		_ = req.Body.Close()
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(raw)), nil
		}
		req.Body, _ = req.GetBody()
		req.ContentLength = int64(len(raw))
	}
	multiplier := max(int64(1), positiveJSONInt(payload["n"]), positiveJSONInt(payload["best_of"]), positiveJSONInt(settings["candidateCount"]))
	input := (int64(len(raw)) + 3) / 4
	if output > (math.MaxInt-input)/multiplier {
		return 0, 0, fmt.Errorf("upstream token estimate exceeds supported range")
	}
	return input, output * multiplier, nil
}

func positiveJSONInt(raw json.RawMessage) int64 {
	var value int64
	_ = json.Unmarshal(raw, &value)
	return max(0, value)
}
