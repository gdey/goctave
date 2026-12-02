package interp_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gdey/goctave/builtin"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

// tight returns an interpreter with small limits, so that a regression in
// the host-safety work fails fast instead of exhausting the test machine.
func tight(l interp.Limits) (*interp.Interp, *bytes.Buffer) {
	in := interp.New()
	builtin.RegisterAll(in)
	var out bytes.Buffer
	in.SetStdout(&out)
	if l.MaxSteps == 0 {
		l.MaxSteps = 20_000_000
	}
	if l.MaxOutputBytes == 0 {
		l.MaxOutputBytes = 1 << 20
	}
	in.SetLimits(l)
	return in, &out
}

func evalTimed(t *testing.T, in *interp.Interp, src string, limit time.Duration) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	start := time.Now()
	err := in.EvalString(ctx, "test", src)
	if d := time.Since(start); d > limit+2*time.Second {
		t.Errorf("%q returned after %v (limit %v)", src, d, limit)
	}
	if errors.Is(err, interp.ErrInternal) {
		t.Errorf("%q: internal error: %v", src, err)
	}
	return err
}

// TestMemoryBudget: review item P0-1 and P1-6. Every script asks for far
// more memory than the 16 MB budget and must get Octave's error.
func TestMemoryBudget(t *testing.T) {
	scripts := []string{
		"x = zeros(1e5);",
		"x = ones(1e5, 1) * ones(1, 1e5);",
		"x = []; x(1e12) = 1;",
		"c = cell(1e5);",
		"s = 'a'; while true, s = [s s]; end",
		"x = 'a'; x(1e11) = 'b';",
		"s(1e10).a = 1;",
		"x = (1:1e5)' == (1:1e5);",
		"x = 1:1e9;",
		"x = ones(2^30, 0) * ones(0, 2^30);",
		"p(1e31).name = 1;",
		"cell(1e9);",
		"zeros(1e9);",
		"x = repmat('a', 1e5, 1e5);",
		"c = {}; for i = 1:1e7, c{end+1} = zeros(1, 100); end",
		"x = 1; while true, x = [x; x]; end",
		"s = struct(); for i = 1:1e7, s.(sprintf('f%d', i)) = zeros(1, 50); end",
		"f = @() zeros(3000); c = cellfun(@(g) g(), {f, f, f, f}, 'UniformOutput', false);",
		"function r = grow(n), r = zeros(n); end\nx = grow(3000);",
		"x = zeros(1000); y = {x, x+1, x+2, x+3};",
	}
	for _, src := range scripts {
		t.Run(src, func(t *testing.T) {
			in, _ := tight(interp.Limits{MaxBytes: 16 << 20})
			err := evalTimed(t, in, src, 10*time.Second)
			if err == nil {
				t.Fatalf("no error")
			}
			if !strings.Contains(err.Error(), "out of memory or dimension too large for Octave's index type") {
				t.Errorf("error = %v", err)
			}
			// The interpreter stays usable and the error was catchable.
			if err := in.EvalString(context.Background(), "test", "ok = 1 + 1;"); err != nil {
				t.Errorf("interpreter unusable afterwards: %v", err)
			}
		})
	}
}

func TestMemoryErrorIsCatchable(t *testing.T) {
	in, out := tight(interp.Limits{MaxBytes: 16 << 20})
	src := "try, x = zeros(1e5); catch e, disp(e.message); disp(e.identifier); end\n" +
		"try, y = ones(3000) + 1; catch e2, disp(e2.message); end\n" +
		"try, c = cell(1e5); catch e3, disp(e3.message); end\n" +
		"z = 3"
	if err := evalTimed(t, in, src, 10*time.Second); err != nil {
		t.Fatalf("error: %v", err)
	}
	const msg = "out of memory or dimension too large for Octave's index type\n"
	want := msg + "Octave:out-of-memory\n" + msg + msg + "z = 3\n"
	if out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
	err := in.EvalString(context.Background(), "test", "x = zeros(1e5);")
	if !errors.Is(err, interp.ErrMemoryLimit) {
		t.Errorf("errors.Is(err, ErrMemoryLimit) is false for %v", err)
	}
}

