package cache

import (
	"context"
	"math"
	"testing"
)

func TestCanonicalizePrompt(t *testing.T) {
	input := "at 2026-12-18T10:30:00Z, then 2026-12-18T11:30:00+01:00; id 550e8400-e29b-41d4-a716-446655440000"
	want := "at <TIMESTAMP>, then <TIMESTAMP>; id <UUID>"
	if got := CanonicalizePrompt(input); got != want {
		t.Fatalf("CanonicalizePrompt() = %q, want %q", got, want)
	}
}

func TestCanonicalizePromptEmbedsIdentically(t *testing.T) {
	first := "run at 2026-12-18T10:30:00Z for 550e8400-e29b-41d4-a716-446655440000"
	second := "run at 2027-01-19T12:40:00+01:00 for 123e4567-e89b-12d3-a456-426614174000"
	embedder := NewTrigramEmbedder()
	firstVector, err := embedder.Embed(context.Background(), first)
	if err != nil {
		t.Fatal(err)
	}
	secondVector, err := embedder.Embed(context.Background(), second)
	if err != nil {
		t.Fatal(err)
	}
	var dot, firstNorm, secondNorm float64
	for i := range firstVector {
		dot += float64(firstVector[i] * secondVector[i])
		firstNorm += float64(firstVector[i] * firstVector[i])
		secondNorm += float64(secondVector[i] * secondVector[i])
	}
	cosine := dot / math.Sqrt(firstNorm*secondNorm)
	if cosine != 1.0 {
		t.Fatalf("cosine similarity = %v, want 1.0", cosine)
	}
	firstKey := CanonicalKey("openai_chat", "model", false, []byte(`{"prompt":"`+first+`"}`))
	secondKey := CanonicalKey("openai_chat", "model", false, []byte(`{"prompt":"`+second+`"}`))
	if firstKey == secondKey {
		t.Fatal("L1 exact keys matched prompts with different timestamps and UUIDs")
	}
}
