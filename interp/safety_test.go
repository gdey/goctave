package interp_test

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/parser"
	"github.com/gdey/goctave/value"
)

// TestAliasing proves that the in-place update protocol never lets one
// variable observe a change made through another.
func TestAliasing(t *testing.T) {
	runChecks(t, []checkCase{
		{"copy then index assign", "x = [1 2 3]; y = x; x(1) = 99;", []string{"isequal(y, [1 2 3])", "isequal(x, [99 2 3])"}},
		{"copy then append", "x = [1 2 3]; y = x; x(end+1) = 4; y(end+1) = 5;", []string{"isequal(x, [1 2 3 4])", "isequal(y, [1 2 3 5])"}},
		{"append then copy then append", "x = []; for i = 1:5, x(end+1) = i; end; y = x; x(end+1) = 6; x(1) = 0;",
			[]string{"isequal(y, 1:5)", "isequal(x, [0 2 3 4 5 6])"}},
		{"copy in loop", "x = []; h = {}; for i = 1:4, x(end+1) = i; h{end+1} = x; end",
			[]string{"isequal(h{1}, 1)", "isequal(h{2}, [1 2])", "isequal(h{4}, [1 2 3 4])"}},
		{"function arg not mutated", "function r = mut(v), v(1) = 100; v(end+1) = 7; r = v; end\na = [1 2 3]; b = mut(a);",
			[]string{"isequal(a, [1 2 3])", "isequal(b, [100 2 3 7])"}},
		{"function struct arg not mutated", "function s = setf(s), s.x = 2; s.list(end+1) = 9; end\na.x = 1; a.list = [1]; b = setf(a);",
			[]string{"a.x == 1", "isequal(a.list, 1)", "b.x == 2", "isequal(b.list, [1 9])"}},
		{"function cell arg not mutated", "function c = setc(c), c{1} = 'changed'; c{2}(1) = 0; end\na = {'orig', [1 2]}; b = setc(a);",
			[]string{"isequal(a, {'orig', [1 2]})", "isequal(b, {'changed', [0 2]})"}},
		{"returned value independent", "function r = same(v), r = v; end\na = [1 2]; b = same(a); b(1) = 9; a(2) = 8;",
			[]string{"isequal(a, [1 8])", "isequal(b, [9 2])"}},
		{"closure capture immutable", "v = [1 2 3]; f = @() v; v(1) = 99; w = f(); w(2) = 0; u = f();",
			[]string{"isequal(u, [1 2 3])", "isequal(w, [1 0 3])", "isequal(v, [99 2 3])"}},
		{"closure capture struct", "s.a = [1 2]; f = @() s.a; s.a(1) = 7; r = f();", []string{"isequal(r, [1 2])"}},
		{"cell element copy", "c = {[1 2 3]}; x = c{1}; x(1) = 0; c{1}(2) = 0;", []string{"isequal(x, [0 2 3])", "isequal(c{1}, [1 0 3])"}},
		{"cell copy nested update", "c = {[1 2], {3}}; d = c; c{1}(1) = 9; c{2}{1} = 8;",
			[]string{"isequal(d, {[1 2], {3}})", "isequal(c, {[9 2], {8}})"}},
		{"struct copy nested update", "s.a.b = [1 2]; t = s; s.a.b(1) = 5; t.a.b(2) = 6;",
			[]string{"isequal(s.a.b, [5 2])", "isequal(t.a.b, [1 6])"}},
		{"struct field alias", "v = [1 2 3]; s.f = v; s.f(1) = 0; v(2) = 0;", []string{"isequal(v, [1 0 3])", "isequal(s.f, [0 2 3])"}},
		{"struct array element copy", "s(1).v = [1 2]; s(2).v = [3 4]; e = s(2); e.v(1) = 0; s(2).v(2) = 0;",
			[]string{"isequal(e.v, [0 4])", "isequal(s(2).v, [3 0])"}},
		{"value in cell literal", "x = [1 2]; c = {x, x}; x(1) = 5; c{1}(2) = 6;", []string{"isequal(c, {[1 6], [1 2]})", "isequal(x, [5 2])"}},
		{"value in matrix literal", "x = [1 2]; y = [x]; y(1) = 9;", []string{"isequal(x, [1 2])"}},
		{"full index copy", "x = [1 2 3]; y = x(:, :); y(1) = 9; z = x(:)'; z(2) = 9;", []string{"isequal(x, [1 2 3])"}},
		{"global and local", "global g; g = [1 2]; l = g; g(1) = 0; l(2) = 0;", []string{"isequal(g, [0 2])", "isequal(l, [1 0])"}},
		{"global returned from function", "function r = getg(), global g; r = g; end\nglobal g; g = [1 2 3]; a = getg(); a(1) = 0; g(2) = 0; b = getg();",
			[]string{"isequal(a, [0 2 3])", "isequal(b, [1 0 3])"}},
		{"persistent returned from function", "function r = acc(x), persistent store; store(end+1) = x; r = store; end\na = acc(1); b = acc(2); a(1) = 50; c = acc(3);",
			[]string{"isequal(a, 50)", "isequal(b, [1 2])", "isequal(c, [1 2 3])"}},
		{"multi assign same value", "[a, b] = deal([1 2 3]); a(1) = 0;", []string{"isequal(b, [1 2 3])"}},
		{"assign expr chain", "a = b = [1 2 3]; a(1) = 0;", []string{"isequal(b, [1 2 3])"}},
		{"loop variable source", "m = [1 2; 3 4]; for c = m, c(1) = 0; end", []string{"isequal(m, [1 2; 3 4])"}},
		{"ans alias", "x = [1 2 3]; x; [4 5 6]; y = ans; y(1) = 0;", []string{"isequal(ans, [4 5 6])"}},
		{"self reference", "x = [1 2 3]; x(2:3) = x(1:2); c = {1}; c{2} = c;", []string{"isequal(x, [1 1 2])", "isequal(c{2}, {1})"}},
		{"non-retaining builtins keep value private", "x = [1 2 3]; n = numel(x); s = size(x); x(numel(x) + 1) = 4; y = x; x(1) = 0;",
			[]string{"isequal(y, [1 2 3 4])", "n == 3"}},
		{"varargin elements", "function r = f(varargin), varargin{1}(1) = 0; r = varargin{1}; end\na = [1 2]; b = f(a);", []string{"isequal(a, [1 2])", "isequal(b, [0 2])"}},
		{"deletion on copy", "x = 1:5; y = x; x(2) = [];", []string{"isequal(y, 1:5)", "isequal(x, [1 3 4 5])"}},
		{"increment on copy", "x = 5; y = x; x++; x += 1;", []string{"y == 5", "x == 7"}},
	})
}

