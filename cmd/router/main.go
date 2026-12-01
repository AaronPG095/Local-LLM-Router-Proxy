package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/proxy"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		runStats(os.Args[2:])
		return
	}
	cfgPath := flag.String("config", "router.config.yaml", "path to router YAML config")
	credentialStore := flag.String("credential-store", os.Getenv("LLM_ROUTER_CREDENTIAL_STORE"), "override the Windows DPAPI credential store path")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := cfg.LoadCredentials(*credentialStore); err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store, err := storage.Open(cfg.Telemetry.SQLitePath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()

	recorder, err := telemetry.NewRecorder(store, cfg.Telemetry.JSONLPath)
	if err != nil {
		log.Fatalf("init telemetry recorder: %v", err)
	}

	guard := budget.NewGuard(store, cfg.Budgets)
	srv := proxy.NewServer(cfg, store, recorder, guard)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: srv.Handler(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Local LLM Router Proxy listening on http://%s", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down proxy...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func runStats(args []string) {
	fs := flag.NewFlagSet("stats", flag.ExitOnError)
	cfgPath := fs.String("config", "router.config.yaml", "path to router YAML config")
	_ = fs.Parse(args)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	store, err := storage.Open(cfg.Telemetry.SQLitePath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	sum, err := store.GetMetricsSummary(ctx, 0)
	if err != nil {
		log.Fatalf("query metrics summary: %v", err)
	}
	providers, err := store.GetProviderStats(ctx, 0)
	if err != nil {
		log.Fatalf("query provider stats: %v", err)
	}

	fmt.Println("# Local LLM Router Proxy — Telemetry Stats")
	fmt.Printf("- Total requests: %d (cache hit rate: %.1f%%)\n", sum.TotalRequests, sum.CacheHitRate*100)
	fmt.Printf("- Total tokens: %d (zero-cost: %d / %.1f%%)\n", sum.PromptTokens+sum.CompletionTokens, sum.ZeroCostTokens, sum.ZeroCostTokensPct)
	fmt.Printf("- Estimated cost: $%.4f | Saved: $%.4f\n", sum.EstimatedCostUSD, sum.SavedCostUSD)
	fmt.Printf("- Latency p50/p95: %dms / %dms\n\n", sum.P50TotalMs, sum.P95TotalMs)

	fmt.Println("| Provider | Requests | Errors | Total Tokens | Avg Latency |")
	fmt.Println("| :--- | ---: | ---: | ---: | ---: |")
	for _, p := range providers {
		fmt.Printf("| %s | %d | %d | %d | %dms |\n", p.Provider, p.Requests, p.ErrorRequests, p.TotalTokens, p.AvgLatencyMs)
	}
}
