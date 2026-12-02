package interp_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/parser"
	"github.com/gdey/goctave/value"
)

// runNamed evaluates src under the given source name.
func runNamed(name, src string) (*interp.Interp, string, error) {
	in, out := newInterp()
	err := in.EvalString(context.Background(), name, src)
	return in, out.String(), err
}

// The trace formats are those of GNU Octave 11.3.0 (see the conformance
// goldens strings/char_arith and the cellstr_ops golden in the history).
func TestWarningTrace(t *testing.T) {
	cases := []struct {
		name, file, src, want string
	}{
		{"top level of a script file", "demo.m", "x = 1;\ndisp(['a' 66]);\n",
			"warning: implicit conversion from numeric to char\nwarning: called from\n    demo at line 2 column 1\n\naB\n"},
		{"not a script file: no trace", "<stdin>", "disp(['a' 66]);\n",
			"warning: implicit conversion from numeric to char\naB\n"},
		{"inside a function", "demo.m", "1;\nfunction f()\n  warning('careful');\nend\nf();\n",
			"warning: careful\nwarning: called from\n    f at line 3 column 3\n    demo at line 5 column 1\n\n"},
		{"function called from the prompt", "<stdin>", "function f()\n  warning('careful');\nend\nf();\n",
			"warning: careful\nwarning: called from\n    f at line 2 column 3\n\n"},
		{"eval string keeps the caller's position", "demo.m", "x = 1;\n\neval(\"y = 2;\\nz = ['a' 66];\");\n",
			"warning: implicit conversion from numeric to char\nwarning: called from\n    demo at line 3 column 1\n\n"},
		{"disabled by identifier", "demo.m", "warning('off', 'Octave:num-to-str');\nx = ['a' 66];\ndisp(x)\n", "aB\n"},
		{"backtrace off", "demo.m", "warning('off', 'backtrace');\nx = ['a' 66];\n",
			"warning: implicit conversion from numeric to char\n"},
		{"no warning without a numeric operand", "demo.m", "y = [{1} 'a']; z = ['a' 'b']; w = ['' 'b'];\n", ""},
		{"an empty numeric operand warns too", "demo.m", "x = ['a' []];\n",
			"warning: implicit conversion from numeric to char\nwarning: called from\n    demo at line 1 column 1\n\n"},
		{"vertcat function form", "demo.m", "x = vertcat('a', 66);\n",
			"warning: implicit conversion from numeric to char\nwarning: called from\n    demo at line 1 column 1\n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, out, err := runNamed(tc.file, tc.src)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out != tc.want {
				t.Errorf("output mismatch\n got: %q\nwant: %q", out, tc.want)
			}
		})
	}
}

func TestErrorReport(t *testing.T) {
	cases := []struct {
		name, file, src, want string
	}{
		{"script file", "cellstr_ops.m", "x = 1;\nerror('boom');\n",
			"error: boom\nerror: called from\n    cellstr_ops at line 2 column 1\n"},
		{"script in a directory", "/tmp/dir/prog.m", "error('boom');\n",
			"error: boom\nerror: called from\n    prog at line 1 column 1\n"},
		{"prompt", "<stdin>", "error('boom');\n", "error: boom\n"},
		{"nested functions", "s.m", "1;\nfunction inner()\n  error('My:id', 'deep');\nend\nfunction outer()\n  inner();\nend\nouter();\n",
			"error: deep\nerror: called from\n    inner at line 3 column 3\n    outer at line 6 column 3\n    s at line 8 column 1\n"},
		{"functions from the prompt", "", "function f()\n  x = [1 2 3];\n  x(7);\nend\nf();\n",
			"error: index (7): out of bound; value 7 out of bound 3\nerror: called from\n    f at line 3 column 3\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := runNamed(tc.file, tc.src)
			var e *interp.Error
			if !errors.As(err, &e) {
				t.Fatalf("error is %T (%v), want *interp.Error", err, err)
			}
			if tc.name == "functions from the prompt" {
				// Only the trace is under test; the message wording of the
				// out-of-bound error belongs to package value.
				if got := e.Report(); !strings.HasSuffix(got, "error: called from\n    f at line 3 column 3\n") {
					t.Errorf("report = %q", got)
				}
				return
			}
			if got := e.Report(); got != tc.want {
				t.Errorf("report mismatch\n got: %q\nwant: %q", got, tc.want)
			}
			if !strings.HasPrefix(e.Report(), e.Error()+"\n") {
				t.Errorf("Report must start with Error(): %q", e.Report())
			}
		})
	}
}

