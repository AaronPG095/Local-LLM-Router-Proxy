package main

import "testing"

func TestIsNonChatModel(t *testing.T) {
	nonChat := []string{
		"nvidia/nv-embedqa-mistral-7b-v2",
		"whisper-large-v3",
		"meta-llama/llama-prompt-guard-2-22m",
		"nvidia/llama-3.1-nemotron-safety-guard-8b-v3",
		"canopylabs/orpheus-v1-english",
	}
	for _, id := range nonChat {
		if !isNonChatModel(id) {
			t.Errorf("expected %q to be filtered as non-chat", id)
		}
	}
	chat := []string{"qwen/qwen3.8-27b", "nvidia/nemotron-3.5-super-vl-120b-a12b", "command-a-03-2025"}
	for _, id := range chat {
		if isNonChatModel(id) {
			t.Errorf("expected %q to be kept as chat model", id)
		}
	}
}

func TestClassifyModelTier(t *testing.T) {
	if got := classifyModelTier("nvidia/nemotron-3.5-super-vl-120b-a12b"); got != "B" {
		t.Fatalf("expected Tier B, got %s", got)
	}
	if got := classifyModelTier("command-a-03-2025"); got != "B" {
		t.Fatalf("expected Tier B for command-a, got %s", got)
	}
	if got := classifyModelTier("gemini-3.1-flash-lite"); got != "A" {
		t.Fatalf("expected Tier A for flash-lite, got %s", got)
	}
}

func TestEvaluateCanaryResponse(t *testing.T) {
	if !evaluateCanaryResponse("json", `{"status":"ok"}`) {
		t.Fatal("expected json canary to pass")
	}
	if !evaluateCanaryResponse("code", `for i := 0; i < len(s); i++`) {
		t.Fatal("expected code canary to pass")
	}
	if !evaluateCanaryResponse("exact", "READY") {
		t.Fatal("expected exact canary to pass")
	}
	if evaluateCanaryResponse("exact", "Sure, READY!") {
		t.Fatal("expected noisy exact canary to fail")
	}
}
