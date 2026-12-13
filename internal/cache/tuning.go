package cache

import "strings"

// TaskL2Policy returns task-specific semantic cache settings, applying defaults
// and clamping the similarity threshold to the supported range.
func TaskL2Policy(taskKind string, defaultThreshold float64, defaultTTLSeconds int) (threshold float64, ttlSeconds int) {
	if defaultThreshold <= 0 {
		defaultThreshold = 0.96
	}
	if defaultTTLSeconds <= 0 {
		defaultTTLSeconds = 3600
	}

	threshold = defaultThreshold
	ttlSeconds = defaultTTLSeconds
	switch strings.ToLower(strings.TrimSpace(taskKind)) {
	case "classify":
		threshold, ttlSeconds = 0.94, 14400
	case "extract":
		threshold, ttlSeconds = 0.96, 7200
	case "summarize":
		threshold, ttlSeconds = 0.95, 3600
	}

	if threshold < 0.92 {
		threshold = 0.92
	} else if threshold > 0.99 {
		threshold = 0.99
	}
	return threshold, ttlSeconds
}
