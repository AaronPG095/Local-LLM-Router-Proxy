package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps a WAL-mode SQLite database for telemetry, budgets, and caching.
type Store struct {
	db *sql.DB
}

// RequestLog represents a single row in requests_log.
type RequestLog struct {
	ID               string  `json:"id"`
	TsUTC            int64   `json:"ts_utc"`
	ProjectID        string  `json:"project_id"`
	SessionID        string  `json:"session_id"`
	APIFormat        string  `json:"api_format"`
	RequestedModel   string  `json:"requested_model"`
	RoutedProvider   string  `json:"routed_provider"`
	RoutedModel      string  `json:"routed_model"`
	RouteRule        string  `json:"route_rule"`
	FallbackAttempts int     `json:"fallback_attempts"`
	IsStream         bool    `json:"is_stream"`
	StatusCode       int     `json:"status_code"`
	ErrorCode        string  `json:"error_code"`
	CacheStatus      string  `json:"cache_status"`
	CacheSimilarity  float64 `json:"cache_similarity,omitempty"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	CachedTokens     int64   `json:"cached_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
	BaselineCostUSD  float64 `json:"baseline_cost_usd"`
	SavedCostUSD     float64 `json:"saved_cost_usd"`
	SavedTokens      int64   `json:"saved_tokens"`
	TTFBMs           int64   `json:"ttfb_ms"`
	TotalMs          int64   `json:"total_ms"`
	ProxyOverheadMs  int64   `json:"proxy_overhead_ms"`
}

// BudgetUsage represents current usage for a budget scope and window.
type BudgetUsage struct {
	ScopeType      string
	ScopeKey       string
	WindowStartUTC int64
	TotalTokens    int64
	TotalCostUSD   float64
	RequestCount   int64
	UpdatedAtUTC   int64
}

// BudgetReservation reports projected usage, including the requested estimate.
type BudgetReservation struct {
	Reserved     bool
	Session      BudgetUsage
	ProjectDaily BudgetUsage
}

const budgetReservationMaxAge = time.Hour

// MetricsSummary aggregates telemetry for TokenHUD and /metrics/summary.
type MetricsSummary struct {
	TotalRequests          int64   `json:"total_requests"`
	CacheHits              int64   `json:"cache_hits"`
	CacheHitRate           float64 `json:"cache_hit_rate"`
	CacheEligibleRequests  int64   `json:"cache_eligible_requests"`
	EligibleCacheHitRate   float64 `json:"eligible_cache_hit_rate"`
	PromptTokens           int64   `json:"prompt_tokens"`
	CompletionTokens       int64   `json:"completion_tokens"`
	CachedTokens           int64   `json:"cached_tokens"`
	SavedTokens            int64   `json:"saved_tokens"`
	EstimatedCostUSD       float64 `json:"estimated_cost_usd"`
	SavedCostUSD           float64 `json:"saved_cost_usd"`
	ZeroCostTokens         int64   `json:"zero_cost_tokens"`
	ZeroCostTokensPct      float64 `json:"zero_cost_tokens_pct"`
	FreePoolUtilizationPct float64 `json:"free_pool_utilization_pct"`
	PaidFallbackCount      int64   `json:"paid_fallback_count"`
	P50TotalMs             int64   `json:"p50_total_ms"`
	P95TotalMs             int64   `json:"p95_total_ms"`
	P50OverheadMs          int64   `json:"p50_overhead_ms"`
	P95OverheadMs          int64   `json:"p95_overhead_ms"`
}

// Open opens (or creates) the SQLite database in WAL mode and runs idempotent migrations.
func Open(dbPath string) (*Store, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite parent dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}

	// Single writer connection avoids SQLITE_BUSY contention under WAL mode.
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA synchronous=NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec %q: %w", p, err)
		}
	}

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}

	store := &Store{db: db}
	if err := store.ExpireStaleReservations(context.Background(), budgetReservationMaxAge.Milliseconds()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("expire stale budget reservations: %w", err)
	}
	return store, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB returns the underlying *sql.DB for testing or advanced queries.
func (s *Store) DB() *sql.DB {
	return s.db
}