// TestMemoryBudgetAllowsChurn: scripts whose live memory stays small must
// not be refused however much they allocate over time.
func TestMemoryBudgetAllowsChurn(t *testing.T) {
	scripts := []string{
		"for i = 1:400, x = zeros(1, 1e5); end",                                 // 320 MB of garbage
		"s = 0; for i = 1:300, s = s + sum(ones(1, 1e5) .* 2 + 1); end",         // temporaries
		"x = []; for i = 1:3e5, x(end+1) = i; end",                              // growth by doubling
		"c = {}; for i = 1:2e4, c{end+1} = i; end; n = numel(c);",               // cell growth
		"c = cellfun(@(v) v * 2 + 1, num2cell(1:5e4), 'UniformOutput', false);", // many small values
		"y = arrayfun(@(v) sum(zeros(1, 1000) + v), 1:5000);",                   // garbage in callbacks
		"function r = f(a), r = a + 1; end\nx = zeros(1, 2e5); for i = 1:200, x = f(x); end",
		"function r = id(a), r = a; end\nx = zeros(1, 5e5); for i = 1:500, y = id(x); end",
		"x = zeros(1, 4e5); for i = 1:300, y = [x x]; end",
		"while true, a = zeros(1, 2e5); b = a + 1; if sum(b) > 0, break; end, end",
		"k = 0; while k < 300 && numel(zeros(1, 1e5)) > 0, k++; end",
		"s = ''; for i = 1:2000, s = [s sprintf('%d,', i)]; end",
		"x = zeros(1, 1e6); x = x + 1; x = x * 2; x = [x(1:10) x]; clear x; y = zeros(1, 1e6);",
		"x = 1:1e6; t = 0; for v = x, t = t + v; end",
	}
	for _, src := range scripts {
		t.Run(src, func(t *testing.T) {
			in, _ := tight(interp.Limits{MaxBytes: 32 << 20})
			if err := evalTimed(t, in, src, 20*time.Second); err != nil {
				t.Errorf("error: %v", err)
			}
		})
	}
}

// TestMemoryBudgetCountsWorkspace: the workspace that persists between
// evaluations counts against the budget.
func TestMemoryBudgetCountsWorkspace(t *testing.T) {
	in, _ := tight(interp.Limits{MaxBytes: 20 << 20})
	ctx := context.Background()
	if err := in.EvalString(ctx, "t", "a = zeros(1, 1e6);"); err != nil {
		t.Fatal(err)
	}
	if err := in.EvalString(ctx, "t", "b = zeros(1, 1e6);"); err != nil {
		t.Fatal(err)
	}
	if got := in.MemoryUsed(); got < 16e6 || got > 17e6 {
		t.Errorf("MemoryUsed = %d, want about 16 MB", got)
	}
	if err := in.EvalString(ctx, "t", "c = zeros(1, 1e6);"); err == nil {
		t.Errorf("third 8 MB variable fits a 20 MB budget")
	}
	if err := in.EvalString(ctx, "t", "clear a; c = zeros(1, 1e6);"); err != nil {
		t.Errorf("after clear: %v", err)
	}
	// Overwriting does not accumulate.
	for i := 0; i < 10; i++ {
		if err := in.EvalString(ctx, "t", "clear b; c = zeros(1, 5e5) + 1;"); err != nil {
			t.Fatalf("overwrite %d: %v", i, err)
		}
	}
}

