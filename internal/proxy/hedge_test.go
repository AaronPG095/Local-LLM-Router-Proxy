package proxy

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestExecuteHedgedFastPrimary(t *testing.T) {
	backupCalled := false
	got, hedged, err := ExecuteHedged(context.Background(), 50*time.Millisecond,
		func(context.Context) (string, error) {
			time.Sleep(time.Millisecond)
			return "primary", nil
		},
		func(context.Context) (string, error) {
			backupCalled = true
			return "backup", nil
		},
	)
	if err != nil || got != "primary" || hedged || backupCalled {
		t.Fatalf("got (%q, %t, %v), backupCalled=%t", got, hedged, err, backupCalled)
	}
}

func TestExecuteHedgedBackupWinsAndCancelsPrimary(t *testing.T) {
	primaryCanceled := make(chan struct{})
	got, hedged, err := ExecuteHedged(context.Background(), 15*time.Millisecond,
		func(ctx context.Context) (string, error) {
			select {
			case <-time.After(200 * time.Millisecond):
				return "primary", nil
			case <-ctx.Done():
				close(primaryCanceled)
				return "", ctx.Err()
			}
		},
		func(context.Context) (string, error) {
			time.Sleep(5 * time.Millisecond)
			return "backup", nil
		},
	)
	if err != nil || got != "backup" || !hedged {
		t.Fatalf("got (%q, %t, %v)", got, hedged, err)
	}
	select {
	case <-primaryCanceled:
	case <-time.After(time.Second):
		t.Fatal("primary context was not cancelled")
	}
}

func TestExecuteHedgedBothFail(t *testing.T) {
	primaryErr := errors.New("primary failed")
	backupErr := errors.New("backup failed")
	_, _, err := ExecuteHedged(context.Background(), time.Millisecond,
		func(context.Context) (string, error) { return "", primaryErr },
		func(context.Context) (string, error) { return "", backupErr },
	)
	if !errors.Is(err, backupErr) {
		t.Fatalf("got error %v, want last error %v", err, backupErr)
	}
}

func TestExecuteHedgedContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	backupCalled := false
	_, _, err := ExecuteHedged(ctx, 50*time.Millisecond,
		func(ctx context.Context) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		},
		func(context.Context) (string, error) {
			backupCalled = true
			return "backup", nil
		},
	)
	if !errors.Is(err, context.Canceled) || backupCalled {
		t.Fatalf("got err=%v backupCalled=%t, want context.Canceled and backupCalled=false", err, backupCalled)
	}
}
