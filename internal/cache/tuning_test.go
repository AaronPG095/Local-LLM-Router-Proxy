package cache

import "testing"

func TestTaskL2PolicyTaskOverrides(t *testing.T) {
	tests := []struct {
		task      string
		threshold float64
		ttl       int
	}{
		{"classify", 0.94, 14400},
		{"extract", 0.96, 7200},
		{"summarize", 0.95, 3600},
	}
	for _, tt := range tests {
		t.Run(tt.task, func(t *testing.T) {
			threshold, ttl := TaskL2Policy(tt.task, 0.97, 900)
			if threshold != tt.threshold || ttl != tt.ttl {
				t.Fatalf("TaskL2Policy(%q) = (%v, %d), want (%v, %d)", tt.task, threshold, ttl, tt.threshold, tt.ttl)
			}
		})
	}
}

func TestTaskL2PolicyFallbackAndThresholdClamping(t *testing.T) {
	tests := []struct {
		name     string
		task     string
		input    float64
		inputTTL int
		want     float64
		wantTTL  int
	}{
		{name: "unknown task", task: "translate", input: 0.97, inputTTL: 1800, want: 0.97, wantTTL: 1800},
		{name: "empty task and defaults", task: "", input: 0, inputTTL: 0, want: 0.96, wantTTL: 3600},
		{name: "lower clamp", task: "unknown", input: 0.1, inputTTL: 120, want: 0.92, wantTTL: 120},
		{name: "upper clamp", task: "unknown", input: 1.2, inputTTL: 120, want: 0.99, wantTTL: 120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			threshold, ttl := TaskL2Policy(tt.task, tt.input, tt.inputTTL)
			if threshold != tt.want || ttl != tt.wantTTL {
				t.Fatalf("TaskL2Policy(%q, %v, %d) = (%v, %d), want (%v, %d)", tt.task, tt.input, tt.inputTTL, threshold, ttl, tt.want, tt.wantTTL)
			}
		})
	}
}