// TestNoStackOverflow: review item P0-2.
func TestNoStackOverflow(t *testing.T) {
	long := func(n int) string { return "x = 1" + strings.Repeat("+1", n) + ";" }
	t.Run("long chain evaluates", func(t *testing.T) {
		in, _ := tight(interp.Limits{})
		if err := evalTimed(t, in, long(50000), 10*time.Second); err != nil {
			t.Fatalf("error: %v", err)
		}
		if !holds(t, in, "x == 50001") {
			t.Errorf("wrong sum")
		}
	})
	fail := []struct{ name, src, want string }{
		{"chain too long", long(300000), "expression too long"},
		{"eval of long chain", "s = ['1' repmat('+1', 1, 3e5)]; x = eval(s);", "expression too long"},
		{"postfix chain", "x = 1" + strings.Repeat("'", 50000) + ";", "expression too long"},
		{"index chain", "f = @(x) x; y = f" + strings.Repeat("(1)", 50000) + ";", "expression too long"},
		{"field chain", "s.a = 1; y = s" + strings.Repeat(".a", 50000) + ";", "expression too long"},
		{"eval recursion", "s = 'eval(s)'; eval(s)", "max_recursion_depth exceeded"},
		{"evalc recursion", "s = 'x = evalc(s);'; eval(s)", "max_recursion_depth exceeded"},
		{"feval recursion", "function r = f(n), r = feval(@f, n + 1); end\nf(1)", "max_recursion_depth exceeded"},
		{"cellfun recursion", "function r = g(n), r = cellfun(@g, {n + 1}); end\ng(1)", "max_recursion_depth exceeded"},
		{"anonymous recursion", "h = @(f, n) f(f, n + 1); h(h, 1)", "max_recursion_depth exceeded"},
	}
	for _, c := range fail {
		t.Run(c.name, func(t *testing.T) {
			in, _ := tight(interp.Limits{MaxBytes: 64 << 20})
			err := evalTimed(t, in, c.src, 20*time.Second)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %.200v, want %q", err, c.want)
			}
		})
	}
	for name, link := range map[string]string{"postfix": "'", "index": "(1)", "paren": ""} {
		t.Run("nesting limit across calls/"+name, func(t *testing.T) {
			// 3000 calls deep, each holding a 3000-link chain open: nine
			// million nested evaluations if nothing stopped it.
			in, _ := tight(interp.Limits{MaxBytes: 64 << 20, MaxCallDepth: 3000})
			body := "f(n - 1)" + strings.Repeat(link, 3000)
			if link == "" {
				body = strings.Repeat("(", 200) + "f(n - 1)" + strings.Repeat(")", 200)
			}
			src := "function r = f(n), if n == 0, r = 1; else r = " + body + "; end, end\nx = f(2900);"
			err := evalTimed(t, in, src, 30*time.Second)
			if err == nil || !strings.Contains(err.Error(), "max_recursion_depth exceeded") {
				t.Errorf("error = %.200v", err)
			}
		})
	}
	t.Run("deep cell isequal", func(t *testing.T) {
		in, _ := tight(interp.Limits{MaxBytes: 128 << 20})
		if err := evalTimed(t, in, "c = 1; for i = 1:2e5, c = {c}; end; x = isequal(c, c);", 20*time.Second); err != nil {
			t.Fatalf("error: %v", err)
		}
		if !holds(t, in, "x") {
			t.Errorf("isequal(c, c) is false")
		}
	})
	t.Run("deep cell display", func(t *testing.T) {
		in, _ := tight(interp.Limits{MaxBytes: 128 << 20})
		err := evalTimed(t, in, "c = 1; for i = 1:2e5, c = {c}; end; c", 20*time.Second)
		if err == nil {
			t.Errorf("a cell nested 200000 deep was displayed")
		}
	})
	t.Run("deep nesting in a recursive function", func(t *testing.T) {
		in, _ := tight(interp.Limits{MaxBytes: 64 << 20, MaxCallDepth: 5000})
		src := "function r = f(n), if n == 0, r = 0; else r = 1 + (2 * (f(n - 1)'))'; end, end\nx = f(4000);"
		if err := evalTimed(t, in, src, 20*time.Second); err != nil {
			t.Fatalf("error: %v", err)
		}
	})
}

// TestSharedValuesStayCheap: review item P0-3.
func TestSharedValuesStayCheap(t *testing.T) {
	const dag = "x = 1; for i = 1:60, x = {x, x}; end; "
	t.Run("isequal", func(t *testing.T) {
		in, _ := tight(interp.Limits{MaxBytes: 16 << 20})
		if err := evalTimed(t, in, dag+"y = isequal(x, x);", 5*time.Second); err != nil {
			t.Fatalf("error: %v", err)
		}
		if !holds(t, in, "y") {
			t.Errorf("isequal(x, x) is false")
		}
	})
	t.Run("display", func(t *testing.T) {
		in, out := tight(interp.Limits{MaxBytes: 16 << 20, MaxOutputBytes: 64 << 10})
		err := evalTimed(t, in, dag+"x", 5*time.Second)
		if !errors.Is(err, interp.ErrOutputLimit) {
			t.Errorf("error = %v, want the output limit", err)
		}
		if out.Len() > 64<<10 {
			t.Errorf("%d bytes written past a 64 KiB limit", out.Len())
		}
	})
	t.Run("display without output limit is cancellable", func(t *testing.T) {
		in := interp.New()
		builtin.RegisterAll(in)
		in.SetLimits(interp.Limits{MaxBytes: 16 << 20})
		err := evalTimed(t, in, dag+"x", 300*time.Millisecond)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want the deadline", err)
		}
	})
	t.Run("memory accounting", func(t *testing.T) {
		in, _ := tight(interp.Limits{MaxBytes: 16 << 20})
		if err := evalTimed(t, in, dag+"y = x; z = {x, y};", 5*time.Second); err != nil {
			t.Fatalf("error: %v", err)
		}
		if got := in.MemoryUsed(); got > 1<<20 {
			t.Errorf("MemoryUsed = %d for a 61-node value", got)
		}
	})
}

