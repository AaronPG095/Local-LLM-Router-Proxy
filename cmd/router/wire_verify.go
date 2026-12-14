package main

import (
	"os"
	"strings"
)

type ClientDelegationStatus struct {
	ClaudeCodeWired bool
	OpenAIWired     bool
	BaseURL         string
}

func VerifyClientDelegation(envGetter func(string) string, baseURL string) ClientDelegationStatus {
	if envGetter == nil {
		envGetter = os.Getenv
	}

	baseURL = trimSlash(baseURL)
	return ClientDelegationStatus{
		ClaudeCodeWired: strings.HasPrefix(envGetter("ANTHROPIC_BASE_URL"), baseURL),
		OpenAIWired:     strings.HasPrefix(envGetter("OPENAI_BASE_URL"), baseURL),
		BaseURL:         baseURL,
	}
}
