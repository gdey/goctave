package interp

import (
	"context"
	"errors"
	"testing"
	"time"
)

// stoppedDeadline is a context with a deadline whose Err never reports it,
// like a deadline context whose timer goroutine has not run (wasm).
type stoppedDeadline struct {
	context.Context
	deadline time.Time
}

func (s stoppedDeadline) Deadline() (time.Time, bool) { return s.deadline, true }
func (s stoppedDeadline) Err() error                  { return nil }
func (s stoppedDeadline) Done() <-chan struct{}       { return nil }

// An evaluation under such a context stops at the deadline.
func TestEvalStopsAtDeadlineWithoutTimer(t *testing.T) {
	in := New()
	ctx := stoppedDeadline{Context: context.Background(), deadline: time.Now().Add(200 * time.Millisecond)}
	start := time.Now()
	err := in.EvalString(ctx, "loop", "while 1, end")
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a deadline error", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("stopped after %v", d)
	}
}