// TestDisplayStreams: review item P0-4.
func TestDisplayStreams(t *testing.T) {
	for _, src := range []string{
		"x = 1:3e6; x",
		"x = (1:3e6) + 0.5; x",
		"x = int32(1:3e6); x",
		"x = (1:2e6) * 1i; x",
		"x = ones(1500); x",
		"x = 1:3e6; disp(x)",
		"x = repmat('a', 3000, 1000); x",
		"c = num2cell(1:2e5); c",
	} {
		t.Run(src, func(t *testing.T) {
			in, out := tight(interp.Limits{MaxBytes: 128 << 20, MaxOutputBytes: 64 << 10})
			err := evalTimed(t, in, src, 5*time.Second)
			if !errors.Is(err, interp.ErrOutputLimit) {
				t.Errorf("error = %v, want the output limit", err)
			}
			if out.Len() > 64<<10 || out.Len() < 32<<10 {
				t.Errorf("%d bytes written under a 64 KiB limit", out.Len())
			}
		})
	}
}

// TestPollStopsLongOperations: review item P0-5 (the parts in value and
// interp).
func TestPollStopsLongOperations(t *testing.T) {
	t.Run("matrix product", func(t *testing.T) {
		in, _ := tight(interp.Limits{MaxBytes: 256 << 20})
		// Complex operands use the kernel of package value.
		err := evalTimed(t, in, "a = ones(1200) * (1 + 2i); b = a * a; c = b * a; d = c * a;", 200*time.Millisecond)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want the deadline", err)
		}
	})
	t.Run("field chain is linear", func(t *testing.T) {
		in, _ := tight(interp.Limits{})
		src := "s.a = 1; x = s" + strings.Repeat(".a", 8000) + ";"
		start := time.Now()
		err := evalTimed(t, in, src, 10*time.Second)
		if err == nil || !strings.Contains(err.Error(), "scalar cannot be indexed with .") {
			t.Errorf("error = %v", err)
		}
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("8000 field accesses took %v", d)
		}
	})
	t.Run("builtin Poll", func(t *testing.T) {
		in, _ := tight(interp.Limits{})
		in.Register("spin", func(c *interp.Call) ([]value.Value, error) {
			for {
				if err := c.Poll(); err != nil {
					return nil, err
				}
			}
		})
		err := evalTimed(t, in, "spin();", 100*time.Millisecond)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want the deadline", err)
		}
	})
}

