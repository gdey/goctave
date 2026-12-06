package clockctx

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A deadline is honoured from the clock even if the context's own timer
// has not fired (as on wasm, where a busy goroutine starves it).
func TestClockDeadlineWithoutTimer(t *testing.T) {
	past := stoppedDeadline{deadline: time.Now().Add(-time.Second)}
	if err := With(past).Err(); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Err() = %v, want DeadlineExceeded", err)
	}
	future := stoppedDeadline{deadline: time.Now().Add(time.Hour)}
	if err := With(future).Err(); err != nil {
		t.Fatalf("Err() = %v before the deadline", err)
	}
	if ctx := With(context.Background()); ctx != context.Background() {
		t.Fatalf("a context without deadline must be returned unchanged")
	}
}

// stoppedDeadline is a context with a deadline whose Err never reports it,
// like a deadline context whose timer goroutine has not run.
type stoppedDeadline struct {
	context.Context
	deadline time.Time
}

func (s stoppedDeadline) Deadline() (time.Time, bool) { return s.deadline, true }
func (s stoppedDeadline) Err() error                  { return nil }
func (s stoppedDeadline) Done() <-chan struct{}       { return nil }
func (s stoppedDeadline) Value(any) any               { return nil }
