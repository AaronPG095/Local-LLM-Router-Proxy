package router

import "strings"

var boundedFreeTasks = map[string]struct{}{
	"summarize":   {},
	"classify":    {},
	"extract":     {},
	"log_trim":    {},
	"commit_msg":  {},
	"pr_summary":  {},
	"explain":     {},
	"boilerplate": {},
	"draft_tests": {},
}

// IsBoundedFreeTask reports whether task is one of the bounded tasks suited to
// free/local routing.
func IsBoundedFreeTask(task string) bool {
	_, ok := boundedFreeTasks[strings.ToLower(strings.TrimSpace(task))]
	return ok
}

// EnforceFreeOnlyPolicy routes bounded tasks to the free router unless paid
// routing is explicitly allowed. Existing free-router and Ollama targets pass
// through unchanged.
func EnforceFreeOnlyPolicy(task string, target string, allowPaidOverride bool) string {
	if allowPaidOverride || !IsBoundedFreeTask(task) {
		return target
	}
	if target == "router/free" || strings.HasPrefix(target, "ollama:") {
		return target
	}
	return "router/free"
}