// TestHostValuesNotMutated checks SetVar/GetVar against in-place updates.
func TestHostValuesNotMutated(t *testing.T) {
	in, _ := newInterp()
	host := value.Row(1, 2, 3)
	in.SetVar("x", host)
	if err := in.EvalString(context.Background(), "t", "x(1) = 99; x(end+1) = 4;"); err != nil {
		t.Fatal(err)
	}
	if !value.Equal(host, value.Row(1, 2, 3)) {
		t.Errorf("host value was mutated")
	}
	got, ok := in.GetVar("x")
	if !ok || !value.Equal(got, value.Row(99, 2, 3, 4)) {
		t.Fatalf("x = %v", got)
	}
	if err := in.EvalString(context.Background(), "t", "x(2) = -1;"); err != nil {
		t.Fatal(err)
	}
	if !value.Equal(got, value.Row(99, 2, 3, 4)) {
		t.Errorf("value handed out by GetVar was mutated")
	}
}

func TestStepLimit(t *testing.T) {
	in, _ := newInterp()
	in.SetLimits(interp.Limits{MaxSteps: 10000})
	for _, src := range []string{
		"while true, end",
		"while true, x = 1; end",
		"do, until false",
		"for i = 1:1e9, end",
		"try, while true, end, catch, disp('caught'); end",
		"unwind_protect, while true, end, unwind_protect_cleanup, y = 1; end_unwind_protect",
		"function f(), while true, end, end\nf();",
	} {
		start := time.Now()
		err := in.EvalString(context.Background(), "t", src)
		if !errors.Is(err, interp.ErrStepLimit) {
			t.Errorf("%q: got %v, want step limit error", src, err)
		}
		var e *interp.Error
		if errors.As(err, &e) && e.Catchable() {
			t.Errorf("%q: limit error must not be catchable", src)
		}
		if time.Since(start) > 5*time.Second {
			t.Errorf("%q: took too long", src)
		}
		if in.CallDepth() != 0 {
			t.Errorf("%q: call depth %d after limit", src, in.CallDepth())
		}
	}
	// The counter is per EvalString call.
	if err := in.EvalString(context.Background(), "t", "s = 0; for i = 1:100, s += i; end"); err != nil {
		t.Errorf("after limit: %v", err)
	}
}

