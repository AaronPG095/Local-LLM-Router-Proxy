package main

import "testing"

func TestVerifyClientDelegation(t *testing.T) {
	tests := []struct {
		name       string
		env        map[string]string
		claudeCode bool
		openAI     bool
	}{
		{
			name: "wired",
			env: map[string]string{
				"ANTHROPIC_BASE_URL": "http://localhost:8080/anthropic",
				"OPENAI_BASE_URL":    "http://localhost:8080/openai",
			},
			claudeCode: true,
			openAI:     true,
		},
		{
			name: "partial",
			env: map[string]string{
				"ANTHROPIC_BASE_URL": "http://localhost:8080/anthropic",
				"OPENAI_BASE_URL":    "https://api.openai.com/v1",
			},
			claudeCode: true,
			openAI:     false,
		},
		{
			name: "unwired",
			env: map[string]string{
				"ANTHROPIC_BASE_URL": "https://api.anthropic.com",
				"OPENAI_BASE_URL":    "https://api.openai.com/v1",
			},
			claudeCode: false,
			openAI:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := VerifyClientDelegation(func(key string) string { return tt.env[key] }, "http://localhost:8080/")
			if status.ClaudeCodeWired != tt.claudeCode {
				t.Errorf("ClaudeCodeWired = %t, want %t", status.ClaudeCodeWired, tt.claudeCode)
			}
			if status.OpenAIWired != tt.openAI {
				t.Errorf("OpenAIWired = %t, want %t", status.OpenAIWired, tt.openAI)
			}
			if status.BaseURL != "http://localhost:8080" {
				t.Errorf("BaseURL = %q, want %q", status.BaseURL, "http://localhost:8080")
			}
		})
	}
}
