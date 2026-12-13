package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/cache"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

// Server is the HTTP reverse proxy for LLM providers.
type Server struct {
	mu                 sync.RWMutex
	reloadMu           sync.Mutex
	adaptiveRollback   atomic.Bool
	banditExploreCount atomic.Int64
	banditExploitCount atomic.Int64
	privacyDivertCount atomic.Int64
	cfg                *config.Config
	store              *storage.Store
	recorder           *telemetry.Recorder
	guard              *budget.Guard
	engine             *router.Engine
	cache              *cache.Engine
	tracker            *ProviderTracker
	client             *http.Client
	privateClient      *http.Client
	freeCloudURL       string
	geminiFree         *geminiFreeAdapter
	affinity           *PrefixAffinity
	loopBreaker        *LoopBreaker
	reloadFn           func() error
	mux                *http.ServeMux
}

// NewServer constructs a proxy Server with configured timeouts, policy router, cache, and routes.
func NewServer(cfg *config.Config, store *storage.Store, recorder *telemetry.Recorder, guard *budget.Guard) *Server {
	dialTimeout := time.Duration(cfg.Server.ConnectTimeoutMs) * time.Millisecond
	firstByteTimeout := time.Duration(cfg.Server.FirstByteTimeoutMs) * time.Millisecond

	dialer := net.Dialer{Timeout: dialTimeout, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		ResponseHeaderTimeout: firstByteTimeout,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
	}
	eng, err := router.NewEngine(cfg)
	if err != nil {
		eng, _ = router.NewEngine(&config.Config{Providers: cfg.Providers, Routing: config.RoutingConfig{DefaultTarget: cfg.Routing.DefaultTarget, NeverDowngrade: cfg.Routing.NeverDowngrade}})
	}

	var embedder cache.Embedder
	if spec := strings.TrimSpace(cfg.Cache.L2Semantic.EmbeddingProvider); spec != "" {
		if t, ok := router.ParseTarget(spec); ok {
			if p, exists := cfg.Providers[t.Provider]; exists {
				embedder = cache.NewOllamaEmbedder(p.BaseURL, t.Model)
			}
		}
	}
	cacheEng := cache.NewEngine(store, cfg.Cache, embedder)

	s := &Server{
		cfg:           cfg,
		store:         store,
		recorder:      recorder,
		guard:         guard,
		engine:        eng,
		cache:         cacheEng,
		tracker:       NewProviderTracker(),
		client:        &http.Client{Transport: transport, CheckRedirect: refuseRedirect},
		privateClient: newLoopbackClient(transport.Clone(), dialer),
		freeCloudURL:  "https://openrouter.ai/api/v1",
		geminiFree:    newGeminiFreeAdapter(cfg),
		affinity:      NewPrefixAffinity(10*time.Minute, 1024),
		loopBreaker:   NewLoopBreaker(2*time.Minute, 5),
		mux:           http.NewServeMux(),
	}

	s.mux.HandleFunc("/healthz", s.handleHealthz)
	s.mux.HandleFunc("/metrics/summary", s.handleMetricsSummary)
	s.mux.HandleFunc("/cache", s.handleCache)
	s.mux.HandleFunc("/dashboard", s.handleDashboard)
	s.mux.HandleFunc("/api/dashboard", s.handleDashboardAPI)
	s.mux.HandleFunc("/admin/reload", s.handleAdminReload)
	s.mux.HandleFunc("/admin/adaptive/rollback", s.handleAdminAdaptiveRollback)
	s.mux.HandleFunc("/v1beta/models/", s.handleGemini)
	s.mux.HandleFunc("/v1/chat/completions", s.handleOpenAIChat)
	s.mux.HandleFunc("/v1/responses", s.handleOpenAIResponses)
	s.mux.HandleFunc("/v1/messages", s.handleAnthropicMessages)

	return s
}

func newLoopbackClient(transport *http.Transport, dialer net.Dialer) *http.Client {
	dialer.Control = func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			return fmt.Errorf("private upstream address is not loopback")
		}
		return nil
	}
	transport.DialContext = dialer.DialContext
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return fmt.Errorf("private upstream redirect refused")
		},
	}
}