func TestStackFrames(t *testing.T) {
	_, _, err := runNamed("top.m", "1;\nfunction f()\n  error('x');\nend\nf();\n")
	var e *interp.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v", err)
	}
	if len(e.Stack) != 2 {
		t.Fatalf("stack = %+v", e.Stack)
	}
	if f := e.Stack[0]; f.Name != "f" || f.File != "top.m" || f.Line != 3 || f.Column != 3 {
		t.Errorf("function frame = %+v", f)
	}
	// The top-level frame keeps Name "" and carries the source name.
	if f := e.Stack[1]; f.Name != "" || f.File != "top.m" || f.Line != 5 || f.TraceName() != "top" {
		t.Errorf("top frame = %+v", f)
	}
	// err.stack as seen by the script lists the function frames and the
	// script itself.
	_, out, err := runNamed("top.m", "1;\nfunction f()\n  error('x');\nend\ntry\n  f();\ncatch err\n  printf('%d %s %d\\n', numel(err.stack), err.stack(1).name, err.stack(1).line);\nend\n")
	if err != nil || out != "2 f 3\n" {
		t.Errorf("err.stack: %q, %v", out, err)
	}
}

// srcResolver serves script and function files from memory.
type srcResolver struct {
	src   map[string]string
	files map[string]*ast.File
}

func (r *srcResolver) ResolveFunctionErr(name, _ string) (*ast.File, bool, error) {
	if f, ok := r.files[name]; ok {
		return f, true, nil
	}
	src, ok := r.src[name]
	if !ok {
		return nil, false, nil
	}
	f, errs := parser.Parse(name+".m", []byte(src))
	if len(errs) > 0 {
		return nil, false, interp.Errorf("Octave:parse-error", "parse error in %s.m", name)
	}
	if r.files == nil {
		r.files = map[string]*ast.File{}
	}
	r.files[name] = f
	return f, true, nil
}

func (r *srcResolver) ResolveFunction(name, caller string) (*ast.File, bool) {
	f, ok, _ := r.ResolveFunctionErr(name, caller)
	return f, ok
}

func TestScriptFileFrames(t *testing.T) {
	in, out := newInterp()
	in.SetResolver(&srcResolver{src: map[string]string{
		"helper":   "a = 1;\nwarning('from helper');\nb = 2;\n",
		"thrower":  "\n\nerror('thrown');\n",
		"broken":   "x = (1;\n",
		"pkg.area": "function r = area(x)\n  r = x * x;\nend\n",
	}})
	ctx := context.Background()
	if err := in.EvalString(ctx, "main.m", "x = 0;\nhelper;\ndisp(a + b)\n"); err != nil {
		t.Fatal(err)
	}
	want := "warning: from helper\nwarning: called from\n    helper at line 2 column 1\n    main at line 2 column 1\n\n3\n"
	if out.String() != want {
		t.Errorf("output mismatch\n got: %q\nwant: %q", out.String(), want)
	}
	// After the script returns, positions are the caller's again.
	out.Reset()
	if err := in.EvalString(ctx, "main.m", "helper;\n\nwarning('after');\n"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "warning: after\nwarning: called from\n    main at line 3 column 1\n\n") {
		t.Errorf("output = %q", out.String())
	}
	err := in.EvalString(ctx, "main.m", "x = 1;\nthrower;\n")
	var e *interp.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v", err)
	}
	if got, want := e.Report(), "error: thrown\nerror: called from\n    thrower at line 3 column 1\n    main at line 2 column 1\n"; got != want {
		t.Errorf("report mismatch\n got: %q\nwant: %q", got, want)
	}
	if f := e.Stack[0]; f.Name != "thrower" || f.File != "thrower.m" {
		t.Errorf("script frame = %+v", f)
	}
	// A caught script error leaves the frame bookkeeping intact.
	out.Reset()
	if err := in.EvalString(ctx, "main.m", "try\n  thrower;\ncatch\nend\nwarning('w');\n"); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "warning: w\nwarning: called from\n    main at line 5 column 1\n\n"; got != want {
		t.Errorf("after catch\n got: %q\nwant: %q", got, want)
	}
	// ResolverErr: the resolver's error replaces "'broken' undefined".
	err = in.EvalString(ctx, "main.m", "broken;\n")
	if !errors.As(err, &e) || e.Message != "parse error in broken.m" || e.Identifier != "Octave:parse-error" {
		t.Errorf("resolver error: %v", err)
	}
	// Package call: pkg.area(...) resolves the dotted name.
	out.Reset()
	if err := in.EvalString(ctx, "main.m", "disp(pkg.area(3)); y = pkg.area(2) + 1; disp(y)\n"); err != nil {
		t.Fatal(err)
	}
	if out.String() != "9\n5\n" {
		t.Errorf("package call output = %q", out.String())
	}
	// A variable named like the package wins; an unknown member is still
	// an undefined-identifier error naming the root.
	out.Reset()
	if err := in.EvalString(ctx, "main.m", "pkg.area = 7; disp(pkg.area)\n"); err != nil || out.String() != "7\n" {
		t.Errorf("struct field wins: %q, %v", out.String(), err)
	}
	err = in.EvalString(ctx, "main.m", "clear pkg\nq = pkg.nothing(1);\n")
	if !errors.As(err, &e) || e.Message != "'pkg' undefined near line 2, column 5" {
		t.Errorf("unknown package member: %v", err)
	}
}