func TestContextCancellation(t *testing.T) {
	for _, src := range []string{
		"while true, end",
		"function r = spin(n), r = 0; while true, r++; end, end\nspin(1);",
		"try, while true, end, catch, end",
		"f = @(x) x + 1; while true, f(1); end",
	} {
		in, _ := newInterp()
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		start := time.Now()
		err := in.EvalString(ctx, "t", src)
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%q: got %v, want deadline exceeded", src, err)
		}
		if el := time.Since(start); el > 3*time.Second {
			t.Errorf("%q: cancellation took %v", src, el)
		}
		if err := in.EvalString(context.Background(), "t", "ok = 1;"); err != nil {
			t.Errorf("%q: interpreter unusable after cancellation: %v", src, err)
		}
	}
	// An already cancelled context stops before running anything long.
	in, _ := newInterp()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := in.EvalString(ctx, "t", "while true, end"); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}

func TestOutputLimit(t *testing.T) {
	in, out := newInterp()
	in.SetLimits(interp.Limits{MaxOutputBytes: 1000})
	err := in.EvalString(context.Background(), "t", "while true, printf('0123456789\\n'); end")
	if !errors.Is(err, interp.ErrOutputLimit) {
		t.Fatalf("got %v, want output limit error", err)
	}
	if out.Len() > 1000 {
		t.Errorf("wrote %d bytes, limit 1000", out.Len())
	}
	out.Reset()
	err = in.EvalString(context.Background(), "t", "try, while true, x = 12345, end, catch, end")
	if !errors.Is(err, interp.ErrOutputLimit) {
		t.Fatalf("display loop: got %v, want output limit error", err)
	}
	// The budget is per call.
	out.Reset()
	if err := in.EvalString(context.Background(), "t", "disp(1)"); err != nil || out.String() != "1\n" {
		t.Errorf("after limit: err=%v out=%q", err, out.String())
	}
}

func TestRecursionDepth(t *testing.T) {
	in, _ := newInterp()
	ctx := context.Background()
	src := "function r = depth(n), if n == 0, r = 0; else, r = 1 + depth(n - 1); end, end\n"
	if err := in.EvalString(ctx, "t", src+"a = depth(200);"); err != nil {
		t.Fatalf("depth 200 should work with the default limit: %v", err)
	}
	err := in.EvalString(ctx, "t", "b = depth(300);")
	var e *interp.Error
	if !errors.As(err, &e) || !strings.Contains(e.Message, "max_recursion_depth exceeded") {
		t.Fatalf("got %v, want max_recursion_depth error", err)
	}
	if in.CallDepth() != 0 {
		t.Errorf("call depth %d after recursion error", in.CallDepth())
	}
	// The recursion error is an ordinary, catchable error.
	if err := in.EvalString(ctx, "t", "try, depth(1000); c = 0; catch, c = 1; end"); err != nil {
		t.Fatal(err)
	}
	if v, _ := in.GetVar("c"); !value.Equal(v, value.Scalar(1)) {
		t.Errorf("recursion error was not caught")
	}
	in.SetLimits(interp.Limits{MaxCallDepth: 20})
	if err := in.EvalString(ctx, "t", "d = depth(30);"); err == nil {
		t.Errorf("MaxCallDepth 20 not enforced")
	}
	if err := in.EvalString(ctx, "t", "d = depth(15);"); err != nil {
		t.Errorf("depth 15 under limit 20: %v", err)
	}
	in.SetLimits(interp.Limits{MaxCallDepth: 5000})
	if err := in.EvalString(ctx, "t", "d = depth(4000);"); err != nil {
		t.Errorf("deep recursion with raised limit: %v", err)
	}
	// Infinite recursion through anonymous functions is stopped too.
	err = in.EvalString(ctx, "t", "function r = viaanon(n), g = @() viaanon(n + 1); r = g(); end\nviaanon(1);")
	if err == nil || !strings.Contains(err.Error(), "max_recursion_depth") {
		t.Errorf("anonymous recursion: got %v", err)
	}
}

