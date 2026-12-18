package cache

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
)

// TrigramEmbedder creates a lightweight, deterministic embedding from hashed character trigrams.
type TrigramEmbedder struct {
	dims int
}

// NewTrigramEmbedder creates a 256-dimensional trigram embedder.
func NewTrigramEmbedder() *TrigramEmbedder {
	return &TrigramEmbedder{dims: 256}
}

// Embed hashes normalized three-rune windows and L2-normalizes the resulting vector.
func (e *TrigramEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	dims := 256
	if e != nil && e.dims > 0 {
		dims = e.dims
	}
	vec := make([]float32, dims)
	runes := []rune("  " + strings.ToLower(strings.TrimSpace(CanonicalizePrompt(text))) + "  ")
	for i := 0; i+3 <= len(runes); i++ {
		h := fnv.New32a()
		_, _ = h.Write([]byte(string(runes[i : i+3])))
		vec[int(h.Sum32()%uint32(dims))] += 1
	}
	var norm float64
	for _, value := range vec {
		norm += float64(value) * float64(value)
	}
	if norm > 0 {
		scale := float32(1 / math.Sqrt(norm))
		for i := range vec {
			vec[i] *= scale
		}
	}
	return vec, nil
}