func migrate(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS requests_log (
    id                 TEXT PRIMARY KEY,
    ts_utc             INTEGER NOT NULL,
    project_id         TEXT NOT NULL DEFAULT 'default',
    session_id         TEXT NOT NULL DEFAULT 'default',
    api_format         TEXT NOT NULL,
    requested_model    TEXT NOT NULL,
    routed_provider    TEXT NOT NULL,
    routed_model       TEXT NOT NULL,
    route_rule         TEXT,
    fallback_attempts  INTEGER NOT NULL DEFAULT 0,
    is_stream          INTEGER NOT NULL DEFAULT 0,
    status_code        INTEGER NOT NULL,
    error_code         TEXT,
    cache_status       TEXT NOT NULL DEFAULT 'miss',
    cache_similarity   REAL,
    prompt_tokens      INTEGER NOT NULL DEFAULT 0,
    completion_tokens  INTEGER NOT NULL DEFAULT 0,
    cached_tokens      INTEGER NOT NULL DEFAULT 0,
    estimated_cost_usd REAL NOT NULL DEFAULT 0.0,
    baseline_cost_usd  REAL NOT NULL DEFAULT 0.0,
    saved_cost_usd     REAL NOT NULL DEFAULT 0.0,
    saved_tokens       INTEGER NOT NULL DEFAULT 0,
    ttfb_ms            INTEGER NOT NULL DEFAULT 0,
    total_ms           INTEGER NOT NULL DEFAULT 0,
    proxy_overhead_ms  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_req_ts ON requests_log(ts_utc);
CREATE INDEX IF NOT EXISTS idx_req_project_ts ON requests_log(project_id, ts_utc);
CREATE INDEX IF NOT EXISTS idx_req_session_ts ON requests_log(session_id, ts_utc);

CREATE TABLE IF NOT EXISTS budget_usage (
    scope_type       TEXT NOT NULL,
    scope_key        TEXT NOT NULL,
    window_start_utc INTEGER NOT NULL,
    total_tokens     INTEGER NOT NULL DEFAULT 0,
    total_cost_usd   REAL NOT NULL DEFAULT 0.0,
    request_count    INTEGER NOT NULL DEFAULT 0,
    updated_at_utc   INTEGER NOT NULL,
    PRIMARY KEY (scope_type, scope_key, window_start_utc)
);

CREATE TABLE IF NOT EXISTS budget_reservations (
    attempt_id        TEXT PRIMARY KEY NOT NULL,
    project_id        TEXT NOT NULL,
    session_id        TEXT NOT NULL,
    reserved_tokens   INTEGER NOT NULL,
    reserved_cost_usd REAL NOT NULL,
    created_at_ms     INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_budget_res_session ON budget_reservations(session_id, created_at_ms);
CREATE INDEX IF NOT EXISTS idx_budget_res_project ON budget_reservations(project_id, created_at_ms);
CREATE INDEX IF NOT EXISTS idx_budget_res_created ON budget_reservations(created_at_ms);

CREATE TABLE IF NOT EXISTS shadow_routes (
    id                        INTEGER PRIMARY KEY AUTOINCREMENT,
    ts_utc                    INTEGER NOT NULL,
    task_kind                 TEXT NOT NULL DEFAULT '',
    requested_model           TEXT NOT NULL,
    estimated_tokens          INTEGER NOT NULL DEFAULT 0,
    static_provider           TEXT NOT NULL,
    static_model              TEXT NOT NULL,
    shadow_provider           TEXT NOT NULL,
    shadow_model              TEXT NOT NULL,
    differs                   INTEGER NOT NULL DEFAULT 0,
    reason                    TEXT NOT NULL DEFAULT '',
    predicted_latency_delta_ms INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_shadow_routes_ts ON shadow_routes(ts_utc);
CREATE INDEX IF NOT EXISTS idx_shadow_routes_task ON shadow_routes(task_kind, ts_utc);

CREATE TABLE IF NOT EXISTS cache_entries (
    cache_key             TEXT PRIMARY KEY,
    route_namespace       TEXT NOT NULL,
    api_format            TEXT NOT NULL,
    model                 TEXT NOT NULL,
    is_stream             INTEGER NOT NULL DEFAULT 0,
    response_headers_json TEXT NOT NULL,
    response_body         BLOB NOT NULL,
    prompt_tokens         INTEGER NOT NULL DEFAULT 0,
    completion_tokens     INTEGER NOT NULL DEFAULT 0,
    embedding             BLOB,
    created_at_utc        INTEGER NOT NULL,
    expires_at_utc        INTEGER NOT NULL,
    hit_count             INTEGER NOT NULL DEFAULT 0,
    last_hit_at_utc       INTEGER
);
CREATE INDEX IF NOT EXISTS idx_cache_expiry ON cache_entries(expires_at_utc);
CREATE INDEX IF NOT EXISTS idx_cache_ns_expiry ON cache_entries(route_namespace, expires_at_utc);

CREATE TABLE IF NOT EXISTS eval_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ts_utc INTEGER NOT NULL,
    model TEXT NOT NULL,
    task_kind TEXT NOT NULL,
    passed INTEGER NOT NULL,
    latency_ms INTEGER NOT NULL,
    error_msg TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_eval_runs_ts ON eval_runs(ts_utc);

CREATE TABLE IF NOT EXISTS control_overrides (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at_utc INTEGER NOT NULL
);
`
	_, err := db.Exec(schema)
	return err
}

// InsertRequestLog writes a single request telemetry row.
func (s *Store) InsertRequestLog(ctx context.Context, r RequestLog) error {
	isStreamInt := 0
	if r.IsStream {
		isStreamInt = 1
	}
	if r.CacheStatus == "" {
		r.CacheStatus = "miss"
	}
	if r.ProjectID == "" {
		r.ProjectID = "default"
	}
	if r.SessionID == "" {
		r.SessionID = "default"
	}

	const q = `
INSERT INTO requests_log (
    id, ts_utc, project_id, session_id, api_format, requested_model,
    routed_provider, routed_model, route_rule, fallback_attempts, is_stream,
    status_code, error_code, cache_status, cache_similarity,
    prompt_tokens, completion_tokens, cached_tokens,
    estimated_cost_usd, baseline_cost_usd, saved_cost_usd, saved_tokens,
    ttfb_ms, total_ms, proxy_overhead_ms
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, q,
		r.ID, r.TsUTC, r.ProjectID, r.SessionID, r.APIFormat, r.RequestedModel,
		r.RoutedProvider, r.RoutedModel, r.RouteRule, r.FallbackAttempts, isStreamInt,
		r.StatusCode, r.ErrorCode, r.CacheStatus, r.CacheSimilarity,
		r.PromptTokens, r.CompletionTokens, r.CachedTokens,
		r.EstimatedCostUSD, r.BaselineCostUSD, r.SavedCostUSD, r.SavedTokens,
		r.TTFBMs, r.TotalMs, r.ProxyOverheadMs,
	)
	return err
}

// AddBudgetUsage atomically increments token, cost, and request counters for a budget scope.