func TestPerformanceSanity(t *testing.T) {
	if testing.Short() {
		t.Skip("performance sanity checks skipped in short mode")
	}
	cases := []struct {
		name  string
		src   string
		check string
		limit time.Duration
	}{
		{"scalar loop 1e6", "s = 0; for i = 1:1e6; s = s + i; end", "s == 500000500000", 1500 * time.Millisecond},
		{"append 1e5", "x = []; for i = 1:1e5; x(end+1) = i; end", "numel(x) == 1e5 && x(end) == 1e5", 1500 * time.Millisecond},
		{"append via numel 1e5", "x = []; for i = 1:1e5; x(numel(x)+1) = i; end", "numel(x) == 1e5", 1500 * time.Millisecond},
		{"cell append 1e5", "c = {}; for i = 1:1e5; c{end+1} = i; end", "numel(c) == 1e5 && c{end} == 1e5", 1500 * time.Millisecond},
		{"struct field append 1e5", "s.v = []; for i = 1:1e5; s.v(end+1) = i; end", "numel(s.v) == 1e5", 1500 * time.Millisecond},
		{"indexed update 1e5", "x = zeros(1, 1e5); for i = 2:1e5; x(i) = x(i-1) + 1; end", "x(end) == 99999", 1500 * time.Millisecond},
		{"while loop 5e5", "n = 0; while n < 5e5, n++; end", "n == 5e5", 1500 * time.Millisecond},
		{"function calls 1e5", "function r = inc(x), r = x + 1; end\nn = 0; for i = 1:1e5, n = inc(n); end", "n == 1e5", 1500 * time.Millisecond},
		{"append in function 5e4", "function v = build(n), v = []; for i = 1:n, v(end+1) = i; end, end\nv = build(5e4);", "numel(v) == 5e4", 1500 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, _ := newInterp()
			start := time.Now()
			if err := in.EvalString(context.Background(), "perf", tc.src); err != nil {
				t.Fatal(err)
			}
			el := time.Since(start)
			if !holds(t, in, tc.check) {
				t.Errorf("wrong result: %s", tc.check)
			}
			limit := tc.limit
			if raceEnabled {
				limit *= 5
			}
			if runtime.GOARCH == "wasm" {
				// The limits are set for native code; wasm runs this kind
				// of code about 15 times slower (see bench/README.md).
				limit *= 15
			}
			if el > limit {
				t.Errorf("took %v, limit %v", el, limit)
			}
			t.Logf("%v", el)
		})
	}
}

// TestAppendIsLinear compares two sizes so that a quadratic append shows up
// independently of machine speed.
func TestAppendIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped in short mode")
	}
	timeFor := func(n string) time.Duration {
		in, _ := newInterp()
		start := time.Now()
		if err := in.EvalString(context.Background(), "perf", "x = []; for i = 1:"+n+"; x(end+1) = i; end"); err != nil {
			t.Fatal(err)
		}
		return time.Since(start)
	}
	timeFor("1e4") // warm up
	small, large := timeFor("2e4"), timeFor("2e5")
	// Linear growth predicts a factor of 10; quadratic one of 100.
	if large > 40*small+50*time.Millisecond {
		t.Errorf("append looks super-linear: 2e4 took %v, 2e5 took %v", small, large)
	}
}

// mapResolver serves function files from memory.
type mapResolver struct {
	files map[string]*ast.File
	calls int
}

func newMapResolver(t *testing.T, srcs map[string]string) *mapResolver {
	r := &mapResolver{files: map[string]*ast.File{}}
	for name, src := range srcs {
		f, errs := parser.Parse(name+".m", []byte(src))
		if len(errs) > 0 {
			t.Fatalf("parsing %s: %v", name, errs[0])
		}
		r.files[name] = f
	}
	return r
}

func (r *mapResolver) ResolveFunction(name, callerFile string) (*ast.File, bool) {
	r.calls++
	f, ok := r.files[name]
	return f, ok
}

