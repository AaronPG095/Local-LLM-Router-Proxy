package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/budget"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/proxy"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/telemetry"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "doctor" {
		runDoctor(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		runStats(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "report" {
		runReport(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "wire" {
		runWire(os.Args[2:])
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "eval" {
		if err := runEvalWithDeps(os.Args[2:], http.DefaultClient, nil, os.Stdout); err != nil {
			log.Fatalf("eval: %v", err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "steward" {
		if err := runSteward(os.Args[2:], http.DefaultClient, os.Stdout); err != nil {
			log.Fatalf("steward: %v", err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "ceremony" {
		if err := runCeremony(os.Args[2:], http.DefaultClient, os.Stdin, os.Stdout); err != nil {
			log.Fatalf("ceremony: %v", err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "smoke" {
		if err := runSmoke(os.Args[2:], http.DefaultClient, os.Stdout); err != nil {
			log.Fatalf("smoke: %v", err)
		}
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
	if cfg.Telemetry.OTLPEndpoint != "" {
		recorder.SetOTLPExporter(cfg.Telemetry.OTLPEndpoint)
	}

	guard := budget.NewGuard(store, cfg.Budgets)
	srv := proxy.NewServer(cfg, store, recorder, guard)
	srv.SetConfigReloader(*cfgPath, *credentialStore)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: srv.Handler(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go srv.StartConfigWatcher(ctx, *cfgPath, *credentialStore, 2*time.Second)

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

func runSmoke(args []string, client *http.Client, out io.Writer) error {
	fs := flag.NewFlagSet("smoke", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	baseURL := fs.String("proxy", "http://127.0.0.1:8787", "router base URL")
	freeOnly := fs.Bool("free-only", true, "use only free models")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return RunSmoke(context.Background(), *baseURL, client, *freeOnly, out)
}

func runSteward(args []string, client *http.Client, out io.Writer) error {
	fs := flag.NewFlagSet("steward", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	baseURL := fs.String("proxy", "http://127.0.0.1:8787", "router base URL")
	cfgPath := fs.String("config", "router.config.yaml", "router config path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	store, err := storage.Open(cfg.Telemetry.SQLitePath)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}
	defer store.Close()
	return RunSteward(context.Background(), *baseURL, client, store, out)
}

func runCeremony(args []string, client *http.Client, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("ceremony", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	task := fs.String("task", "commit_msg", "ceremony task: commit_msg, pr_summary, or review_summary")
	baseURL := fs.String("proxy", "http://127.0.0.1:8787", "router base URL")
	input := fs.String("input", "", "input text (defaults to stdin)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	inputProvided := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "input" {
			inputProvided = true
		}
	})
	prompt := *input
	if !inputProvided {
		data, err := io.ReadAll(in)
		if err != nil {
			return fmt.Errorf("read ceremony input: %w", err)
		}
		prompt = string(data)
	}
	return RunCeremony(context.Background(), *baseURL, client, *task, prompt, out)
}

func runReport(args []string) {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	cfgPath := fs.String("config", "router.config.yaml", "path to router YAML config")
	month := fs.String("month", "", "month to report in YYYY-MM format (defaults to current UTC month)")
	format := fs.String("format", "md", "report format: md or csv")
	weekly := fs.Bool("weekly", false, "emit 7-day cross-repo savings digest")
	_ = fs.Parse(args)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load report config: %v", err)
	}
	store, err := storage.Open(cfg.Telemetry.SQLitePath)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()
	if *weekly {
		if err := RunWeeklyReport(context.Background(), store, time.Now().UTC(), *format, os.Stdout); err != nil {
			log.Fatalf("weekly report: %v", err)
		}
		return
	}
	if err := RunReport(context.Background(), store, *month, *format, os.Stdout); err != nil {
		log.Fatalf("report: %v", err)
	}
}

func runDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	cfgPath := fs.String("config", "router.config.yaml", "path to router YAML config")
	credentialStore := fs.String("credential-store", os.Getenv("LLM_ROUTER_CREDENTIAL_STORE"), "override the Windows DPAPI credential store path")
	asJSON := fs.Bool("json", false, "output JSON")
	strict := fs.Bool("strict", false, "exit non-zero when any doctor check warns or fails")
	_ = fs.Parse(args)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load doctor config: invalid or unreadable configuration")
	}
	if err := cfg.LoadCredentials(*credentialStore); err != nil {
		log.Fatalf("load doctor credentials: credential store unavailable")
	}
	report := proxy.Doctor(context.Background(), cfg)
	if *strict && !report.ReadyForStrict() {
		fmt.Fprintln(os.Stderr, "doctor --strict: one or more checks reported a warning, failure, or error")
		os.Exit(1)
	}
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
			log.Fatalf("write doctor JSON: %v", err)
		}
		return
	}
	fmt.Println("# Local LLM Router Doctor")
	fmt.Printf("\nLive provider health available: %t\n\n", report.LiveHealthAvailable)
	fmt.Println("| Provider | Credential present | Free-pool eligible | Reason | Daily headroom |")
	fmt.Println("| --- | --- | --- | --- | ---: |")
	for _, p := range report.Providers {
		headroom := "—"
		if p.Health != nil && p.Health.DayHeadroomPct != nil {
			headroom = fmt.Sprintf("%.1f%%", *p.Health.DayHeadroomPct)
		}
		fmt.Printf("| %s | %t | %t | %s | %s |\n", strings.ReplaceAll(p.Name, "|", "\\|"), p.CredentialPresent, p.FreePoolEligible, p.Reason, headroom)
	}
	fallback := report.LocalFallback
	fmt.Printf("\nLocal fallback: %t (%s)", fallback.Ready, fallback.Reason)
	if fallback.Provider != "" {
		fmt.Printf(" — %s:%s", fallback.Provider, fallback.Model)
	}
	fmt.Println()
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

	shadowSum, err := store.GetShadowSummary(ctx, 0)
	if err == nil {
		ar := cfg.FreeCloud.AdaptiveRouting
		ver := ar.ProfileVersion
		if ver == "" {
			ver = "static"
		}
		fmt.Printf("\n## Adaptive Routing (profile=%s, enabled=%t, rollback=%t)\n", ver, ar.Enabled, ar.RollbackToStatic)
		fmt.Printf("- Promoted tasks: %v | Canary tasks: %v\n", ar.PromotedTasks, ar.CanaryTasks)
		fmt.Printf("- Shadow samples: %d (diff rate: %.1f%%, avg predicted delta: %dms)\n", shadowSum.TotalSamples, shadowSum.DiffRate*100, shadowSum.AvgPredictedLatencyDeltaMs)
	}
}
