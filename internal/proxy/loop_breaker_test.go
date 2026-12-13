package proxy

import (
	"testing"
	"time"
)

func TestLoopBreakerAllowsMaxRepeatsAndBlocksNext(t *testing.T) {
	breaker := NewLoopBreaker(time.Minute, 3)
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	for i := 1; i <= 3; i++ {
		blocked, count := breaker.CheckAndRecord("session", []byte(`{"prompt":"same"}`), now.Add(time.Duration(i)*time.Second))
		if blocked || count != i {
			t.Fatalf("repeat %d: got blocked=%v count=%d", i, blocked, count)
		}
	}
	blocked, count := breaker.CheckAndRecord("session", []byte(`{"prompt":"same"}`), now.Add(4*time.Second))
	if !blocked || count != 4 {
		t.Fatalf("repeat 4: got blocked=%v count=%d, want blocked=true count=4", blocked, count)
	}
}

func TestLoopBreakerResetsAfterWindowExpiry(t *testing.T) {
	breaker := NewLoopBreaker(time.Minute, 1)
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	body := []byte(`{"prompt":"same"}`)
	breaker.CheckAndRecord("session", body, now)
	blocked, count := breaker.CheckAndRecord("session", body, now.Add(time.Minute+time.Nanosecond))
	if blocked || count != 1 {
		t.Fatalf("after expiry: got blocked=%v count=%d, want blocked=false count=1", blocked, count)
	}
}

func TestLoopBreakerIsolatesSessionsAndPayloads(t *testing.T) {
	breaker := NewLoopBreaker(time.Minute, 1)
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	bodyA := []byte(`{"prompt":"a"}`)
	bodyB := []byte(`{"prompt":"b"}`)
	breaker.CheckAndRecord("session-a", bodyA, now)

	for _, tc := range []struct {
		session string
		body    []byte
	}{
		{"session-a", bodyB},
		{"session-b", bodyA},
	} {
		blocked, count := breaker.CheckAndRecord(tc.session, tc.body, now.Add(time.Second))
		if blocked || count != 1 {
			t.Errorf("session=%q body=%s: got blocked=%v count=%d, want false and 1", tc.session, tc.body, blocked, count)
		}
	}
}
