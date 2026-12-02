package interp_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

func TestFunctions(t *testing.T) {
	runChecks(t, []checkCase{
		{"basic", "function r = add(a, b)\n r = a + b;\nend\nx = add(2, 3);", []string{"x == 5"}},
		{"defined after use", "x = twice(4);\nfunction r = twice(a)\n r = 2 * a;\nendfunction", []string{"x == 8"}},
		{"redefinition replaces", "function r = f(), r = 1; end\na = f();\nfunction r = f(), r = 2; end\nb = f();", []string{"a == 1", "b == 2"}},
		{"multiple returns", "function [s, p] = sp(a, b), s = a + b; p = a * b; end\n[x, y] = sp(3, 4); z = sp(3, 4);",
			[]string{"x == 7", "y == 12", "z == 7"}},
		{"no parens call", "function r = five(), r = 5; end\nx = five; y = five + 1;", []string{"x == 5", "y == 6"}},
		{"nargin nargout", "function [a, b] = f(x, y, z), a = nargin; b = nargout; end\n[p, q] = f(1, 2); r = f();",
			[]string{"p == 2", "q == 2", "r == 0"}},
		{"nargout zero as statement", "function r = f(), global N; N = nargout; r = 1; end\nglobal N; f();", []string{"N == 0"}},
		{"nargin of function name", "function f(a, b, c), end\nfunction g(a, varargin), end\nn = nargin('f'); m = nargin('g'); k = nargin(@f);",
			[]string{"n == 3", "m == -2", "k == 3"}},
		{"varargin", "function r = cnt(varargin), r = numel(varargin); end\na = cnt(); b = cnt(1, 'x', []);", []string{"a == 0", "b == 3"}},
		{"varargin with fixed", "function r = f(a, varargin), r = a + numel(varargin); end\nx = f(10, 1, 2);", []string{"x == 12"}},
		{"varargin forwarding", "function r = outer(varargin), r = inner(varargin{:}); end\nfunction r = inner(a, b), r = a - b; end\nx = outer(9, 4);",
			[]string{"x == 5"}},
		{"varargout", "function varargout = multi(n), for i = 1:n, varargout{i} = i * 10; end, end\n[a, b, c] = multi(3);",
			[]string{"a == 10", "b == 20", "c == 30"}},
		{"varargout with fixed", "function [f, varargout] = g(), f = 1; varargout{1} = 2; varargout{2} = 3; end\n[a, b, c] = g(); d = g();",
			[]string{"a == 1", "b == 2", "c == 3", "d == 1"}},
		{"ignored param", "function r = second(~, b), r = b; end\nx = second(1, 2);", []string{"x == 2"}},
		{"isargout", "function [a, b] = f(), global W; W = [isargout(1), isargout(2)]; a = 1; b = 2; end\nglobal W; [~, y] = f();",
			[]string{"isequal(W, [false true])", "y == 2"}},
		{"ignored output may stay undefined", "function [a, b] = f(), b = 2; end\n[~, y] = f();", []string{"y == 2"}},
		{"recursion", "function r = fact(n), if n <= 1, r = 1; else, r = n * fact(n - 1); end, end\nx = fact(10);", []string{"x == 3628800"}},
		{"mutual recursion", "function r = ev(n), if n == 0, r = true; else, r = od(n - 1); end, end\nfunction r = od(n), if n == 0, r = false; else, r = ev(n - 1); end, end\nx = ev(10);",
			[]string{"x"}},
		{"early return", "function r = f(x), r = 1; if x, return; end, r = 2; end\na = f(true); b = f(false);", []string{"a == 1", "b == 2"}},
		{"return inside loop", "function r = first_big(v), r = -1; for x = v, if x > 5, r = x; return; end, end, end\na = first_big([1 7 9]);", []string{"a == 7"}},
		{"local scope", "x = 1; function f(), x = 99; end\nf(); ", []string{"x == 1"}},
		{"caller vars invisible", "y = 5; function r = f(), r = exist('y'); end\nr = f();", []string{"r == 0"}},
		{"global", "global g; g = 1; function bump(), global g; g = g + 1; end\nbump(); bump();", []string{"g == 3"}},
		{"global init", "function r = f(), global cnt = 5; r = cnt; end\nr = f();", []string{"r == 5"}},
		{"global needs declaration", "global g; g = 7; function r = f(), r = exist('g'); end\nr = f();", []string{"r == 0"}},
		{"persistent", "function r = counter(), persistent n; if isempty(n), n = 0; end, n++; r = n; end\ncounter(); counter(); x = counter();", []string{"x == 3"}},
		{"persistent init", "function r = counter(), persistent n = 10; n++; r = n; end\ncounter(); x = counter();", []string{"x == 12"}},
		{"persistent per function", "function r = a(), persistent n = 0; n++; r = n; end\nfunction r = b(), persistent n = 100; n++; r = n; end\na(); x = a(); y = b();",
			[]string{"x == 2", "y == 101"}},
		{"nested function as plain function", "function r = outer(x)\n r = helper(x) + 1;\n function q = helper(v)\n  q = v * 2;\n end\nend\na = outer(3);", []string{"a == 7"}},
		{"subfunction order", "a = main1(2);\nfunction r = main1(x), r = sub1(x) + 1; end\nfunction r = sub1(x), r = x * 10; end", []string{"a == 21"}},
		{"function shadows builtin", "function r = numel(x), r = -1; end\na = numel([1 2 3]);", []string{"a == -1"}},
		{"variable shadows function", "numel = [5 6 7]; a = numel(2);", []string{"a == 6"}},
		{"args evaluated left to right", "function r = t(x), global L; L(end+1) = x; r = x; end\nglobal L; z = t(1) + t(2) * t(3);", []string{"isequal(L, [1 2 3])"}},
		{"output is input", "function x = inc(x), x = x + 1; end\na = 1; b = inc(a);", []string{"a == 1", "b == 2"}},
		{"exist kinds", "x = 1; function f(), end\na = exist('x'); b = exist('f'); c = exist('numel'); d = exist('nothing_here');",
			[]string{"a == 1", "b == 103", "c == 5", "d == 0"}},
		{"deal", "[a, b] = deal(1, 2); [c, d] = deal(7);", []string{"a == 1", "b == 2", "c == 7", "d == 7"}},
		{"eval in function scope", "function r = f(), eval('q = 5;'); r = q; end\nx = f(); e = exist('q');", []string{"x == 5", "e == 0"}},
		{"eval with output", "x = eval('1 + 2');", []string{"x == 3"}},
		{"eval defines function", "eval('function r = made(), r = 8; end'); x = made();", []string{"x == 8"}},
		{"clear", "a = 1; b = 2; clear a; ea = exist('a'); eb = exist('b');", []string{"ea == 0", "eb == 1"}},
		{"clear all", "a = 1; b = 2; clear; n = numel(who());", []string{"n == 0"}},
		{"inputs unchanged count", "function r = f(a, b), r = nargin; end\nx = f(1);", []string{"x == 1"}},
	})
}

