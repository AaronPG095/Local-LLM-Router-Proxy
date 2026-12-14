package proxy

import "strings"

// RebalanceFreeCandidates moves providers in cooldown behind healthy candidates.
func RebalanceFreeCandidates(candidates []string, tracker *ProviderTracker) []string {
	if tracker == nil {
		return append([]string(nil), candidates...)
	}

	healthy := make([]string, 0, len(candidates))
	cooling := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		provider := strings.SplitN(candidate, ":", 2)[0]
		if tracker.IsInCooldown(provider) {
			cooling = append(cooling, candidate)
		} else {
			healthy = append(healthy, candidate)
		}
	}
	return append(healthy, cooling...)
}