// TestCancelledContextRunsNothing: review item P1-1.
func TestCancelledContextRunsNothing(t *testing.T) {
	in, out := tight(interp.Limits{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := in.EvalString(ctx, "test", "disp(1); x = 5;")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if out.Len() != 0 || in.HasVar("x") {
		t.Errorf("code ran under a cancelled context (output %q)", out.String())
	}
	if _, err := in.CallByName(ctx, "numel", nil, 1); !errors.Is(err, context.Canceled) {
		t.Errorf("CallByName error = %v", err)
	}
	// Cancellation between trivial top-level statements.
	ctx2, cancel2 := context.WithCancel(context.Background())
	in.SetStatementHook(func(si interp.StatementInfo) {
		if si.Line == 3 {
			cancel2()
		}
	}, nil)
	err = in.EvalString(ctx2, "test", "a = 1;\nb = 2;\nc = 3;\nd = 4;\n")
	in.SetStatementHook(nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if !in.HasVar("c") || in.HasVar("d") {
		t.Errorf("cancellation was not honoured at the next top-level statement")
	}
}

// TestStepLimitCountsHandleCalls: review item P1-2.
func TestStepLimitCountsHandleCalls(t *testing.T) {
	for _, src := range []string{
		"x = arrayfun(@(i) sum(arrayfun(@(j) j, 1:1e3)), 1:1e3);",
		"x = cellfun(@numel, num2cell(1:1e5));",
		"x = cellfun(@(v) v, num2cell(1:1e5));",
		"f = @(n) n + 1; x = arrayfun(f, 1:1e5);",
		"x = 0; s.a = 1:1e5; y = structfun(@(v) arrayfun(@(e) e, v), s, 'UniformOutput', false);",
	} {
		in, _ := tight(interp.Limits{MaxSteps: 1000})
		err := evalTimed(t, in, src, 10*time.Second)
		if !errors.Is(err, interp.ErrStepLimit) {
			t.Errorf("%q: error = %v, want the step limit", src, err)
		}
	}
}

func TestStatementAndDisplayHooks(t *testing.T) {
	in, out := tight(interp.Limits{})
	var log []string
	note := func(kind string) func(interp.StatementInfo) {
		return func(si interp.StatementInfo) {
			log = append(log, kind+" "+si.File+":"+itoa(si.Line)+":"+itoa(si.Col)+"-"+itoa(si.EndLine))
		}
	}
	in.SetStatementHook(note("before"), note("after"))
	var shown []string
	in.SetDisplayHook(func(d interp.DisplayInfo) {
		shown = append(shown, d.Name+"@"+itoa(d.Line)+"#"+itoa(out.Len()))
	})
	in.SetDisplayDoneHook(func(d interp.DisplayInfo) {
		shown = append(shown, "done "+d.Name+"#"+itoa(out.Len()))
	})
	src := "x = 1\n" +
		"for i = 1:2\n  y = i\nend\n" +
		"function r = f(a)\n  r = a + 1\nend\n" +
		"z = f(1);\n" +
		"eval('w = 3');\n" +
		"error('boom');\n" +
		"never = 1;\n"
	err := in.EvalString(context.Background(), "doc.m", src)
	if err == nil {
		t.Fatal("no error")
	}
	wantLog := []string{
		"before doc.m:1:1-1", "after doc.m:1:1-1",
		"before doc.m:2:1-4", "after doc.m:2:1-4",
		"before doc.m:5:1-7", "after doc.m:5:1-7",
		"before doc.m:8:1-8", "after doc.m:8:1-8",
		"before doc.m:9:1-9", "after doc.m:9:1-9",
		"before doc.m:10:1-10", "after doc.m:10:1-10",
	}
	if strings.Join(log, "|") != strings.Join(wantLog, "|") {
		t.Errorf("statement hooks:\n got %v\nwant %v", log, wantLog)
	}
	wantShown := []string{"x@1#0", "done x#6", "y@2#6", "done y#12", "y@2#12", "done y#18",
		"r@8#18", "done r#24", "w@9#24", "done w#30"}
	if strings.Join(shown, "|") != strings.Join(wantShown, "|") {
		t.Errorf("display hooks:\n got %v\nwant %v", shown, wantShown)
	}
}

// TestErrorFrames: review item P1-8.
func TestErrorFrames(t *testing.T) {
	in, _ := tight(interp.Limits{})
	src := "function inner(x)\n  error('bad %d', x);\nend\n" +
		"function outer(x)\n\n  inner(x);\nend\n" +
		"a = 1;\n" +
		"outer(7);\n"
	err := in.EvalString(context.Background(), "doc.m", src)
	var e *interp.Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v", err)
	}
	top, ok := e.TopLevel()
	if !ok || top.Line != 9 || top.File != "doc.m" {
		t.Errorf("TopLevel = %+v, %v; want line 9 of doc.m", top, ok)
	}
	inner, ok := e.Innermost()
	if !ok || inner.Line != 2 || inner.Name != "inner" {
		t.Errorf("Innermost = %+v, %v; want line 2 in inner", inner, ok)
	}
	// An error at top level: both are the same statement.
	err = in.EvalString(context.Background(), "doc.m", "b = 1;\nc = undefined_thing + 1;\n")
	if !errors.As(err, &e) {
		t.Fatalf("error = %v", err)
	}
	top, _ = e.TopLevel()
	inner, _ = e.Innermost()
	if top.Line != 2 || inner.Line != 2 {
		t.Errorf("top-level error: TopLevel line %d, Innermost line %d, want 2 and 2", top.Line, inner.Line)
	}
}
