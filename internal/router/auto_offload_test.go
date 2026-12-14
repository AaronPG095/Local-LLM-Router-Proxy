package router

import "testing"

func TestIsBoundedFreeTask(t *testing.T) {
	tasks := []string{
		"summarize", "classify", "extract", "log_trim", "commit_msg",
		"pr_summary", "explain", "boilerplate", "draft_tests",
	}
	for _, task := range tasks {
		t.Run(task, func(t *testing.T) {
			if !IsBoundedFreeTask(task) {
				t.Errorf("IsBoundedFreeTask(%q) = false, want true", task)
			}
		})
	}

	if !IsBoundedFreeTask("  SuMmArIzE  ") {
		t.Error("IsBoundedFreeTask should trim whitespace and ignore case")
	}
	if IsBoundedFreeTask("implement_feature") {
		t.Error("IsBoundedFreeTask(implement_feature) = true, want false")
	}
}

func TestEnforceFreeOnlyPolicy(t *testing.T) {
	tests := []struct {
		name              string
		task              string
		target            string
		allowPaidOverride bool
		want              string
	}{
		{
			name:   "bounded task is forced to free router",
			task:   "summarize",
			target: "openai:gpt-4.1",
			want:   "router/free",
		},
		{
			name:   "free router target passes through",
			task:   "classify",
			target: "router/free",
			want:   "router/free",
		},
		{
			name:   "Ollama target passes through",
			task:   "extract",
			target: "ollama:gemma4:e4b",
			want:   "ollama:gemma4:e4b",
		},
		{
			name:              "paid override preserves target",
			task:              "draft_tests",
			target:            "anthropic:claude",
			allowPaidOverride: true,
			want:              "anthropic:claude",
		},
		{
			name:   "non-bounded task preserves target",
			task:   "implement_feature",
			target: "openai:gpt-4.1",
			want:   "openai:gpt-4.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EnforceFreeOnlyPolicy(tt.task, tt.target, tt.allowPaidOverride); got != tt.want {
				t.Errorf("EnforceFreeOnlyPolicy(%q, %q, %t) = %q, want %q", tt.task, tt.target, tt.allowPaidOverride, got, tt.want)
			}
		})
	}
}
