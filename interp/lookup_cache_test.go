package interp_test

import (
	"context"
	"testing"

	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

// genResolver is a mapResolver that reports a generation, so the
// interpreter caches its lookups.
type genResolver struct {
	*mapResolver
	gen uint64
}

func (r *genResolver) Generation() uint64 { return r.gen }

// A cached function lookup never outlives a change that could alter it.
func TestLookupCacheInvalidation(t *testing.T) {
	ctx := context.Background()
	in, _ := newInterp()
	r := &genResolver{mapResolver: newMapResolver(t, map[string]string{})}
	in.SetResolver(r)
	in.Register("twice", func(c *interp.Call) ([]value.Value, error) {
		x, _ := value.ScalarFloat(c.Args[0])
		return []value.Value{value.Scalar(2 * x)}, nil
	})
	run := func(src string) {
		t.Helper()
		if err := in.EvalString(ctx, "t", src); err != nil {
			t.Fatal(err)
		}
	}
	check := func(cond string) {
		t.Helper()
		if !holds(t, in, cond) {
			t.Errorf("check failed: %s", cond)
		}
	}

	// Calls in a loop hit the cache after the first; the resolver is asked
	// once per name, not once per call.
	run("s = 0; for i = 1:100, s = s + twice(i); end")
	check("s == 10100")
	if r.calls > 3 {
		t.Errorf("resolver asked %d times for a cached name", r.calls)
	}

	// Re-registering a built-in replaces the cached one.
	in.Register("twice", func(c *interp.Call) ([]value.Value, error) {
		x, _ := value.ScalarFloat(c.Args[0])
		return []value.Value{value.Scalar(3 * x)}, nil
	})
	run("a = twice(1);")
	check("a == 3")

	// A command-line function defined later shadows the built-in.
	if err := in.DefineFunctions("f", "function y = twice(x)\n  y = 4 * x;\nend\n"); err != nil {
		t.Fatal(err)
	}
	run("b = twice(1);")
	check("b == 4")

	// ClearFunctions brings the built-in back.
	in.ClearFunctions()
	run("c = twice(1);")
	check("c == 3")

	// A file appearing on the path (new resolver generation) shadows the
	// built-in; without a generation bump the cached built-in would win.
	r.files["twice"] = newMapResolver(t, map[string]string{"twice": "function y = twice(x)\n  y = 5 * x;\nend\n"}).files["twice"]
	r.gen++
	run("d = twice(1);")
	check("d == 5")

	// Removing it again (new generation) restores the built-in.
	delete(r.files, "twice")
	r.gen++
	run("e = twice(1);")
	check("e == 3")
}

// A resolver without Generation is asked on every call (no caching).
func TestLookupWithoutGenerationNotCached(t *testing.T) {
	in, _ := newInterp()
	r := newMapResolver(t, map[string]string{"one": "function y = one()\n  y = 1;\nend\n"})
	in.SetResolver(r)
	if err := in.EvalString(context.Background(), "t", "s = 0; for i = 1:10, s = s + one(); end"); err != nil {
		t.Fatal(err)
	}
	if r.calls < 10 {
		t.Errorf("resolver asked only %d times; lookups of a resolver without generations must not be cached", r.calls)
	}
}

// Two interpreters with different built-ins evaluating the same parsed
// file at the same time each see their own function, although the call
// sites cache lookups on the shared AST.
func TestLookupCacheSharedAST(t *testing.T) {
	shared := &genResolver{mapResolver: newMapResolver(t, map[string]string{
		"apply": "function s = apply(n)\n  s = 0;\n  for i = 1:n\n    s = s + scale(i);\n  end\nend\n",
	})}
	mk := func(k float64) *interp.Interp {
		in, _ := newInterp()
		// Own resolver (its call counter is not synchronized), same parsed
		// files: the AST is shared.
		in.SetResolver(&genResolver{mapResolver: &mapResolver{files: shared.files}})
		in.Register("scale", func(c *interp.Call) ([]value.Value, error) {
			x, _ := value.ScalarFloat(c.Args[0])
			return []value.Value{value.Scalar(k * x)}, nil
		})
		return in
	}
	a, b := mk(2), mk(3)
	done := make(chan error, 2)
	for _, in := range []*interp.Interp{a, b} {
		go func(in *interp.Interp) {
			var err error
			for i := 0; i < 50 && err == nil; i++ {
				err = in.EvalString(context.Background(), "t", "r = apply(100);")
			}
			done <- err
		}(in)
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if !holds(t, a, "r == 10100") || !holds(t, b, "r == 15150") {
		t.Errorf("interpreters saw each other's built-in through the shared AST")
	}
}
