package proxy

import (
	"crypto/sha256"
	"sync"
	"time"
)

// LoopBreaker tracks repeated request bodies per session without retaining prompts.
type LoopBreaker struct {
	mu         sync.Mutex
	window     time.Duration
	maxRepeats int
	hits       map[string][]time.Time
}

// NewLoopBreaker constructs a LoopBreaker. Non-positive settings use safe defaults.
func NewLoopBreaker(window time.Duration, maxRepeats int) *LoopBreaker {
	if window <= 0 {
		window = 2 * time.Minute
	}
	if maxRepeats <= 0 {
		maxRepeats = 5
	}
	return &LoopBreaker{
		window:     window,
		maxRepeats: maxRepeats,
		hits:       make(map[string][]time.Time),
	}
}

// CheckAndRecord records a request fingerprint and reports whether it exceeds the limit.
func (b *LoopBreaker) CheckAndRecord(sessionID string, reqBody []byte, now time.Time) (blocked bool, count int) {
	digest := sha256.Sum256(reqBody)
	key := sessionID + ":" + string(digest[:])
	cutoff := now.Add(-b.window)

	b.mu.Lock()
	defer b.mu.Unlock()

	previous := b.hits[key]
	kept := previous[:0]
	for _, hit := range previous {
		if !hit.Before(cutoff) {
			kept = append(kept, hit)
		}
	}
	kept = append(kept, now)
	b.hits[key] = kept
	count = len(kept)
	return count > b.maxRepeats, count
}
