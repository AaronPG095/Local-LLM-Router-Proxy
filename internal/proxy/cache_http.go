package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func (s *Server) serveCacheHit(
	ctx context.Context,
	w http.ResponseWriter,
	start time.Time,
	projectID, sessionID, apiFormat, baselineProvider, requestedModel string,
	routeDec router.Decision,
	res cache.LookupResult,
) {
	entry := res.Entry
	var hdrs map[string]string
	_ = json.Unmarshal([]byte(entry.ResponseHeadersJSON), &hdrs)
	for k, v := range hdrs {
		w.Header().Set(k, v)
	}
	if w.Header().Get("Content-Type") == "" {
		if entry.IsStream {
			w.Header().Set("Content-Type", "text/event-stream")
		} else {
			w.Header().Set("Content-Type", "application/json")
		}
	}
	w.Header().Set("X-Router-Cache", res.Status)
	w.Header().Set("X-Router-Cache-Producer", entry.Model)
	if res.Similarity > 0 {
		w.Header().Set("X-Router-Cache-Similarity", fmt.Sprintf("%.4f", res.Similarity))
	}
	w.Header().Set("X-Router-Provider", routeDec.Primary.Provider)
	w.Header().Set("X-Router-Model", entry.Model)
	if routeDec.RuleName != "" {
		w.Header().Set("X-Router-Rule", routeDec.RuleName)
	}
	w.WriteHeader(http.StatusOK)

	if entry.IsStream {
		replaySSE(w, entry.ResponseBody)
	} else {
		_, _ = w.Write(entry.ResponseBody)
	}

	totalMs := time.Since(start).Milliseconds()
	baselineCost, savedCost, _ := s.computeSavings(baselineProvider, requestedModel, routeDec.Primary.Provider, entry.Model, entry.PromptTokens, entry.CompletionTokens, 0, 0)

	_ = s.recorder.Record(ctx, storage.RequestLog{
		TsUTC:            start.UTC().UnixMilli(),
		ProjectID:        projectID,
		SessionID:        sessionID,
		APIFormat:        apiFormat,
		RequestedModel:   requestedModel,
		RoutedProvider:   routeDec.Primary.Provider,
		RoutedModel:      entry.Model,
		RouteRule:        routeDec.RuleName,
		IsStream:         entry.IsStream,
		StatusCode:       http.StatusOK,
		CacheStatus:      res.Status,
		CacheSimilarity:  res.Similarity,
		PromptTokens:     entry.PromptTokens,
		CompletionTokens: entry.CompletionTokens,
		EstimatedCostUSD: 0,
		BaselineCostUSD:  baselineCost,
		SavedCostUSD:     savedCost,
		SavedTokens:      entry.PromptTokens + entry.CompletionTokens,
		TTFBMs:           totalMs,
		TotalMs:          totalMs,
		ProxyOverheadMs:  totalMs,
	})
}

func (s *Server) buildCacheLookupReq(
	r *http.Request,
	projectID, apiFormat string,
	routeDec router.Decision,
	isStream, hasTools bool,
	rawBody []byte,
) cache.LookupRequest {
	ns := fmt.Sprintf("%s:%s:%s", projectID, routeDec.RuleName, routeDec.Primary.Model)
	headers := r.Header
	semantic := routeDec.SemanticCacheAllowed
	task := strings.TrimSpace(r.Header.Get("X-Router-Task"))
	taskSchema := strings.TrimSpace(r.Header.Get("X-Router-Task-Schema"))
	if taskSchema == "" {
		taskSchema = "v1"
	}
	if task == "" {
		task = "default"
	}
	exactDomain := ""
	if s.loopbackOnly(r) {
		headers = headers.Clone()
		headers.Del("X-Router-Semantic-Cache")
		semantic = false
	}
	if s.cfg.FreeCloud.VerifiedOnly {
		exactDomain = "verified-free"
		ns = exactDomain + ":" + ns
		if s.blocksCloudPrimary(routeDec) || !router.IsLocalProvider(s.cfg.Providers[routeDec.Primary.Provider]) {
			// This route may be served by the local default. Cache attribution would name the rejected primary.
			headers.Set("X-Router-Cache", "bypass")
		}
	}
	return cache.LookupRequest{
		APIFormat:          apiFormat,
		TargetModel:        routeDec.Primary.Model,
		RouteNamespace:     ns,
		TaskSchema:         task + ":" + taskSchema,
		ExactKeyDomain:     exactDomain,
		IsStream:           isStream,
		HasTools:           hasTools,
		RouteSemanticCache: semantic,
		Headers:            headers,
		Body:               rawBody,
		PromptText:         cache.ExtractPromptText(apiFormat, rawBody),
	}
}

func (s *Server) storeCacheResponse(
	ctx context.Context,
	lookupReq cache.LookupRequest,
	lookupRes cache.LookupResult,
	contentType string,
	body []byte,
	promptTokens, completionTokens int64,
) {
	if s.cache == nil || len(body) == 0 {
		return
	}
	hdrsJSON, _ := json.Marshal(map[string]string{"Content-Type": contentType})
	_ = s.cache.Store(ctx, cache.StoreRequest{
		Lookup:           lookupReq,
		LookupRes:        lookupRes,
		HeadersJSON:      string(hdrsJSON),
		ResponseBody:     body,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
	})
}
