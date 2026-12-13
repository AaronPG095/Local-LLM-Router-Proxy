package proxy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
)

type affinityEntry struct {
	target    router.RouteTarget
	expiresAt time.Time
}

// PrefixAffinity tracks SHA-256 prompt-prefix hashes to prefer warm provider/model targets.
type PrefixAffinity struct {
	mu         sync.RWMutex
	ttl        time.Duration
	maxEntries int
	entries    map[string]affinityEntry
}

// NewPrefixAffinity creates a bounded, TTL-expiring PrefixAffinity table.
func NewPrefixAffinity(ttl time.Duration, maxEntries int) *PrefixAffinity {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	if maxEntries <= 0 {
		maxEntries = 1024
	}
	return &PrefixAffinity{
		ttl:        ttl,
		maxEntries: maxEntries,
		entries:    make(map[string]affinityEntry),
	}
}

// ComputePrefixHash hashes the system prefix (or first non-empty message) of an OpenAI-format request.
// Returns "" if the prefix is shorter than 64 bytes or cannot be parsed.
func ComputePrefixHash(reqBody []byte) string {
	var parsed struct {
		Messages []struct {
			Role    string `json:"role"`
			Content any    `json:"content"`
		} `json:"messages"`
		System       json.RawMessage `json:"system"`
		Instructions string          `json:"instructions"`
		Input        string          `json:"input"`
	}
	if err := json.Unmarshal(reqBody, &parsed); err != nil {
		return ""
	}

	var b strings.Builder
	if len(parsed.Messages) == 0 && len(parsed.System) > 0 && string(parsed.System) != "null" {
		var systemText string
		if json.Unmarshal(parsed.System, &systemText) == nil {
			b.WriteString(systemText)
		} else {
			var blocks []struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(parsed.System, &blocks) == nil {
				for _, block := range blocks {
					b.WriteString(block.Text)
					b.WriteByte('\n')
				}
			}
		}
	}
	if len(parsed.Messages) == 0 && len(parsed.System) == 0 {
		if parsed.Instructions != "" {
			b.WriteString(parsed.Instructions)
		} else {
			b.WriteString(parsed.Input)
		}
	}
	for _, m := range parsed.Messages {
		if strings.EqualFold(strings.TrimSpace(m.Role), "system") {
			if txt, ok := m.Content.(string); ok && txt != "" {
				b.WriteString(txt)
				b.WriteByte('\n')
			}
		}
	}
	if b.Len() == 0 && len(parsed.Messages) > 0 {
		for _, m := range parsed.Messages {
			if txt, ok := m.Content.(string); ok && strings.TrimSpace(txt) != "" {
				b.WriteString(txt)
				break
			}
		}
	}
	prefix := b.String()
	if len(prefix) < 64 {
		return ""
	}
	if len(prefix) > 2048 {
		prefix = prefix[:2048]
	}
	sum := sha256.Sum256([]byte(prefix))
	return hex.EncodeToString(sum[:])
}

// Record stores target as the warm route for hash.
func (p *PrefixAffinity) Record(hash string, target router.RouteTarget, now time.Time) {
	if p == nil || hash == "" || target.Provider == "" || target.Model == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.entries) >= p.maxEntries {
		for k, v := range p.entries {
			if !now.Before(v.expiresAt) || len(p.entries) >= p.maxEntries {
				delete(p.entries, k)
				if len(p.entries) < p.maxEntries {
					break
				}
			}
		}
	}
	p.entries[hash] = affinityEntry{
		target:    target,
		expiresAt: now.Add(p.ttl),
	}
}

// Lookup returns the warm target for hash if present and unexpired.
func (p *PrefixAffinity) Lookup(hash string, now time.Time) (router.RouteTarget, bool) {
	if p == nil || hash == "" {
		return router.RouteTarget{}, false
	}
	p.mu.RLock()
	ent, ok := p.entries[hash]
	p.mu.RUnlock()
	if !ok || !now.Before(ent.expiresAt) {
		return router.RouteTarget{}, false
	}
	return ent.target, true
}

// PreferWarm promotes the warm target to index 0 if it is already in candidates.
func (p *PrefixAffinity) PreferWarm(candidates []router.RouteTarget, hash string, now time.Time) ([]router.RouteTarget, bool) {
	warm, ok := p.Lookup(hash, now)
	if !ok || len(candidates) <= 1 {
		return candidates, false
	}
	idx := -1
	for i, c := range candidates {
		if c.Provider == warm.Provider && c.Model == warm.Model {
			idx = i
			break
		}
	}
	if idx <= 0 {
		return candidates, idx == 0
	}
	out := make([]router.RouteTarget, 0, len(candidates))
	out = append(out, candidates[idx])
	out = append(out, candidates[:idx]...)
	out = append(out, candidates[idx+1:]...)
	return out, true
}
