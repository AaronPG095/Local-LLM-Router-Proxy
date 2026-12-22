package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/mcp"
)

func main() {
	srv := mcp.NewServer(resolveRouterURL(os.Getenv("LLM_ROUTER_URL")))
	go func() {
		_ = srv.EnsureProxyRunning(context.Background())
	}()
	if err := srv.Serve(os.Stdin, os.Stdout); err != nil {
		log.Fatalf("mcp serve error: %v", err)
	}
}

func resolveRouterURL(envVal string) string {
	if trimmed := strings.TrimSpace(envVal); trimmed != "" {
		return trimmed
	}
	return "http://127.0.0.1:8787"
}
