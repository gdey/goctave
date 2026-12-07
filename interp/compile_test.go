package interp_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

// runBoth evaluates src with compiled statements and with the tree walker
// alone, in fresh interpreters, and returns both outputs (errors appended).
func runBoth(t *testing.T, src string) (compiled, walked string) {
	t.Helper()
	run := func(off bool) string {
		interp.SetCompileOff(off)
		defer interp.SetCompileOff(false)
		in, out := newInterp()
		err := in.EvalString(context.Background(), "t", src)
		s := out.String()
		if err != nil {
			s += "\nERROR: " + err.Error()
		}
		return s
	}
	return run(false), run(true)
}

// Compiled statements must behave exactly like the tree walker, errors
// included.
func TestCompiledMatchesTreeWalker(t *testing.T) {
	cases := []string{
		"x = 1 + 2 * 3 - 4 / 5; disp(x)",
		"x = -(3 - 5) * 2; y = ~x; z = ~0; disp([x y z]); class(y)",
		"a = 3 < 4; b = a + 1; c = a * a; d = true / false; disp([a b c d]); class(a), class(b)",
		"x = 1 == 1; y = 2 ~= 2; z = 1 >= NaN; class(x), disp([x y z])",
		"x = NaN; if x, disp('t'), else, disp('f'), end",
		"x = 0/0; y = 1/0; z = -1/0; w = -0; disp([x y z 1/w])",
		"x = ~NaN",
		"x = int8(5); y = x + 1; class(y), y",
		"x = single(2); y = x * 3; class(y), y",
		"x = 1 + 2i; y = x * 2",
		"x = [1 2 3]; y = x + 1; z = x < 2",
		"x = 'a'; y = x + 1",
		"s.a = 1; y = s + 1",
		"c = {1, 2}; y = c{:} + 1",
		"c = {1, 2}; y = 1 + c{:}",
		"c = {}; y = c{:}",
		"y = undefined_thing + 1",
		"y = 1 + undefined_thing",
		"x = 1:1; y = x + 1",
		"x = eye(1); y = x * 2",
		"n = 0; while n < 10, n = n + 1; if n == 5, break; end, end, n",
		"n = 0; while n < 3, n = n + 0.5; end, n",
		"i = 0; while i < 3; i = i + 1; if i == 2, continue; end; disp(i); end",
		"for k = 1:4, if k < 2, disp('a'), elseif k < 3, disp('b'), elseif k == 3, disp('c'), else, disp('d'), end, end",
		"if [], disp('t'), else, disp('f'), end",
		"if [1 1 0], disp('t'), else, disp('f'), end",
		"if {1}, disp('t'), end",
		"x = 3; x = x; x = x + x; disp(x)",
		"while undefined_cond, end",
		"x = (((((((((((1+1)))))))))))*2; disp(x)",
		"x = 1;\nfunction r = f(a), r = a + 1; end\ny = f(x) * 2; disp(y)",
		"x = 5; y = x; x = x + 1; disp([x y])",
		"t = 2; x = 1 + max(t, 3) - min(t, 1); disp(x)",
		"1;\nfunction noout(x), end\ny = noout(1) + 1",
		"1;\nfunction varargout = vo(n), for k = 1:n, varargout{k} = k * 10; end, end\na = vo(2) + 1; disp(a); b = vo(0) + 1",
		"1;\nfunction varargout = bad(), varargout = 3; end\nb = bad() + 1",
		"1;\nfunction r = va(varargin), r = numel(varargin); end\nc = {1, 2, 3}; x = va(c{:}) + va() * 10 + va(:, 1) * 100; disp(x)",
		"1;\nfunction r = two(a, b), r = a - b; end\nx = two(5, 2) * 2; disp(x); y = two(1, 2, 3) + 1",
		"1;\nfunction r = g1(), global GG; r = GG; GG = GG + 1; end\nglobal GG; GG = 4; x = g1() + g1(); disp([x GG])",
		"1;\nfunction r = sq(x), r = x .^ 2; end\nv = [1 2 3]; x = sq(v(end)) + sq(v(end - 1)); disp(x)",
		"1;\nfunction [a, b] = ab(), a = 1; b = 2; end\nx = ab() + 1; disp(x)",
		"1;\nfunction r = deep(n), if n == 0, r = 0; else r = deep(n - 1) + 1; end, end\nx = deep(50) * 2; disp(x); y = deep(300) + 1",
		"1;\nfunction r = noret(x), if x > 0, r = 1; end, end\na = noret(1) + 1; disp(a); b = noret(-1) + 1",
		"1;\nfunction r = ign(~, y), r = y; end\nx = ign(1, 2) + ign([], 3); disp(x)",
		"f = 3; x = f(1) + 1; disp(x)",
		"x = undefined_fn(1) + 1",
		"1;\nfunction r = errs(), error('my:id', 'boom %d', 7); end\ntry, x = errs() + 1; catch e, disp(e.identifier), disp(e.message), disp(e.stack(1).name), end",
	}
	for _, src := range cases {
		c, w := runBoth(t, src)
		if c != w {
			t.Errorf("%q\ncompiled:\n%s\ntree walker:\n%s", src, c, w)
		}
	}
}