func TestErrors(t *testing.T) {
	runErrors(t, []errCase{
		{"undefined variable", "x = nope + 1;", "'nope' undefined"},
		{"undefined function call", "nope(1, 2);", "'nope' undefined"},
		{"undefined in function", "function f(), y = zz; end\nf();", "'zz' undefined near line 1, column 19"},
		{"too many inputs", "function f(a), end\nf(1, 2);", "f: function called with too many inputs"},
		{"too many outputs", "function r = f(), r = 1; end\n[a, b] = f();", "f: function called with too many outputs"},
		{"unset output", "function r = f(), end\nx = f();", "value on right hand side of assignment is undefined"},
		{"unset second output", "function [a, b] = f(), a = 1; end\n[x, y] = f();", "element number 2 undefined in return list"},
		{"anonymous too many inputs", "f = @(x) x; f(1, 2);", "@<anonymous>: function called with too many inputs"},
		{"builtin invalid call", "numel();", "Invalid call to numel.  Correct usage is:\n\n -- N = numel (A)\n -- N = numel (A, IDX1, IDX2, ...)"},
		{"error function", "error('custom failure');", "custom failure"},
		{"error format", "error('n=%d s=%s', 3, 'x');", "n=3 s=x"},
		{"error id only args", "error('Pkg:id', 'with id');", "with id"},
		{"index out of bound named", "x = [1 2 3]; x(5);", "x(5): out of bound 3 (dimensions are 1x3)"},
		{"index out of bound 2d", "A = eye(2); A(3, 1);", "A(3,_): out of bound 2 (dimensions are 2x2)"},
		{"index zero", "x = [1 2 3]; x(0);", "x(0): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"nonconformant", "[1 2 3] + [1 2];", "operator +: nonconformant arguments (op1 is 1x3, op2 is 1x2)"},
		{"oror cell", "if {1} || true, end", "invalid conversion from cell array to logical value"},
		{"field of non-struct", "x = 5; x.a;", "scalar cannot be indexed with ."},
		{"field of matrix", "x = [1 2]; x.a;", "matrix cannot be indexed with ."},
		{"brace on matrix", "x = [1 2]; x{1};", "matrix cannot be indexed with {"},
		{"brace on scalar", "x = 1; x{1};", "scalar cannot be indexed with {"},
		{"missing field", "s.a = 1; s.b;", "structure has no member 'b'"},
		{"classdef", "classdef Foo\nend", "classdef is not implemented"},
		{"recursion limit", "function f(), f(); end\nf();", "max_recursion_depth exceeded"},
		{"call nothing returned", "function f(), end\nx = f();", "f: function called with too many outputs"},
		{"print_usage", "function f(), print_usage(); end\nf();", "print_usage: 'f' not found"},
		{"input unavailable", "x = input('?');", "input: not available in embedded mode"},
		{"cs-list in binary", "c = {1, 2}; x = c{:} + 1;", "binary operator '+' not implemented for 'cs-list' by 'scalar' operations"},
		{"vertical mismatch", "x = [1 2; 3];", "vertical dimensions mismatch (1x2 vs 1x1)"},
		{"cell literal mismatch", "x = {1, 2; 3};", "vertical dimensions mismatch (1x2 vs 1x1)"},
		{"parse error", "x = (1 + ;", "syntax error\n\n>>> x = (1 + ;\n             ^"},
		{"end outside index", "x = end;", "~end"},
		{"delete out of range", "x = 1:3; x(7) = [];", "~out of bound"},
		{"narginchk", "function f(a, b), narginchk(2, 2); end\nf(1);", "narginchk: not enough input arguments"},
		{"rethrow keeps message", "try, error('X:y', 'orig'); catch e, end\nrethrow(e);", "orig"},
		{"unwind_protect propagates", "unwind_protect, error('E1'); unwind_protect_cleanup, x = 1; end_unwind_protect", "E1"},
		{"struct array field assign", "s(2).a = 1; s.a = 5;", "invalid assignment to cs-list outside multiple assignment"},
	})
}

func TestErrorDetails(t *testing.T) {
	_, _, err := run("function inner(), error('Deep:id', 'deep failure'); end\nfunction outer()\n  inner();\nend\nx = 1;\nouter();")
	var e *interp.Error
	if !errors.As(err, &e) {
		t.Fatalf("got %T (%v), want *interp.Error", err, err)
	}
	if e.Identifier != "Deep:id" || e.Message != "deep failure" {
		t.Errorf("got id %q message %q", e.Identifier, e.Message)
	}
	if got := e.Error(); got != "error: deep failure" {
		t.Errorf("Error() = %q", got)
	}
	if len(e.Stack) != 3 {
		t.Fatalf("stack has %d frames, want 3: %+v", len(e.Stack), e.Stack)
	}
	if e.Stack[0].Name != "inner" || e.Stack[1].Name != "outer" || e.Stack[2].Name != "" {
		t.Errorf("stack names: %+v", e.Stack)
	}
	if e.Stack[1].Line != 3 || e.Stack[2].Line != 6 {
		t.Errorf("stack lines: %+v", e.Stack)
	}
	if !e.Catchable() {
		t.Errorf("an error() error must be catchable")
	}
}

func TestErrorLeavesInterpreterUsable(t *testing.T) {
	in, out := newInterp()
	ctx := context.Background()
	if err := in.EvalString(ctx, "a", "function f(), error('x'); end\ny = 1; f(); y = 2;"); err == nil {
		t.Fatal("expected an error")
	}
	if in.CallDepth() != 0 {
		t.Errorf("call depth after error = %d, want 0", in.CallDepth())
	}
	if err := in.EvalString(ctx, "b", "z = y + 1"); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "z = 2\n" {
		t.Errorf("output %q", got)
	}
}

func TestQuit(t *testing.T) {
	in, _, err := run("x = 1; try, exit(3); catch, x = 2; end; x = 3;")
	if !errors.Is(err, interp.ErrQuit) {
		t.Fatalf("got %v, want ErrQuit", err)
	}
	var q *interp.QuitError
	if !errors.As(err, &q) || q.Status != 3 {
		t.Errorf("quit status: %+v", q)
	}
	if v, _ := in.GetVar("x"); !value.Equal(v, value.Scalar(1)) {
		t.Errorf("quit must not be catchable; x = %v", v)
	}
}

func TestPanicRecovery(t *testing.T) {
	in, _ := newInterp()
	in.Register("explode", func(c *interp.Call) ([]value.Value, error) {
		var m map[string]int
		m["boom"] = 1 // nil map write panics
		return nil, nil
	})
	err := in.EvalString(context.Background(), "t", "x = 1; try, explode(); catch, x = 2; end")
	if err == nil {
		t.Fatal("expected an internal error")
	}
	if !errors.Is(err, interp.ErrInternal) || !strings.Contains(err.Error(), "internal error") {
		t.Errorf("got %v", err)
	}
	if in.CallDepth() != 0 {
		t.Errorf("call depth after panic = %d", in.CallDepth())
	}
	// The interpreter stays usable.
	if err := in.EvalString(context.Background(), "t", "y = x + 1;"); err != nil {
		t.Fatalf("after panic: %v", err)
	}
	if v, _ := in.GetVar("y"); !value.Equal(v, value.Scalar(2)) {
		t.Errorf("y = %v", v)
	}
	// A panic inside a nested user function is recovered as well.
	err = in.EvalString(context.Background(), "t", "function g(), explode(); end\ng();")
	if !errors.Is(err, interp.ErrInternal) {
		t.Errorf("nested: got %v", err)
	}
	if in.CallDepth() != 0 {
		t.Errorf("call depth after nested panic = %d", in.CallDepth())
	}
}
