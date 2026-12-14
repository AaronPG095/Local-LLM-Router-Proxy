package proxy

import (
	"strings"
	"testing"
)

func TestTrimOversizedContextShortTextUnchanged(t *testing.T) {
	input := "short context"
	got, trimmed := TrimOversizedContext(input, 20)
	if trimmed || got != input {
		t.Fatalf("TrimOversizedContext() = (%q, %t), want (%q, false)", got, trimmed, input)
	}
}

func TestTrimOversizedContextPreservesHeadAndTail(t *testing.T) {
	input := strings.Repeat("h", 100) + strings.Repeat("x", 100) + strings.Repeat("t", 100)
	got, trimmed := TrimOversizedContext(input, 100)
	if !trimmed {
		t.Fatal("TrimOversizedContext() trimmed = false, want true")
	}
	if !strings.HasPrefix(got, strings.Repeat("h", 40)) {
		t.Fatalf("trimmed text does not preserve the first 40 runes: %q", got)
	}
	if !strings.HasSuffix(got, strings.Repeat("t", 60)) {
		t.Fatalf("trimmed text does not preserve the last 60 runes: %q", got)
	}
	if !strings.Contains(got, "\n[... trimmed 200 chars ...]\n") {
		t.Fatalf("trim marker missing or incorrect: %q", got)
	}
}