// A scalar updated in place must not change any other holder of it.
func TestCompiledInPlaceAliasing(t *testing.T) {
	src := `
x = 5; y = x; x = x + 1;
a = 1; f = @() a; a = a + 1;
b = 2; s.f = b; c = {b}; m = [b b]; b = b * 10;
function r = id(v), r = v; end
d = 3; e = id(d); d = d + 1;
g = 4; h = max(g, 0); g = g + 1;
for i = 1:3, p = i(1); q = i; z{i} = i; end
r = 5; rr = real(r); r = r + 1;
u = uint8(2); uu = abs(u); u(1) = 9;
w = 2.5; ww = fix(w * 2); w = w + 1;
global G
G = 7; k = G; G = G + 1;
fprintf('%g ', y, f(), s.f, c{1}, m, e, h, p, q, z{:}, k, G, rr, uu, ww); fprintf('\n');
`
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "t", src); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.TrimSpace(out.String()), "5 1 2 2 2 2 3 4 3 3 1 2 3 7 8 5 2 5"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A host's own hook for an operator sees the scalar operations the tree
// walker gives it (all but + and -).
func TestCompiledHonoursHostHook(t *testing.T) {
	in, out := newInterp()
	calls := 0
	in.SetBinaryHook(value.OpMul, func(in *interp.Interp, op value.Op, a, b value.Value) (value.Value, error) {
		calls++
		return value.Binary(op, a, b)
	})
	if err := in.EvalString(context.Background(), "t", "s = 1; for i = 1:5, s = s * i; end, disp(s)"); err != nil {
		t.Fatal(err)
	}
	if calls != 5 || strings.TrimSpace(out.String()) != "120" {
		t.Errorf("calls = %d, output %q", calls, out.String())
	}
}

// The math built-ins keep their scalar forms after every registration
// pass (a later Register would drop them).
func TestScalarFormsRegistered(t *testing.T) {
	in, _ := newInterp()
	for _, name := range []string{"mod", "rem", "atan2", "abs", "floor", "ceil", "round", "fix", "sqrt", "exp", "log", "sin", "cos"} {
		if !in.HasScalarForm(name) {
			t.Errorf("%s has no scalar form", name)
		}
	}
}

