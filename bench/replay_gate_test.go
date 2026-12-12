package main

import (
	"strings"
	"testing"
	"time"
)

func TestRunReplayGateCleanWorkloadsPassRatchet(t *testing.T) {
	result, err := RunReplayGate()
	if err != nil {
		t.Fatalf("RunReplayGate() error = %v", err)
	}
	if result.Version != ReplayWorkloadVersion || result.TotalCases != 5 || result.PassedCases != result.TotalCases {
		t.Fatalf("unexpected replay result: %+v", result)
	}
	if result.FallbackFrequency != 0 {
		t.Fatalf("fallback frequency = %v, want 0", result.FallbackFrequency)
	}
}

func TestRunReplayGateRejectsRegressions(t *testing.T) {
	t.Run("quality", func(t *testing.T) {
		opts := replayGateOptions{thresholds: ReplayGateBaseline, badQuality: true}
		if _, err := runReplayGate(opts); err == nil || !strings.Contains(err.Error(), "pass rate") {
			t.Fatal("expected quality regression to fail gate")
		}
	})
	t.Run("fallback", func(t *testing.T) {
		opts := replayGateOptions{thresholds: ReplayGateBaseline, failPrimary: true}
		result, err := runReplayGate(opts)
		if err == nil || !strings.Contains(err.Error(), "fallback frequency") {
			t.Fatalf("expected fallback regression to fail gate, result=%+v err=%v", result, err)
		}
	})
	t.Run("latency", func(t *testing.T) {
		thresholds := ReplayGateBaseline
		thresholds.MaxP95TTFB = 5 * time.Millisecond
		opts := replayGateOptions{thresholds: thresholds, upstreamDelay: 20 * time.Millisecond}
		if _, err := runReplayGate(opts); err == nil || !strings.Contains(err.Error(), "p95 TTFB") {
			t.Fatal("expected p95 TTFB regression to fail gate")
		}
	})
}