func TestResolver(t *testing.T) {
	in, out := newInterp()
	in.SetResolver(newMapResolver(t, map[string]string{
		"area":   "function a = area(r)\n  a = scale() * r * r;\nend\nfunction s = scale()\n  s = 3;\nend\n",
		"numel":  "function n = numel(x)\n  n = 42;\nend\n",
		"setup":  "configured = 7;\nfunction r = from_script()\n  r = 1;\nend\n",
		"keeper": "function r = keeper()\n  persistent n;\n  if isempty(n), n = 0; end\n  n++;\n  r = n;\nend\n",
	}))
	ctx := context.Background()
	src := "a = area(2);\nb = numel([1 2 3]);\nsetup;\nc = configured;\nkeeper(); k = keeper();\nh = @area; d = h(1);\n"
	if err := in.EvalString(ctx, "t", src); err != nil {
		t.Fatalf("%v (output %q)", err, out.String())
	}
	for _, c := range []string{"a == 12", "b == 42", "c == 7", "k == 2", "d == 3", "exist('area') == 2"} {
		if !holds(t, in, c) {
			t.Errorf("check failed: %s", c)
		}
	}
	// Subfunctions of a resolved file are private to it.
	if err := in.EvalString(ctx, "t", "scale()"); err == nil || !strings.Contains(err.Error(), "'scale' undefined") {
		t.Errorf("subfunction leaked: %v", err)
	}
	if !in.Exists("area") || in.Exists("no_such_fn") || !in.IsUserFunction("area") || in.IsUserFunction("zeros") {
		t.Errorf("Exists / IsUserFunction wrong")
	}
}

func TestDefineFunctions(t *testing.T) {
	in, _ := newInterp()
	ctx := context.Background()
	// A function file: first function public, the rest private.
	if err := in.DefineFunctions("lib.m", "function r = pub(x)\n r = priv(x) + 1;\nend\nfunction r = priv(x)\n r = 10 * x;\nend\n"); err != nil {
		t.Fatal(err)
	}
	// A script file: every function public, statements not run.
	if err := in.DefineFunctions("defs.m", "1;\nmarker = 5;\nfunction r = one(), r = 1; end\nfunction r = two(), r = one() + 1; end\n"); err != nil {
		t.Fatal(err)
	}
	if err := in.EvalString(ctx, "t", "a = pub(2); b = two();"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"a == 21", "b == 2", "!exist('marker')", "exist('priv') == 0", "exist('one') == 103"} {
		if !holds(t, in, c) {
			t.Errorf("check failed: %s", c)
		}
	}
	if err := in.DefineFunctions("bad.m", "function r = oops(\n"); err == nil {
		t.Errorf("expected a parse error")
	}
	names := strings.Join(in.FunctionNames(), " ")
	for _, want := range []string{"pub", "one", "two", "zeros", "nargin"} {
		if !strings.Contains(" "+names+" ", " "+want+" ") {
			t.Errorf("FunctionNames misses %q", want)
		}
	}
	if strings.Contains(" "+names+" ", " priv ") {
		t.Errorf("FunctionNames lists a private subfunction")
	}
}