// Scalar forms give exactly the built-in's result (bits, sign of zero,
// NaN, falling back where the result is complex) on awkward inputs.
func TestScalarFormsMatchBuiltins(t *testing.T) {
	vals := "[0, -0, 1, -1, 2.5, -2.5, 0.5, -0.5, 7, -7, 1e300, -1e300, 1e-310, Inf, -Inf, NaN, 3.141592653589793, 2^53 + 2, 0.49999999999999994]"
	var b strings.Builder
	b.WriteString("v = " + vals + ";\n")
	for _, f := range []string{"abs", "floor", "ceil", "round", "fix", "sqrt", "exp", "log", "log10", "log1p", "expm1",
		"sin", "cos", "tan", "asin", "acos", "atan", "sinh", "cosh", "tanh", "asinh", "acosh", "atanh", "gamma", "erf"} {
		b.WriteString("for k = 1:numel(v), x = v(k); r = " + f + "(x); fprintf('" + f + " %.17g %.17g|', r, 1 ./ r); end; fprintf('\\n');\n")
	}
	for _, f := range []string{"mod", "rem", "atan2"} {
		b.WriteString("for k = 1:numel(v), for j = 1:numel(v), x = v(k); y = v(j); r = " + f + "(x, y); fprintf('%.17g %.17g|', r, 1 ./ r); end; end; fprintf('\\n');\n")
	}
	b.WriteString("x = 3; r = mod(x * 2 + 1, abs(-4)) - floor(x / 2); disp(r)\n")
	c, w := runBoth(t, b.String())
	if c != w {
		cl, wl := strings.Split(c, "\n"), strings.Split(w, "\n")
		for i := range min(len(cl), len(wl)) {
			if cl[i] != wl[i] {
				t.Fatalf("line %d differs:\ncompiled: %.400s\nwalker:   %.400s", i, cl[i], wl[i])
			}
		}
		t.Fatalf("outputs differ in length:\n%s\n---\n%s", c, w)
	}
}

// A host's own replacement of a built-in is called, not its old scalar
// form.
func TestScalarFormDroppedOnReplace(t *testing.T) {
	in, out := newInterp()
	in.Register("mod", func(c *interp.Call) ([]value.Value, error) {
		return []value.Value{value.Scalar(42)}, nil
	})
	if err := in.EvalString(context.Background(), "t", "x = 5; y = mod(x, 3); disp(y)"); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "42" {
		t.Errorf("got %q", out.String())
	}
}

// runBothLimited is runBoth under a memory limit, with the error's stack
// trace and the variables left afterwards in the output.
func runBothLimited(t *testing.T, src string, maxBytes int64) (compiled, walked string) {
	t.Helper()
	run := func(off bool) string {
		interp.SetCompileOff(off)
		defer interp.SetCompileOff(false)
		in, out := tight(interp.Limits{MaxBytes: maxBytes})
		err := in.EvalString(context.Background(), "t", src)
		s := out.String()
		if err != nil {
			e := interp.AsError(err)
			s += "\nERROR: " + e.Error()
			for _, f := range e.Stack {
				s += fmt.Sprintf("\n  at %s %d:%d", f.Name, f.Line, f.Column)
			}
		}
		for _, name := range in.Vars() {
			if v, ok := in.GetVar(name); ok {
				s += fmt.Sprintf("\n%s %v", name, v.Numel())
			}
		}
		return s
	}
	return run(false), run(true)
}

