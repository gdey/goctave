package interp_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/gdey/goctave/builtin"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

// newInterp returns an interpreter with the standard built-ins, printing
// into the returned buffer.
func newInterp() (*interp.Interp, *bytes.Buffer) {
	in := interp.New()
	builtin.RegisterAll(in)
	var out bytes.Buffer
	in.SetStdout(&out)
	return in, &out
}

// run evaluates src in a fresh interpreter.
func run(src string) (*interp.Interp, string, error) {
	in, out := newInterp()
	err := in.EvalString(context.Background(), "test", src)
	return in, out.String(), err
}

// holds reports whether the Octave expression expr is true in in's
// workspace.
func holds(t *testing.T, in *interp.Interp, expr string) bool {
	t.Helper()
	vals, err := in.EvalValues(context.Background(), expr, 1)
	if err != nil {
		t.Errorf("checking %q: %v", expr, err)
		return false
	}
	if len(vals) != 1 {
		t.Errorf("checking %q: %d values", expr, len(vals))
		return false
	}
	ok, err := value.IsTrue(vals[0])
	if err != nil {
		t.Errorf("checking %q: %v", expr, err)
		return false
	}
	return ok
}

// checkCase is a snippet with Octave expressions that must hold afterwards.
type checkCase struct {
	name   string
	src    string
	checks []string
}

func runChecks(t *testing.T, cases []checkCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, out, err := run(tc.src)
			if err != nil {
				t.Fatalf("unexpected error: %v\noutput: %s", err, out)
			}
			for _, c := range tc.checks {
				if !holds(t, in, c) {
					t.Errorf("check failed: %s", c)
				}
			}
		})
	}
}

// outCase is a snippet with its exact expected output.
type outCase struct {
	name string
	src  string
	want string
}

func runOutputs(t *testing.T, cases []outCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, out, err := run(tc.src)
			if err != nil {
				t.Fatalf("unexpected error: %v\noutput: %s", err, out)
			}
			if out != tc.want {
				t.Errorf("output mismatch\n got: %q\nwant: %q", out, tc.want)
			}
		})
	}
}

// errCase is a snippet that must fail with the given message.
type errCase struct {
	name string
	src  string
	want string // exact message, or a substring when prefixed with "~"
}

func runErrors(t *testing.T, cases []errCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := run(tc.src)
			if err == nil {
				t.Fatalf("expected error %q, got none", tc.want)
			}
			e, ok := err.(*interp.Error)
			if !ok {
				t.Fatalf("error is %T, want *interp.Error", err)
			}
			if sub, isSub := strings.CutPrefix(tc.want, "~"); isSub {
				if !strings.Contains(e.Message, sub) {
					t.Errorf("message %q does not contain %q", e.Message, sub)
				}
			} else if e.Message != tc.want {
				t.Errorf("message mismatch\n got: %q\nwant: %q", e.Message, tc.want)
			}
		})
	}
}