func TestUndefinedPositions(t *testing.T) {
	cases := []struct{ name, file, src, want string }{
		{"variable", "s.m", "\n\n  q = undefined_thing + 1;", "'undefined_thing' undefined near line 3, column 7"},
		{"function call", "s.m", "y = no_such_function(1, 2);", "'no_such_function' undefined near line 1, column 5"},
		{"command syntax", "s.m", "x = 1;\n  nosuchcmd arg", "'nosuchcmd' undefined near line 2, column 3"},
		{"in function body", "s.m", "function r = one(x)\n  r = x;\nend\none();", "'x' undefined near line 2, column 7"},
		{"eval string is relative to its text", "s.m", "x = 1;\n\n   eval('undefined_name_xyz + 1;');", "'undefined_name_xyz' undefined near line 1, column 1"},
		// Code typed at the prompt has no position, but functions defined
		// and eval strings run there do.
		{"prompt", "<stdin>", "  q = undefined_thing + 1;", "'undefined_thing' undefined"},
		{"prompt call", "", "nope(1, 2)", "'nope' undefined"},
		{"function defined at the prompt", "", "function r = one(x)\n  r = x;\nend\none();", "'x' undefined near line 2, column 7"},
		{"eval at the prompt", "", "eval('  zzz + 1;');", "'zzz' undefined near line 1, column 3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := runNamed(tc.file, tc.src)
			var e *interp.Error
			if !errors.As(err, &e) {
				t.Fatalf("err = %v", err)
			}
			if e.Message != tc.want || e.Identifier != "Octave:undefined-function" {
				t.Errorf("got %q (%s), want %q", e.Message, e.Identifier, tc.want)
			}
		})
	}
}