// An allocation refused inside a loop whose statements share the loop's
// guard fails exactly as under a guard per statement: same error, same
// position and stack, same state afterwards, and try/catch around the
// loop or inside a called function still catches it.
func TestHoistedGuardMatchesStatementGuards(t *testing.T) {
	cases := []string{
		"x = 0;\nfor i = 1:10\n  y = i + 1;\n  z = zeros(1, 1e6 * i);\nend",
		"for i = 1:3\n  if i > 1\n    z = ones(2000, 2000);\n  end\nend",
		"k = 0;\nwhile k < 5\n  k = k + 1;\n  for j = 1:2\n    w = rand(1500 * k);\n  end\nend",
		"try\n  for i = 1:5\n    z = zeros(1e7, 1);\n  end\ncatch e\n  disp(e.message)\nend\nafter = 1;",
		"1;\nfunction r = f(n)\n  r = 0;\n  for i = 1:n\n    r = r + numel(zeros(1, 6e6));\n  end\nend\nfor j = 1:3\n  q = f(j);\nend",
		"1;\nfunction r = g(n)\n  try\n    for i = 1:n, a = zeros(4000); end\n    r = 1;\n  catch\n    r = -1;\n  end\nend\nfor j = 1:2, v(j) = g(3); end\ndisp(v)",
		"for i = 1:4\n  s = sprintf('%d', i);\n  c{i} = repmat('x', 1, 5e6 * i);\nend",
		"x = 1;\nfor i = 1:3\n  x = [x, zeros(1, 3e6)];\nend",
		"k = 0;\nwhile true\n  k = k + 1;\n  if k > 1\n    y = [zeros(1, 1e6), zeros(1, 1e6 * k)];\n  end\nend",
		"1;\nfunction r = h()\n  r = [];\n  for i = 1:10, r = [r, zeros(1, 1e6)]; end\nend\ntry\n  q = h();\ncatch err\n  disp(err.message); disp(err.stack(1).line); disp(err.stack(1).name)\nend\nz = 2;",
		"for a = 1:3\n  for b = 1:3\n    m{a, b} = [ones(1, 1e6), a * ones(1, 1e6 * b)];\n  end\nend",
		"n = 0;\nwhile n < 4\n  n = n + 1;\n  switch n\n    case 3\n      t = [zeros(1, 3e6), ones(1, 3e6)];\n  end\nend",
	}
	for _, src := range cases {
		c, w := runBothLimited(t, src, 40<<20)
		if c != w {
			t.Errorf("%q\nhoisted:\n%s\nper statement:\n%s", src, c, w)
		}
		if !strings.Contains(c, "ERROR") && !strings.Contains(c, "out of memory") {
			t.Logf("note: %q did not hit the limit:\n%s", src, c)
		}
	}
}

// Values reaching a user function from a built-in or the host (cell
// elements through cellfun, map values, host arguments) are not modified
// in place or recycled by the callee.
func TestCalleeDoesNotModifyForeignArgs(t *testing.T) {
	src := `1;
function r = inc(x), x = x + 1; r = x; end
c = {1, 2}; d = cellfun(@inc, c); fprintf('%g %g %g %g\n', c{:}, d);
s.a = 5; t = structfun(@inc, s); fprintf('%g %g\n', s.a, t);
m = containers.Map({'k'}, {7}); q = inc(m('k')); fprintf('%g %g\n', m('k'), q);
c2 = {3}; z = feval(@inc, c2{1}); fprintf('%g %g\n', c2{1}, z);
for k = 1:50, w = inc(k) + inc(k * 2); end, fprintf('%g %g\n', c{1}, w);
`
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "t", src); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "1 2 2 3\n5 6\n7 8\n3 4\n1 152\n"; got != want {
		t.Errorf("got %q want %q", got, want)
	}
	// A host argument.
	host := value.Scalar(10)
	if _, err := in.CallByName(context.Background(), "inc", []value.Value{host}, 1); err != nil {
		t.Fatal(err)
	}
	if f, _ := value.ScalarF64(host); f != 10 {
		t.Errorf("host argument changed to %v", f)
	}
}

// Recycled scalars never come from containers that outlive a call
// (persistent or global cells, structs and matrices).
func TestRecycledScalarsKeepContainers(t *testing.T) {
	src := `1;
function r = pc(k)
  persistent c
  if isempty(c), c = {10, 20}; end
  r = c{k};
end
function r = gs()
  global S
  r = S.f;
end
function r = pm(k)
  persistent m
  if isempty(m), m = [10 20]; end
  r = m(k);
end
global S; S.f = 5;
for i = 1:20, a = pc(1) + pc(2) + 0; b = gs() * 1; d = pm(1) - 0; e = i + 1; end
fprintf('%g %g %g %g %g %g\n', pc(1), pc(2), S.f, pm(1), pm(2), a);
`
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "t", src); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "10 20 5 10 20 30\n"; got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
