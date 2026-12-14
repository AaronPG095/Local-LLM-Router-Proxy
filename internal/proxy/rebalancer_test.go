package proxy

import (
	"reflect"
	"testing"
	"time"
)

func TestRebalanceFreeCandidatesMovesCoolingProviderLast(t *testing.T) {
	tracker := NewProviderTracker()
	tracker.MarkCooldown("groq", "30", time.Now())

	candidates := []string{
		"groq:llama-3.3-70b",
		"nvidia:llama-3.3-70b",
		"ollama:gemma4:e4b",
	}
	want := []string{
		"nvidia:llama-3.3-70b",
		"ollama:gemma4:e4b",
		"groq:llama-3.3-70b",
	}
	if got := RebalanceFreeCandidates(candidates, tracker); !reflect.DeepEqual(got, want) {
		t.Fatalf("RebalanceFreeCandidates() = %v, want %v", got, want)
	}
}