func TestEmbeddingAPI(t *testing.T) {
	in, out := newInterp()
	ctx := context.Background()
	in.SetVar("n", value.Scalar(4))
	if err := in.EvalString(ctx, "t", "m = n * 2; function r = hyp(a, b), r = (a^2 + b^2)^0.5; end\nf = @(x) x + m;"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(in.Vars(), ","); got != "f,m,n" {
		t.Errorf("Vars() = %q", got)
	}
	if v, ok := in.GetVar("m"); !ok || !value.Equal(v, value.Scalar(8)) {
		t.Errorf("m = %v", v)
	}
	if _, ok := in.GetVar("zzz"); ok {
		t.Errorf("GetVar of a missing variable succeeded")
	}
	res, err := in.CallByName(ctx, "hyp", []value.Value{value.Scalar(3), value.Scalar(4)}, 1)
	if err != nil || len(res) != 1 || !value.Equal(res[0], value.Scalar(5)) {
		t.Errorf("CallByName: %v %v", res, err)
	}
	fh, _ := in.GetVar("f")
	res, err = in.CallFunction(ctx, fh, []value.Value{value.Scalar(1)}, 1)
	if err != nil || len(res) != 1 || !value.Equal(res[0], value.Scalar(9)) {
		t.Errorf("CallFunction(handle): %v %v", res, err)
	}
	res, err = in.CallFunction(ctx, value.Str("size"), []value.Value{value.Zeros(value.Double, 2, 3)}, 2)
	if err != nil || len(res) != 2 || !value.Equal(res[1], value.Scalar(3)) {
		t.Errorf("CallFunction(name): %v %v", res, err)
	}
	if _, err := in.CallByName(ctx, "no_such_function", nil, 1); err == nil {
		t.Errorf("CallByName of an unknown function succeeded")
	}
	// A host built-in can call back into the interpreter.
	in.Register("twice", func(c *interp.Call) ([]value.Value, error) {
		if err := c.NArgs(2, 2); err != nil {
			return nil, err
		}
		r, err := c.Interp.CallFunction(c.Interp.Context(), c.Args[0], c.Args[1:], 1)
		if err != nil {
			return nil, err
		}
		return c.Interp.CallFunction(c.Interp.Context(), c.Args[0], r, 1)
	})
	if err := in.EvalString(ctx, "t", "q = twice(@(x) x * 3, 2); try, twice(1); catch e, msg = e.message; end"); err != nil {
		t.Fatal(err)
	}
	if !holds(t, in, "q == 18") || !holds(t, in, "isequal(msg, 'Invalid call to twice')") {
		t.Errorf("host built-in results wrong")
	}
	in.ClearVar("m")
	if in.HasVar("m") {
		t.Errorf("ClearVar did not remove m")
	}
	// Stderr separation.
	var errBuf strings.Builder
	in.SetStderr(&errBuf)
	out.Reset()
	if err := in.EvalString(ctx, "t", "warning('w1'); disp('o1')"); err != nil {
		t.Fatal(err)
	}
	if errBuf.String() != "warning: w1\n" || out.String() != "o1\n" {
		t.Errorf("stderr %q stdout %q", errBuf.String(), out.String())
	}
	in.SetStderr(nil)
	out.Reset()
	_ = in.EvalString(ctx, "t", "warning('w2')")
	if out.String() != "warning: w2\n" {
		t.Errorf("default stderr should be stdout, got %q", out.String())
	}
	// Display options.
	in.DisplayOptions().Long = true
	out.Reset()
	_ = in.EvalString(ctx, "t", "x = pi")
	if !strings.Contains(out.String(), "3.14159265358979") {
		t.Errorf("format long not honoured: %q", out.String())
	}
	if in.Plots() == nil {
		t.Errorf("Plots() is nil")
	}
}

func TestRandSeeding(t *testing.T) {
	in, _ := newInterp()
	ctx := context.Background()
	src := "rand('seed', 7); a = rand(1, 5); rand('seed', 7); b = rand(1, 5); rand('state', 8); c = rand(1, 5);" +
		"n = randn(3); k = randi(10, 1, 50); p = randperm(6); k2 = randi([5 7], 4);"
	if err := in.EvalString(ctx, "t", src); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"isequal(a, b)", "!isequal(a, c)", "isequal(size(n), [3 3])",
		"isequal(size(k), [1 50])", "isequal(size(k2), [4 4])", "numel(p) == 6"} {
		if !holds(t, in, c) {
			t.Errorf("check failed: %s", c)
		}
	}
	a, _ := in.GetVar("a")
	xs, _ := value.AsFloat64s(a)
	for _, x := range xs {
		if x <= 0 || x >= 1 {
			t.Errorf("rand value %v out of (0,1)", x)
		}
	}
	k, _ := in.GetVar("k")
	ks, _ := value.AsFloat64s(k)
	for _, x := range ks {
		if x < 1 || x > 10 || x != float64(int(x)) {
			t.Errorf("randi value %v out of range", x)
		}
	}
	k2, _ := in.GetVar("k2")
	ks, _ = value.AsFloat64s(k2)
	for _, x := range ks {
		if x < 5 || x > 7 {
			t.Errorf("randi([5 7]) value %v out of range", x)
		}
	}
	p, _ := in.GetVar("p")
	ps, _ := value.AsFloat64s(p)
	seen := map[float64]bool{}
	for _, x := range ps {
		seen[x] = true
	}
	if len(seen) != 6 {
		t.Errorf("randperm is not a permutation: %v", ps)
	}
}
