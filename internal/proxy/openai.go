package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

type openAIUsage struct {
	PromptTokens        int64 `json:"prompt_tokens"`
	CompletionTokens    int64 `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

type openAIEnvelope struct {
	Usage *openAIUsage `json:"usage"`
}

func extractOpenAIMeta(raw []byte) (systemPrompt string, hasTools bool, hasReasoning bool) {
	var payload struct {
		ReasoningEffort string          `json:"reasoning_effort"`
		Tools           json.RawMessage `json:"tools"`
		Messages        []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil {
		if payload.ReasoningEffort != "" {
			hasReasoning = true
		}
		if len(payload.Tools) > 0 && string(payload.Tools) != "null" && string(payload.Tools) != "[]" {
			hasTools = true
		}
		var sb strings.Builder
		for _, m := range payload.Messages {
			if m.Role == "system" || m.Role == "developer" {
				sb.WriteString(m.Content)
			}
		}
		systemPrompt = sb.String()
	}
	return systemPrompt, hasTools, hasReasoning
}

// prepareOpenAIBody extracts model/stream flags and injects stream_options.include_usage=true
// when streaming so the proxy always receives final token usage.
func prepareOpenAIBody(raw []byte) (modified []byte, model string, isStream bool) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw, "", false
	}
	if v, ok := m["model"].(string); ok {
		model = v
	}
	if v, ok := m["stream"].(bool); ok {
		isStream = v
	}
	if isStream {
		if _, hasOpts := m["stream_options"]; !hasOpts {
			m["stream_options"] = map[string]any{"include_usage": true}
			if encoded, err := json.Marshal(m); err == nil {
				return encoded, model, isStream
			}
		}
	}
	return raw, model, isStream
}

func (s *Server) handleOpenAIChat(w http.ResponseWriter, r *http.Request) {
	st := s.snapshot()
	start := time.Now()
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to read request body")
		return
	}

	reqBody, requestedModel, isStream := prepareOpenAIBody(rawBody)
	if shouldCompress(r, st.cfg.Compression) {
		var savedChars int
		reqBody, savedChars = trimOldOpenAIToolOutputs(reqBody, st.cfg.Compression)
		if savedChars > 0 {
			w.Header().Set("X-Router-Trimmed-Chars", fmt.Sprintf("%d", savedChars))
		}
	}
	sysPrompt, hasTools, hasReasoning := extractOpenAIMeta(rawBody)

	routeDec := st.engine.Evaluate(router.RequestContext{
		APIFormat:          "openai_chat",
		RequestedModel:     requestedModel,
		Headers:            r.Header,
		SystemPrompt:       sysPrompt,
		EstimatedTokens:    len(rawBody) / 4,
		HasTools:           hasTools,
		HasReasoningParams: hasReasoning,
	})

	projectID, sessionID, vk := s.resolveClientScope(r)
	if s.loopBreaker != nil && sessionID != "" && sessionID != "default" {
		if blocked, _ := s.loopBreaker.CheckAndRecord(sessionID, rawBody, time.Now()); blocked {
			w.Header().Set("X-Router-Loop-Blocked", "true")
			writeJSONError(w, http.StatusTooManyRequests, "runaway agent loop detected")
			return
		}
	}
	guard := s.budgetGuardForClient(vk)
	budgetDec, err := guard.Check(r.Context(), projectID, sessionID, routeDec.NeverDowngrade)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "budget check failed")
		return
	}
	if !budgetDec.Allowed {
		w.Header().Set("X-Router-Budget-Blocked", "true")
		writeJSONError(w, http.StatusTooManyRequests, budgetDec.BlockReason)
		return
	}
	if budgetDec.SoftWarn {
		w.Header().Set("X-Router-Budget-Warning", budgetDec.WarningMsg)
	}

	private := localPrivacy(r)
	task, validTask := parseFreeTextTask(r, rawBody)
	if requestedModel == "router/local" && task.kind == "extract" && !validTask {
		writeJSONError(w, http.StatusBadRequest, "extraction requires one bounded text input and valid field names")
		return
	}
	privacyValues := r.Header.Values("X-Router-Privacy")
	automatic := st.cfg.FreeCloud.Automatic && st.cfg.FreeCloud.VerifiedOnly && validTask &&
		len(privacyValues) == 1 && strings.EqualFold(strings.TrimSpace(privacyValues[0]), "non-sensitive") &&
		st.cfg.FreeCloud.HasTaskModel(task.kind)
	allowFreeCloud := r.Header.Get("X-Router-Free-Cloud") == "allow" || automatic
	secretDivert := !private && allowFreeCloud && ContainsSecret(reqBody)
	if secretDivert {
		private = true
		allowFreeCloud = false
		w.Header().Set("X-Router-Privacy-Divert", "secret_detected")
		s.privacyDivertCount.Add(1)
	}
	unresolvedAlias := st.cfg.FreeCloud.VerifiedOnly && requestedModel == "router/local" && routeDec.Primary.Model == requestedModel
	useCache := !allowFreeCloud && task.kind != "extract" && !unresolvedAlias
	var lookupReq cache.LookupRequest
	var lookupRes cache.LookupResult
	if useCache {
		lookupReq = s.buildCacheLookupReq(r, projectID, "openai_chat", routeDec, isStream, hasTools, rawBody)
		lookupRes, _ = st.cache.Lookup(r.Context(), lookupReq)
		if lookupRes.Hit {
			s.serveCacheHit(r.Context(), w, start, projectID, sessionID, "openai_chat", "openai", requestedModel, routeDec, lookupRes)
			return
		}
	}

	dispatch := s.newDispatchBudget(r, w.Header(), routeDec)
	defer dispatch.settle(0, 0, false)
	dispatchPlan := s.resolveDispatchPlan(r, routeDec, budgetDec, dispatchPlanOptions{
		RequestedModel: requestedModel, TaskKind: task.kind, EstimatedTokens: len(reqBody) / 4, AllowFreeCloud: allowFreeCloud,
	})
	candidates, client := dispatchPlan.Candidates, dispatchPlan.Client
	expandedFreePool := dispatchPlan.ExpandedFreePool
	if secretDivert {
		localCandidates := s.localChatCandidates(candidates)
		if len(localCandidates) > 0 {
			candidates = localCandidates
		}
	}
	prefixHash := ComputePrefixHash(reqBody)
	if s.affinity != nil && len(candidates) > 1 && prefixHash != "" {
		var stickyHit bool
		candidates, stickyHit = s.affinity.PreferWarm(candidates, prefixHash, time.Now())
		if stickyHit {
			w.Header().Set("X-Router-Prefix-Affinity", "hit")
		}
	}
	routeReason := ""
	if expandedFreePool && !private && len(candidates) > 0 {
		shadowDec := s.recordShadowRank(r.Context(), requestedModel, task.kind, len(reqBody)/4, candidates)
		var samples int
		var errorRate, fallbackRate float64
		var pstats []storage.ProviderStats
		if s.store != nil {
			if sum, err := s.store.GetShadowSummary(r.Context(), 0); err == nil {
				samples = int(sum.TotalSamples)
			}
			if psList, err := s.store.GetProviderStats(r.Context(), 0); err == nil {
				pstats = psList
				var tot, errs int64
				for _, ps := range pstats {
					tot += ps.Requests
					errs += ps.ErrorRequests
				}
				if tot > 0 {
					errorRate = float64(errs) / float64(tot)
				}
			}
			if fbRate, err := s.store.GetFallbackRate(r.Context(), 0); err == nil {
				fallbackRate = fbRate
			}
		}
		adaptiveCfg := st.cfg.FreeCloud.AdaptiveRouting
		if s.adaptiveRollback.Load() {
			adaptiveCfg.RollbackToStatic = true
		}
		if tripped, tripReason := EvaluateAdaptiveCircuitBreaker(samples, errorRate, fallbackRate, adaptiveCfg); tripped {
			s.adaptiveRollback.Store(true)
			adaptiveCfg.RollbackToStatic = true
			w.Header().Set("X-Router-Adaptive-Circuit-Breaker", tripReason)
		}
		candidates, routeReason = ApplyAdaptiveCanary(task.kind, candidates, shadowDec, samples, errorRate, fallbackRate, adaptiveCfg)
		if adaptiveCfg.Enabled && !adaptiveCfg.RollbackToStatic && adaptiveCfg.ExplorePct > 0 && len(candidates) > 1 {
			armStats := buildBanditArmStats(candidates, pstats, s.tracker)
			var banditReason string
			candidates, banditReason = RankWithBandit(candidates, armStats, adaptiveCfg.ExplorePct, rand.New(rand.NewSource(time.Now().UnixNano())))
			w.Header().Set("X-Router-Bandit-Reason", banditReason)
			switch banditReason {
			case "bandit_explore":
				s.banditExploreCount.Add(1)
			case "bandit_exploit":
				s.banditExploitCount.Add(1)
			}
		}
		if routeReason != "" {
			w.Header().Set("X-Router-Route-Reason", routeReason)
		}
	}
	if allowFreeCloud {
		downgrade := dispatch.downgrade
		dispatch.downgrade = func(spec string) (router.RouteTarget, bool) {
			target, ok := downgrade(spec)
			return target, ok && slices.Contains(s.localChatCandidates([]router.RouteTarget{target}), target)
		}
		noRedirect := *client
		noRedirect.CheckRedirect = refuseRedirect
		client = &noRedirect
	}
	preUpstreamMs := time.Since(start).Milliseconds()

	var resp *http.Response
	var winner router.RouteTarget
	if validTask && (allowFreeCloud || task.kind == "extract") {
		reqBody, _ = json.Marshal(map[string]any{
			"model": requestedModel, "temperature": 0,
			"messages": []classificationMessage{{Role: "user", Content: task.instruction()}},
		})
		if allowFreeCloud && !private && !routeDec.NeverDowngrade && budgetDec.Action != "downgrade" &&
			(!st.cfg.FreeCloud.VerifiedOnly || len(candidates) > 0) {
			resp, winner = s.runFreeTextTask(r, task, dispatch)
		}
	}
	handledByFreeCloud := resp != nil
	fallbackAttempts := 0
	var skipReasons []string
	if !handledByFreeCloud {
		resp, winner, fallbackAttempts, skipReasons, err = executeWithFallbackReport(r.Context(), candidates, s.tracker, st.cfg.Providers, func(t router.RouteTarget) (*http.Request, error) {
			pCfg, exists := st.cfg.Providers[t.Provider]
			if !exists {
				return nil, fmt.Errorf("provider %q not configured", t.Provider)
			}
			bodyToSend := reqBody
			if t.Model != requestedModel && t.Model != "" {
				bodyToSend = rewriteOpenAIModel(reqBody, t.Model)
			}
			targetURL := strings.TrimRight(pCfg.BaseURL, "/") + "/chat/completions"
			upReq, reqErr := http.NewRequestWithContext(r.Context(), http.MethodPost, targetURL, bytes.NewReader(bodyToSend))
			if reqErr != nil {
				return nil, reqErr
			}
			if allowFreeCloud && !expandedFreePool {
				upReq.Header.Set("Content-Type", "application/json")
				return upReq, nil
			}
			copyRequestHeaders(r.Header, upReq.Header)
			upReq.Header.Del("X-Router-Key")
			if vk != nil {
				upReq.Header.Del("Authorization")
			}
			if expandedFreePool || upReq.Header.Get("Authorization") == "" {
				if key := st.cfg.ResolveAPIKey(t.Provider); key != "" {
					upReq.Header.Set("Authorization", "Bearer "+key)
				} else if key := s.resolveAttestedKey(t.Provider); key != "" {
					upReq.Header.Set("Authorization", "Bearer "+key)
				}
			}
			return upReq, nil
		}, client, dispatch)
		if err != nil {
			setSkipReasonsHeader(w, skipReasons)
			writeDispatchError(w, err)
			return
		}
	}
	fallbackAttempts = max(0, dispatch.dispatched-1)
	defer resp.Body.Close()
	if s.affinity != nil && prefixHash != "" && resp != nil && resp.StatusCode < 400 {
		s.affinity.Record(prefixHash, winner, time.Now())
	}
	if !handledByFreeCloud && validTask && task.kind == "extract" && resp.StatusCode == http.StatusOK {
		const maxExtractionResponse = 64 << 10
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxExtractionResponse+1))
		var local struct {
			Choices []struct {
				Message classificationMessage `json:"message"`
			} `json:"choices"`
		}
		if readErr != nil || len(body) > maxExtractionResponse || json.Unmarshal(body, &local) != nil ||
			len(local.Choices) != 1 || !task.validOutput(local.Choices[0].Message.Content) {
			var envelope openAIEnvelope
			if json.Unmarshal(body, &envelope) == nil && envelope.Usage != nil {
				usage := envelope.Usage
				pricing, _ := st.cfg.LookupPricing(winner.Provider, winner.Model)
				cost := telemetry.CalculateCost(pricing, usage.PromptTokens, usage.CompletionTokens, usage.PromptTokensDetails.CachedTokens)
				dispatch.settle(usage.PromptTokens+usage.CompletionTokens, cost, false)
			} else {
				dispatch.settle(0, 0, readErr == nil && len(body) <= maxExtractionResponse)
			}
			writeJSONError(w, http.StatusBadGateway, "local extraction did not return the requested JSON fields")
			return
		}
		resp.Body = io.NopCloser(bytes.NewReader(body))
	}
	if allowFreeCloud && resp.StatusCode >= 300 && resp.StatusCode < 400 {
		writeJSONError(w, http.StatusBadGateway, "local upstream redirect refused")
		return
	}

	copyResponseHeaders(resp.Header, w.Header())
	w.Header().Set("X-Router-Provider", winner.Provider)
	w.Header().Set("X-Router-Model", winner.Model)
	if routeDec.RuleName != "" {
		w.Header().Set("X-Router-Rule", routeDec.RuleName)
	}
	setSkipReasonsHeader(w, skipReasons)
	w.WriteHeader(resp.StatusCode)

	var usage openAIUsage
	var firstByte time.Time
	var upstreamReadErr error
	usageReported := false
	var capturedBody []byte

	if isStream && resp.StatusCode == http.StatusOK && strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		firstByte, capturedBody, upstreamReadErr = forwardSSEWithCapture(w, resp.Body, defaultMaxCaptureBytes, func(payload []byte) {
			var env openAIEnvelope
			if json.Unmarshal(payload, &env) == nil && env.Usage != nil {
				usageReported = true
				usage = *env.Usage
			}
		})
	} else {
		var respBytes []byte
		respBytes, upstreamReadErr = io.ReadAll(resp.Body)
		firstByte = time.Now()
		if upstreamReadErr == nil {
			var env openAIEnvelope
			if json.Unmarshal(respBytes, &env) == nil && env.Usage != nil {
				usageReported = true
				usage = *env.Usage
			}
			if resp.StatusCode == http.StatusOK {
				capturedBody = respBytes
			}
			_, _ = w.Write(respBytes)
		}
	}

	totalMs := time.Since(start).Milliseconds()
	ttfbMs := totalMs
	if !firstByte.IsZero() {
		ttfbMs = firstByte.Sub(start).Milliseconds()
	}

	if useCache && resp.StatusCode == http.StatusOK && len(capturedBody) > 0 {
		s.storeCacheResponse(r.Context(), lookupReq, lookupRes, w.Header().Get("Content-Type"), capturedBody, usage.PromptTokens, usage.CompletionTokens)
	}

	pricing, _ := st.cfg.LookupPricing(winner.Provider, winner.Model)
	cost := telemetry.CalculateCost(pricing, usage.PromptTokens, usage.CompletionTokens, usage.PromptTokensDetails.CachedTokens)
	if handledByFreeCloud {
		cost = 0
	}
	baselineCost, savedCost, savedTokens := s.computeSavings("openai", requestedModel, winner.Provider, winner.Model, usage.PromptTokens, usage.CompletionTokens, usage.PromptTokensDetails.CachedTokens, cost)

	dispatch.settle(usage.PromptTokens+usage.CompletionTokens, cost, resp.StatusCode >= 200 && resp.StatusCode < 300 && upstreamReadErr == nil && !usageReported)
	_ = s.recorder.Record(r.Context(), storage.RequestLog{
		TsUTC:            start.UTC().UnixMilli(),
		ProjectID:        projectID,
		SessionID:        sessionID,
		APIFormat:        "openai_chat",
		RequestedModel:   requestedModel,
		RoutedProvider:   winner.Provider,
		RoutedModel:      winner.Model,
		RouteRule:        routeDec.RuleName,
		FallbackAttempts: fallbackAttempts,
		IsStream:         isStream,
		StatusCode:       resp.StatusCode,
		CacheStatus:      "miss",
		PromptTokens:     usage.PromptTokens,
		CompletionTokens: usage.CompletionTokens,
		CachedTokens:     usage.PromptTokensDetails.CachedTokens,
		EstimatedCostUSD: cost,
		BaselineCostUSD:  baselineCost,
		SavedCostUSD:     savedCost,
		SavedTokens:      savedTokens,
		TTFBMs:           ttfbMs,
		TotalMs:          totalMs,
		ProxyOverheadMs:  preUpstreamMs,
	})
}

func rewriteOpenAIModel(raw []byte, newModel string) []byte {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw
	}
	m["model"] = newModel
	encoded, err := json.Marshal(m)
	if err != nil {
		return raw
	}
	return encoded
}