func TestCurrentPos(t *testing.T) {
	in, _ := newInterp()
	var got []string
	in.Register("mark", func(c *interp.Call) ([]value.Value, error) {
		file, line, col := c.Interp.CurrentPos()
		got = append(got, strings.Join([]string{file, itoa(line), itoa(col)}, ":"))
		return nil, nil
	})
	src := "mark();\nfunction f()\n  mark();\nend\n  f();\neval('mark();');\n"
	if err := in.EvalString(context.Background(), "pos.m", src); err != nil {
		t.Fatal(err)
	}
	want := "pos.m:1:1 pos.m:3:3 pos.m:6:1"
	if s := strings.Join(got, " "); s != want {
		t.Errorf("positions = %q, want %q", s, want)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestBaseWorkspace(t *testing.T) {
	in, out := newInterp()
	var seen value.Value
	in.Register("peekbase", func(c *interp.Call) ([]value.Value, error) {
		seen, _ = c.Interp.BaseVar("g")
		c.Interp.SetBaseVar("fromfn", value.Scalar(11))
		if _, ok := c.Interp.GetVar("g"); ok {
			t.Error("g must not be visible in the function scope")
		}
		return nil, nil
	})
	src := "g = 5;\nfunction f()\n  peekbase();\n  evalin('base', 'viaeval = g + 1;');\n  assignin('caller', 'cc', 3);\nend\nf();\nprintf('%d %d %d\\n', fromfn, viaeval, cc);\n"
	if err := in.EvalString(context.Background(), "t", src); err != nil {
		t.Fatal(err)
	}
	if out.String() != "11 6 3\n" {
		t.Errorf("output = %q", out.String())
	}
	if x, err := value.ScalarFloat(seen); err != nil || x != 5 {
		t.Errorf("BaseVar = %v, %v", seen, err)
	}
	if names := strings.Join(in.BaseVars(), " "); !strings.Contains(names, "fromfn") {
		t.Errorf("BaseVars = %q", names)
	}
	// An error inside evalin unwinds cleanly.
	out.Reset()
	src = "function h()\n  evalin('base', 'error(\"inner\")');\nend\ntry\n  h();\ncatch err\n  disp(err.message);\nend\nfunction k()\n  disp(exist('g'));\nend\nk();\n"
	if err := in.EvalString(context.Background(), "t", src); err != nil || out.String() != "inner\n0\n" {
		t.Errorf("evalin error: %q, %v", out.String(), err)
	}
}

func TestRangeMarkInInterp(t *testing.T) {
	in, _ := newInterp()
	src := "r = 0:0.25:1; c = r; m = [0:0.25:1]; n = -r; p = r + 1; q = r(1:end);\n" +
		"x = 1:5; x(2) = 9; i8 = int8(1):int8(3); e = eye(3); e2 = e; f = eye(3) + 0; g = eye(3); g(1,2) = 4;\n"
	if err := in.EvalString(context.Background(), "t", src); err != nil {
		t.Fatal(err)
	}
	isRange := func(name string) bool {
		v, ok := in.GetVar(name)
		if !ok {
			t.Fatalf("no variable %s", name)
		}
		a, ok := v.(*value.Array)
		return ok && a.IsRange()
	}
	for name, want := range map[string]bool{"r": true, "c": true, "m": false, "n": false, "p": false, "q": false, "x": false, "i8": false} {
		if got := isRange(name); got != want {
			t.Errorf("IsRange(%s) = %v, want %v", name, got, want)
		}
	}
	v, _ := in.GetVar("r")
	if b, inc, lim, ok := v.(*value.Array).RangeParams(); !ok || b != 0 || inc != 0.25 || lim != 1 {
		t.Errorf("RangeParams = %v %v %v %v", b, inc, lim, ok)
	}
	if !holds(t, in, "isequal(x, [1 9 3 4 5]) && isequal(r, [0 0.25 0.5 0.75 1]) && isequal(m, r)") {
		t.Error("values changed")
	}
	for name, want := range map[string]bool{"e": true, "e2": true, "f": false, "g": false} {
		v, _ := in.GetVar(name)
		if got := v.(*value.Array).IsDiagMatrix(); got != want {
			t.Errorf("IsDiagMatrix(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestArgNameAndDisplay(t *testing.T) {
	runOutputs(t, []outCase{
		{"display names the variable", "y = 5; display(y)", "y = 5\n"},
		{"display of an expression", "display(3)", "3\n"},
		{"nargin of a user function", "function r = f(a, b, varargin), r = 1; end\nfunction [p, q] = g(x), p = 1; q = 2; end\nprintf('%d %d %d %d\\n', nargin('f'), nargout('f'), nargin('g'), nargout(@g));", "-3 1 1 2\n"},
		{"char rows are padded", "c = ['abc'; 'de']; printf('%d %d [%s]\\n', size(c), c(2, :));", "2 3 [de ]\n"},
		{"cellstr", "c = cellstr(['ab '; 'cd ']); d = cellstr(c); e = cellstr(''); printf('%d %d [%s][%s] %d %d %d\\n', size(c), d{:}, numel(e), ischar(e{1}), isempty(e{1}));", "2 1 [ab][cd] 1 1 1\n"},
		{"isna", "printf('%d %d %d %d\\n', isna(NA), isna(NaN), isnan(NA), isna(1));", "1 0 1 0\n"},
	})
}