// Handler returns the HTTP handler for the proxy server.
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleMetricsSummary(w http.ResponseWriter, r *http.Request) {
	st := s.snapshot()
	sum, err := s.store.GetMetricsSummary(r.Context(), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to query metrics summary")
		return
	}
	resp := struct {
		storage.MetricsSummary
		ProviderHealth map[string]ProviderHealth `json:"provider_health,omitempty"`
	}{
		MetricsSummary: sum,
		ProviderHealth: s.tracker.StatusSnapshot(st.cfg.Providers),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) handleCache(w http.ResponseWriter, r *http.Request) {
	st := s.snapshot()
	if r.Method != http.MethodDelete {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ns := strings.TrimSpace(r.URL.Query().Get("namespace"))
	deleted, err := st.cache.Purge(r.Context(), ns)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to purge cache")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"deleted": deleted})
}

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

type dispatchPlanOptions struct {
	RequestedModel  string
	TaskKind        string
	EstimatedTokens int
	AllowFreeCloud  bool
}

type dispatchPlan struct {
	Candidates       []router.RouteTarget
	Client           *http.Client
	ExpandedFreePool bool
}

// resolveDispatchPlan applies candidate eligibility and transport privacy policy
// once for every HTTP protocol adapter. Adapters retain request/response framing.
func (s *Server) resolveDispatchPlan(r *http.Request, dec router.Decision, budgetDec budget.Decision, opts dispatchPlanOptions) dispatchPlan {
	candidates := s.buildCandidates(r, dec, budgetDec)
	private := localPrivacy(r)
	expandedFreePool := false
	if !dec.NeverDowngrade {
		if pool, ok := s.expandFreePoolCandidates(opts.RequestedModel, private, opts.EstimatedTokens, opts.TaskKind); ok {
			candidates, expandedFreePool = pool, true
		}
	}
	client := s.upstreamClient(r)
	if (expandedFreePool || (dec.RuleName != "" && s.isAttestedProvider(dec.Primary.Provider))) && !private {
		client = s.client
	}
	if opts.AllowFreeCloud {
		if !s.blocksCloudPrimary(dec) {
			candidates = s.localChatCandidates(candidates)
		}
	} else if opts.RequestedModel == "router/local" && s.cfg.FreeCloud.VerifiedOnly && !dec.NeverDowngrade {
		if target, ok := router.ParseTarget(s.cfg.Routing.DefaultTarget); ok && router.IsLocalProvider(s.cfg.Providers[target.Provider]) {
			for i, candidate := range candidates {
				if candidate.Model == opts.RequestedModel {
					candidates[i] = target
				}
			}
		}
	}
	return dispatchPlan{Candidates: candidates, Client: client, ExpandedFreePool: expandedFreePool}
}

func (s *Server) buildCandidates(r *http.Request, dec router.Decision, budgetDec budget.Decision) []router.RouteTarget {
	if s.blocksCloudPrimary(dec) {
		return nil
	}
	var candidates []router.RouteTarget
	if budgetDec.Action == "downgrade" && budgetDec.DowngradeTarget != "" {
		if dt, ok := router.ParseTarget(budgetDec.DowngradeTarget); ok {
			candidates = append(candidates, dt)
		}
	}
	candidates = append(candidates, dec.Primary)
	candidates = append(candidates, dec.Fallbacks...)
	if s.loopbackOnly(r) {
		local := candidates[:0]
		for _, candidate := range candidates {
			if router.IsLocalProvider(s.cfg.Providers[candidate.Provider]) ||
				(!localPrivacy(r) && dec.RuleName != "" && s.isAttestedProvider(candidate.Provider)) {
				local = append(local, candidate)
			}
		}
		if len(local) == 0 && s.cfg.FreeCloud.VerifiedOnly && !dec.NeverDowngrade {
			if target, ok := router.ParseTarget(s.cfg.Routing.DefaultTarget); ok && router.IsLocalProvider(s.cfg.Providers[target.Provider]) {
				local = append(local, target)
			}
		}
		return local
	}
	return candidates
}

func (s *Server) blocksCloudPrimary(dec router.Decision) bool {
	if !s.cfg.FreeCloud.VerifiedOnly || !dec.NeverDowngrade {
		return false
	}
	if router.IsLocalProvider(s.cfg.Providers[dec.PrimaryBeforePrivacy.Provider]) {
		return false
	}
	return !(dec.RuleName != "" && s.isAttestedProvider(dec.PrimaryBeforePrivacy.Provider))
}

func localPrivacy(r *http.Request) bool {
	return router.HasLocalPrivacy(r.Header)
}

func (s *Server) loopbackOnly(r *http.Request) bool {
	return s.cfg.FreeCloud.VerifiedOnly || localPrivacy(r)
}

func (s *Server) upstreamClient(r *http.Request) *http.Client {
	if s.loopbackOnly(r) {
		return s.privateClient
	}
	return s.client
}

func (s *Server) computeSavings(baselineProvider, baselineModel, routedProvider, routedModel string, promptTokens, completionTokens, cachedTokens int64, actualCost float64) (baselineCost, savedCost float64, savedTokens int64) {
	baselinePricing, ok := s.cfg.LookupPricing(baselineProvider, baselineModel)
	if !ok && (isFreePoolAlias(baselineModel) || baselineModel == "router/local" || baselineModel == "router/long") {
		baselinePricing, ok = s.cfg.Telemetry.BaselinePricingPer1M, true
		if baselinePricing == (config.ModelPricing{}) {
			baselinePricing = config.ModelPricing{Input: 3, Output: 15, CachedInput: 0.30}
		}
	}
	if ok {
		baselineCost = telemetry.CalculateCost(baselinePricing, promptTokens, completionTokens, cachedTokens)
	} else {
		baselineCost = actualCost
	}
	if baselineCost > actualCost {
		savedCost = baselineCost - actualCost
	}
	if p, ok := s.cfg.Providers[routedProvider]; ok && p.Type == "openai_compatible" && actualCost == 0 {
		savedTokens = promptTokens + completionTokens
	}
	return baselineCost, savedCost, savedTokens
}

func extractScopes(r *http.Request) (projectID, sessionID string) {
	projectID = strings.TrimSpace(r.Header.Get("X-Router-Project"))
	if projectID == "" {
		projectID = "default"
	}
	sessionID = strings.TrimSpace(r.Header.Get("X-Router-Session"))
	if sessionID == "" {
		sessionID = "default"
	}
	return projectID, sessionID
}

func copyRequestHeaders(src, dst http.Header) {
	for k, vals := range src {
		if isHopByHop(k) || strings.EqualFold(k, "Accept-Encoding") || strings.HasPrefix(strings.ToLower(k), "x-router-") {
			continue
		}
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}

func copyResponseHeaders(src, dst http.Header) {
	for k, vals := range src {
		if isHopByHop(k) || strings.EqualFold(k, "Content-Length") {
			continue
		}
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}

func isHopByHop(h string) bool {
	switch strings.ToLower(h) {
	case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization",
		"te", "trailers", "transfer-encoding", "upgrade", "host":
		return true
	}
	return false
}

func setSkipReasonsHeader(w http.ResponseWriter, reasons []string) {
	if len(reasons) > 0 {
		w.Header().Set("X-Router-Skip-Reasons", strings.Join(reasons, ","))
	}
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"message": msg,
			"code":    status,
		},
	})
}
