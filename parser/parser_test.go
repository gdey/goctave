package parser

import (
	"strings"
	"testing"

	"github.com/gdey/goctave/ast"
)

// dumpBody renders the top-level statements one per entry, joined by
// newlines (without the enclosing "(file ...)").
func dumpBody(f *ast.File) string {
	parts := make([]string, len(f.Body))
	for i, s := range f.Body {
		parts[i] = ast.Dump(s)
	}
	return strings.Join(parts, "\n")
}

type parseCase struct {
	src  string
	want string
}

func runParseCases(t *testing.T, cases []parseCase) {
	t.Helper()
	for _, tc := range cases {
		f, errs := Parse("", []byte(tc.src))
		if len(errs) > 0 {
			t.Errorf("Parse(%q): unexpected errors: %v", tc.src, errs)
			continue
		}
		checkSpans(t, tc.src, f)
		want := strings.TrimSpace(tc.want)
		if got := dumpBody(f); got != want {
			t.Errorf("Parse(%q)\n got:\n%s\nwant:\n%s", tc.src, got, want)
		}
	}
}

// checkSpans verifies that every node's span is inside the source, is
// ordered, and lies within its parent's span.
func checkSpans(t testing.TB, src string, f *ast.File) {
	t.Helper()
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		sp := n.Span()
		if sp.Start.Offset < 0 || sp.End.Offset > len(src) || sp.Start.Offset > sp.End.Offset {
			t.Fatalf("%T has bad span %v (source length %d) in %q", n, sp, len(src), src)
		}
		if len(stack) > 0 {
			ps := stack[len(stack)-1].Span()
			if sp.Start.Offset < ps.Start.Offset || sp.End.Offset > ps.End.Offset {
				t.Fatalf("%T span %v escapes parent %T span %v in %q", n, sp, stack[len(stack)-1], ps, src)
			}
		}
		stack = append(stack, n)
		return true
	})
	for _, c := range f.Comments {
		sp := c.Span()
		if sp.Start.Offset < 0 || sp.End.Offset > len(src) || src[sp.Start.Offset:sp.End.Offset] != c.Text {
			t.Fatalf("comment span %v does not match text %q", sp, c.Text)
		}
	}
}

func TestPrecedence(t *testing.T) {
	runParseCases(t, []parseCase{
		{"1 + 2 * 3", "(expr (+ 1 (* 2 3)))"},
		{"1 * 2 + 3", "(expr (+ (* 1 2) 3))"},
		{"1 - 2 - 3", "(expr (- (- 1 2) 3))"},
		{"a / b * c", "(expr (* (/ a b) c))"},
		{"a \\ b", "(expr (\\ a b))"},
		{"-2^2", "(expr (- (^ 2 2)))"},
		{"2^-1", "(expr (^ 2 (- 1)))"},
		{"2^-3^2", "(expr (^ (^ 2 (- 3)) 2))"},
		{"a^b^c", "(expr (^ (^ a b) c))"},
		{"a.^b.^c", "(expr (.^ (.^ a b) c))"},
		{"a**b", "(expr (^ a b))"},
		{"a.**b", "(expr (.^ a b))"},
		{"2^!x", "(expr (^ 2 (! x)))"},
		{"!x == y", "(expr (== (! x) y))"},
		{"~x == y", "(expr (== (! x) y))"},
		{"-a * b", "(expr (* (- a) b))"},
		{"-a'", "(expr (- (' a)))"},
		{"a'^2", "(expr (^ (' a) 2))"},
		{"a^b'", "(expr (' (^ a b)))"},
		{"a.^b'", "(expr (' (.^ a b)))"},
		{"a'*b'", "(expr (* (' a) (' b)))"},
		{"a.'", "(expr (.' a))"},
		{"a''", "(expr (' (' a)))"},
		{"a'(1)", "(expr (index (' a) 1))"},
		{"1:n+1", "(expr (range 1 (+ n 1)))"},
		{"a:b:c", "(expr (range a b c))"},
		{"a:b:c:d", "(expr (range (range a b c) d))"},
		{"1:2 == 1:2", "(expr (== (range 1 2) (range 1 2)))"},
		{"a+1:b*2", "(expr (range (+ a 1) (* b 2)))"},
		{"x < 1:3", "(expr (< x (range 1 3)))"},
		{"a || b && c", "(expr (|| a (&& b c)))"},
		{"a && b | c", "(expr (&& a (| b c)))"},
		{"a | b & c", "(expr (| a (& b c)))"},
		{"a & b == c", "(expr (& a (== b c)))"},
		{"a == b < c", "(expr (< (== a b) c))"},
		{"a != b", "(expr (!= a b))"},
		{"a ~= b", "(expr (!= a b))"},
		{"a <= b >= c > d", "(expr (> (>= (<= a b) c) d))"},
		{"a .* b ./ c .\\ d", "(expr (.\\ (./ (.* a b) c) d))"},
		{"(1 + 2) * 3", "(expr (* (paren (+ 1 2)) 3))"},
		{"- - a", "(expr (- (- a)))"},
		{"+a", "(expr (+ a))"},
		{"!!a", "(expr (! (! a)))"},
		{"-a.b(1)^2", "(expr (- (^ (index (field a b) 1) 2)))"},
		{"a - -b", "(expr (- a (- b)))"},
		// After an operand ++ and -- are always the postfix operators.
		{"y = x++ + 1", "(assign y (+ (post++ x) 1))"},
		{"y = x+++1", "(assign y (+ (post++ x) 1))"},
		{"y = x + +1", "(assign y (+ x (+ 1)))"},
		{"y = ++x", "(assign y (pre++ x))"},
		{"z = [w = 2, 3]", "(assign z (matrix (row (= w 2) 3)))"},
		{"r = [,1]", "(assign r (matrix (row 1)))"},
		{"m .*= 2", "(assign .*= m 2)"},
		{"1 - 2i", "(expr (- 1 2i))"},
	})
}

func TestExpressions(t *testing.T) {
	runParseCases(t, []parseCase{
		{"x", "(expr x)"},
		{"x;", "(expr x);"},
		{"42, 'a', \"b\"", "(expr 42)\n(expr 'a')\n(expr \"b\")"},
		{"'it''s'", `(expr 'it's')`},
		{`"a\tb"`, `(expr "a\tb")`},
		{"f()", "(expr (index f))"},
		{"f(1, 'a')", "(expr (index f 1 'a'))"},
		{"a(1)(2)", "(expr (index (index a 1) 2))"},
		{"c{1}", "(expr (cellindex c 1))"},
		{"c{1, 2}(3)", "(expr (index (cellindex c 1 2) 3))"},
		{"c{:}", "(expr (cellindex c :))"},
		{"a(:)", "(expr (index a :))"},
		{"a(:, 1)", "(expr (index a : 1))"},
		{"a(1, :)", "(expr (index a 1 :))"},
		{"a(end)", "(expr (index a end))"},
		{"a(end-1, :)", "(expr (index a (- end 1) :))"},
		{"a(1:end)", "(expr (index a (range 1 end)))"},
		{"a(end:-1:1)", "(expr (index a (range end (- 1) 1)))"},
		{"a(b(end), end)", "(expr (index a (index b end) end))"},
		{"x([1 end])", "(expr (index x (matrix (row 1 end))))"},
		{"c{end}{1}", "(expr (cellindex (cellindex c end) 1))"},
		{"s.name", "(expr (field s name))"},
		{"s.a.b", "(expr (field (field s a) b))"},
		{"s.end", "(expr (field s end))"},
		{"s.if", "(expr (field s if))"},
		{"s.(name)", "(expr (dynfield s name))"},
		{"s.(['a' 'b']).c", "(expr (field (dynfield s (matrix (row 'a' 'b'))) c))"},
		{"s(2).x{3}", "(expr (cellindex (field (index s 2) x) 3))"},
		{"[]", "(expr (matrix))"},
		{"{}", "(expr (cell))"},
		{"[1, 2; 3, 4]", "(expr (matrix (row 1 2) (row 3 4)))"},
		{"[1 2\n 3 4]", "(expr (matrix (row 1 2) (row 3 4)))"},
		{"[\n 1 2\n 3 4\n]", "(expr (matrix (row 1 2) (row 3 4)))"},
		{"[1, 2, ...\n 3]", "(expr (matrix (row 1 2 3)))"},
		{"[1 -2]", "(expr (matrix (row 1 (- 2))))"},
		{"[1 - 2]", "(expr (matrix (row (- 1 2))))"},
		{"[1 , -2]", "(expr (matrix (row 1 (- 2))))"},
		{"[a' b']", "(expr (matrix (row (' a) (' b))))"},
		{"[a ', b']", "(expr (matrix (row a ', b')))"},
		{"[f(1, 2) 3]", "(expr (matrix (row (index f 1 2) 3)))"},
		{"[1 +2]", "(expr (matrix (row 1 (+ 2))))"},
		{"[x.y z]", "(expr (matrix (row (field x y) z)))"},
		{"[1, 2,]", "(expr (matrix (row 1 2)))"},
		{"[1:3]'", "(expr (' (matrix (row (range 1 3)))))"},
		{"[[1 2]; [3 4]]", "(expr (matrix (row (matrix (row 1 2))) (row (matrix (row 3 4)))))"},
		{"{1, 'two'; [3 4], {5}}", "(expr (cell (row 1 'two') (row (matrix (row 3 4)) (cell (row 5)))))"},
		{"{@(x) x+1, 'a'}", "(expr (cell (row (anon (params x) (+ x 1)) 'a')))"},
		{"{@sin @cos}", "(expr (cell (row (handle sin) (handle cos))))"},
		{"@sin", "(expr (handle sin))"},
		{"@pkg.fn", "(expr (handle pkg.fn))"},
		{"@(x, y) x + y", "(expr (anon (params x y) (+ x y)))"},
		{"@() disp('hi')", "(expr (anon (params) (index disp 'hi')))"},
		{"@(~, varargin) numel(varargin)", "(expr (anon (params ~ varargin) (index numel varargin)))"},
		{"@(x) x.^2 + 1 > 3 && true", "(expr (anon (params x) (&& (> (+ (.^ x 2) 1) 3) true)))"},
		{"cellfun(@(c) c(end), x)", "(expr (index cellfun (anon (params c) (index c end)) x))"},
		{"f = @(x) @(y) x + y;", "(assign f (anon (params x) (anon (params y) (+ x y))));"},
		{"f = @(x) 'str'", "(assign f (anon (params x) 'str'))"},
		{"f = @(x)'str'", "(assign f (anon (params x) 'str'))"},
		{"g = @() 'a'", "(assign g (anon (params) 'a'))"},
		{"h = @(x) ['a', 'b']", "(assign h (anon (params x) (matrix (row 'a' 'b'))))"},
		{"cellfun(@(s) 'x', c, 'UniformOutput', false)",
			"(expr (index cellfun (anon (params s) 'x') c 'UniformOutput' false))"},
		{"f = @(x) x'", "(assign f (anon (params x) (' x)))"},
		{"(@(x) x)(3)", "(expr (index (paren (anon (params x) x)) 3))"},
		{"1e3 + 0x1F + 0b101 + 3i + 1.e3 + .5", "(expr (+ (+ (+ (+ (+ 1e3 0x1F) 0b101) 3i) 1.e3) .5))"},
		{"1..^2", "(expr (.^ 1. 2))"},
		{"f(1,\n  2)", "(expr (index f 1 2))"},
		{"x = 1 + ...\n  2", "(assign x (+ 1 2))"},
		{"a(1).b(2).c = 5", "(assign (field (index (field (index a 1) b) 2) c) 5)"},
		{"x.('dyn') = 1", "(assign (dynfield x 'dyn') 1)"},
		{"c{2}(3) = 1", "(assign (index (cellindex c 2) 3) 1)"},
		{"while ((line = fgetl(fid)) != -1) end", "(while (paren (!= (paren (= line (index fgetl fid))) (- 1))))"},
	})
}

func TestNumberValues(t *testing.T) {
	tests := []struct {
		src   string
		value float64
		imag  bool
		isInt bool
		base  int
	}{
		{"42", 42, false, true, 10},
		{"1e3", 1000, false, false, 10},
		{"1.5d2", 150, false, false, 10},
		{"1.", 1, false, false, 10},
		{".5", 0.5, false, false, 10},
		{"1.e3", 1000, false, false, 10},
		{"0x1F", 31, false, true, 16},
		{"0b101", 5, false, true, 2},
		{"0xFFu8", 255, false, true, 16},
		{"3i", 3, true, true, 10},
		{"2.5J", 2.5, true, false, 10},
		{"1e2j", 100, true, false, 10},
	}
	for _, tt := range tests {
		f, errs := Parse("", []byte(tt.src))
		if len(errs) > 0 || len(f.Body) != 1 {
			t.Errorf("Parse(%q): %v", tt.src, errs)
			continue
		}
		n, ok := f.Body[0].(*ast.ExprStmt).X.(*ast.Number)
		if !ok {
			t.Errorf("Parse(%q) is not a Number", tt.src)
			continue
		}
		if n.Value != tt.value || n.IsImag != tt.imag || n.IsInt != tt.isInt || n.Base != tt.base || n.Text != tt.src {
			t.Errorf("Number(%q) = {Value:%v IsImag:%v IsInt:%v Base:%d Text:%q}", tt.src, n.Value, n.IsImag, n.IsInt, n.Base, n.Text)
		}
	}
	f, _ := Parse("", []byte(`x = "a\n"; y = 'b\n';`))
	s1 := f.Body[0].(*ast.AssignStmt).RHS.(*ast.String)
	s2 := f.Body[1].(*ast.AssignStmt).RHS.(*ast.String)
	if s1.Value != "a\n" || !s1.DoubleQuoted || s2.Value != `b\n` || s2.DoubleQuoted {
		t.Errorf("string values wrong: %+v %+v", s1, s2)
	}
}

func TestAssignments(t *testing.T) {
	runParseCases(t, []parseCase{
		{"x = 1", "(assign x 1)"},
		{"x = 1;", "(assign x 1);"},
		{"x = 1, y = 2;", "(assign x 1)\n(assign y 2);"},
		{"[a, b] = f(x);", "(assign [a b] (index f x));"},
		{"[a, b, ~] = f(x)", "(assign [a b ~] (index f x))"},
		{"[~, i] = max(x);", "(assign [~ i] (index max x));"},
		{"[a] = f", "(assign [a] f)"},
		{"[a b] = size(x)", "(assign [a b] (index size x))"},
		{"[s.a, c{2}, m(1, :)] = deal(1, 2, 3);", "(assign [(field s a) (cellindex c 2) (index m 1 :)] (index deal 1 2 3));"},
		{"x += 1", "(assign += x 1)"},
		{"x -= 1; x *= 2; x /= 2; x ^= 2; x |= 1; x &= 0;",
			"(assign -= x 1);\n(assign *= x 2);\n(assign /= x 2);\n(assign ^= x 2);\n(assign |= x 1);\n(assign &= x 0);"},
		{"x(3) += 2", "(assign += (index x 3) 2)"},
		{"x++", "(incdec ++ x)"},
		{"x--;", "(incdec -- x);"},
		{"++x", "(incdec pre++ x)"},
		{"--x;", "(incdec pre-- x);"},
		{"a(2)++", "(incdec ++ (index a 2))"},
		{"a = b = 3", "(assign a (= b 3))"},
		{"a = b = c = 3;", "(assign a (= b (= c 3)));"},
		{"x = [1 2\n 3 4];\ny = 5", "(assign x (matrix (row 1 2) (row 3 4)));\n(assign y 5)"},
		{"x = y'; z = 'str';", "(assign x (' y));\n(assign z 'str');"},
		{"x(end+1) = 3;", "(assign (index x (+ end 1)) 3);"},
		{"x(:) = [];", "(assign (index x :) (matrix));"},
	})
}

func TestControlFlow(t *testing.T) {
	runParseCases(t, []parseCase{
		{"if x\n  y = 1;\nend", `
(if
  (clause x
    (assign y 1);))`},
		{"if x, y, end", `
(if
  (clause x
    (expr y)))`},
		{"if (x) y = 1; end", `
(if
  (clause (paren x)
    (assign y 1);))`},
		{"if a\n b\nelseif c\n d\nelseif e\n f\nelse\n g\nendif", `
(if
  (clause a
    (expr b))
  (clause c
    (expr d))
  (clause e
    (expr f))
  (else
    (expr g)))`},
		{"if a, else, end", `
(if
  (clause a)
  (else))`},
		{"if a\n if b\n  c\n end\nelse\n d\nend", `
(if
  (clause a
    (if
      (clause b
        (expr c))))
  (else
    (expr d)))`},
		{"while x < 10\n x++;\nendwhile", `
(while (< x 10)
  (incdec ++ x);)`},
		{"while true, break; end", `
(while true
  (break))`},
		{"do\n x--;\nuntil x < 0", `
(do
  (incdec -- x);
  (until (< x 0)))`},
		{"do x = f(x); until (x > 3)\ny", `
(do
  (assign x (index f x));
  (until (paren (> x 3))))
(expr y)`},
		{"for i = 1:n\n s += i;\nend", `
(for i (range 1 n)
  (assign += s i);)`},
		{"for (i = 1:n)\n continue\nendfor", `
(for i (range 1 n)
  (continue))`},
		{"for i = 1:3, disp(i), end", `
(for i (range 1 3)
  (expr (index disp i)))`},
		{"for k = [1 2 3] disp(k); end", `
(for k (matrix (row 1 2 3))
  (expr (index disp k));)`},
		{"for [val, key] = s\n disp(key)\nend", `
(for [val key] s
  (expr (index disp key)))`},
		{"for x = c\nend", "(for x c)"},
		{"for s.i = 1:2, end", "(for (field s i) (range 1 2))"},
		{"parfor i = 1:4\n w(i) = i;\nendparfor", `
(parfor i (range 1 4)
  (assign (index w i) i);)`},
		{"parfor (i = 1:4, 2)\nend", "(parfor i (range 1 4) 2)"},
		{"switch x\n case 1\n  a\n case {2, 3}\n  b\n case 'str'\n  c\n otherwise\n  d\nend", `
(switch x
  (case 1
    (expr a))
  (case (cell (row 2 3))
    (expr b))
  (case 'str'
    (expr c))
  (otherwise
    (expr d)))`},
		{"switch (lower(s)) case 'a', x = 1; case 'b', x = 2; endswitch", `
(switch (paren (index lower s))
  (case 'a'
    (assign x 1);)
  (case 'b'
    (assign x 2);))`},
		{"switch x\n % nothing\nend", "(switch x)"},
		{"function f\n return;\nend", `
(function f (outputs) (params)
  (return))`},
		{"global a b c", "(global a b c)"},
		{"global a = 1 b;", "(global (= a 1) b);"},
		{"persistent n = 0;", "(persistent (= n 0));"},
		{"persistent cache", "(persistent cache)"},
		{"try\n x = f();\ncatch\n x = 0;\nend", `
(try
  (assign x (index f));
  (catch
    (assign x 0);))`},
		{"try\n f();\ncatch err\n disp(err.message);\nend_try_catch", `
(try
  (expr (index f));
  (catch err
    (expr (index disp (field err message)));))`},
		{"try, f(); catch err, disp(err.message); end", `
(try
  (expr (index f));
  (catch err
    (expr (index disp (field err message)));))`},
		{"try, f(); catch, disp('bad'), end", `
(try
  (expr (index f));
  (catch
    (expr (index disp 'bad'))))`},
		{"try\n f\ncatch\n disp(lasterr)\nend", `
(try
  (expr f)
  (catch
    (expr (index disp lasterr))))`},
		{"try\n f\ncatch ME;\n g\nend", `
(try
  (expr f)
  (catch ME
    (expr g)))`},
		{"try\n f\nend", `
(try
  (expr f))`},
		{"unwind_protect\n a\nunwind_protect_cleanup\n b\nend_unwind_protect", `
(unwind_protect
  (expr a)
  (cleanup
    (expr b)))`},
		{"unwind_protect, a; unwind_protect_cleanup, b; end", `
(unwind_protect
  (expr a);
  (cleanup
    (expr b);))`},
	})
}

func TestCommandSyntaxParse(t *testing.T) {
	runParseCases(t, []parseCase{
		{"hold on", `(command hold "on")`},
		{"hold on;", `(command hold "on");`},
		{"format long", `(command format "long")`},
		{"close all", `(command close "all")`},
		{"pkg load statistics", `(command pkg "load" "statistics")`},
		{"disp hello", `(command disp "hello")`},
		{"disp 'hello world'", `(command disp "hello world")`},
		{"x -1", `(command x "-1")`},
		{"a - 1", "(expr (- a 1))"},
		{"a = 1", "(assign a 1)"},
		{"a == 1", "(expr (== a 1))"},
		{"a -1", `(command a "-1")`},
		{"a = 5;\na -1", "(assign a 5);\n(expr (- a 1))"},
		{"a(2) = 5;\na -1", "(assign (index a 2) 5);\n(expr (- a 1))"},
		{"[q, r] = deal(1, 2);\nr -1", "(assign [q r] (index deal 1 2));\n(expr (- r 1))"},
		{"for k = 1:2\n k -1\nend", "(for k (range 1 2)\n  (expr (- k 1)))"},
		{"global g\ng -1", "(global g)\n(expr (- g 1))"},
		{"try\ncatch e\n e -1\nend", "(try\n  (catch e\n    (expr (- e 1))))"},
		{"function r = f(p, ~)\n p -1\n r -1\n q -1\nend\np -1", `
(function f (outputs r) (params p ~)
  (expr (- p 1))
  (expr (- r 1))
  (command q "-1"))
(command p "-1")`},
		{"hold on, plot(x), hold off", "(command hold \"on\")\n(expr (index plot x))\n(command hold \"off\")"},
		{"hold on % keep\nx", "(command hold \"on\")\n(expr x)"},
		{"print -dpng 'my file.png'", `(command print "-dpng" "my file.png")`},
		{"figure 1", `(command figure "1")`},
		{"clear all; clc", "(command clear \"all\");\n(expr clc)"},
		{"x ++", "(incdec ++ x)"},
		{"warning off all", `(command warning "off" "all")`},
		{"if c, hold on, end", "(if\n  (clause c\n    (command hold \"on\")))"},
	})
	f, errs := ParseWithOptions("", []byte("a -1\nb -1"), Options{KnownVars: []string{"a"}})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got, want := dumpBody(f), "(expr (- a 1))\n(command b \"-1\")"; got != want {
		t.Errorf("KnownVars: got\n%s\nwant\n%s", got, want)
	}
	cmd := f.Body[1].(*ast.CommandStmt)
	if cmd.Args[0].Raw != "-1" || cmd.Args[0].Span().Start.Col != 3 || cmd.Name.Name != "b" {
		t.Errorf("command arg = %+v", cmd.Args[0])
	}
}

func TestFunctions(t *testing.T) {
	runParseCases(t, []parseCase{
		{"function f\nend", "(function f (outputs) (params))"},
		{"function f()\nendfunction", "(function f (outputs) (params))"},
		{"function r = f(x)\n r = x;\nend", "(function f (outputs r) (params x)\n  (assign r x);)"},
		{"function [a, b] = f(x, y)\n a = x; b = y;\nend", "(function f (outputs a b) (params x y)\n  (assign a x);\n  (assign b y);)"},
		{"function [a b] = f\nend", "(function f (outputs a b) (params))"},
		{"function [] = f(~, varargin)\nend", "(function f (outputs) (params ~ varargin))"},
		{"function varargout = f(varargin)\nend", "(function f (outputs varargout) (params varargin))"},
		{"function obj = set.prop(obj, v)\nend", "(function set.prop (outputs obj) (params obj v))"},
		{"function r = f(x) r = x; end", "(function f (outputs r) (params x)\n  (assign r x);)"},
		// Functions that are not terminated end at the next function.
		{"function a\n x = 1;\nfunction b\n y = 2;\nfunction c\n z = 3;", `
(function a (outputs) (params)
  (assign x 1);)
(function b (outputs) (params)
  (assign y 2);)
(function c (outputs) (params)
  (assign z 3);)`},
		{"function r = a(x)\n if x\n  r = 1;\n end\nfunction b\n while 1, end", `
(function a (outputs r) (params x)
  (if
    (clause x
      (assign r 1);)))
(function b (outputs) (params)
  (while 1))`},
		// Script file: definitions followed by code.
		{"1;\nfunction r = sq(x)\n r = x^2;\nend\ndisp(sq(3))", `
(expr 1);
(function sq (outputs r) (params x)
  (assign r (^ x 2));)
(expr (index disp (index sq 3)))`},
		// Nested function stays inside its parent.
		{"function outer\n x = 1;\n function inner\n  x = 2;\n end\n inner();\nend", `
(function outer (outputs) (params)
  (assign x 1);
  (function inner (outputs) (params)
    (assign x 2);)
  (expr (index inner));)`},
		{"function a\nend\nfunction b\nend", "(function a (outputs) (params))\n(function b (outputs) (params))"},
	})
	f, _ := Parse("x.m", []byte("function a\n x = 1;\nfunction b\n y = 2;\n"))
	if len(f.Functions) != 2 || f.Functions[0].Terminated || f.Functions[0].Name != "a" || f.Functions[1].Name != "b" {
		t.Fatalf("Functions = %+v", f.Functions)
	}
	if a, b := f.Functions[0].Span(), f.Functions[1].Span(); a.End.Offset > b.Start.Offset {
		t.Errorf("sibling function spans overlap: %v %v", a, b)
	}
	f, _ = Parse("x.m", []byte("function a\nend\n"))
	if !f.Functions[0].Terminated || f.Name != "x.m" {
		t.Errorf("Terminated not set")
	}
}

func TestClassdef(t *testing.T) {
	src := `classdef (Sealed) Point < handle & base.Shape
  properties
    x = 0;
    y
  end
  properties (Access = private, Constant)
    Origin = [0 0]
    name (1,:) char = 'p'
  end
  methods
    function obj = Point(x, y)
      obj.x = x;
      if nargin > 1
        obj.y = y;
      end
    end
    function d = dist(obj)
      d = sqrt(obj.x^2 + obj.y^2);
      properties(obj);
    end
    function obj = set.x(obj, v)
      obj.x = v;
    end
  end
  methods (Static, Access = 'public')
    function p = origin()
      p = Point(0, 0);
    end
    r = declared(a, b)
  end
  events
    Moved
    Deleted
  end
  enumeration
    Red (1, 0, 0)
    Blue
  end
end
x = 1;
`
	want := `
(classdef Point (attrs Sealed) (supers handle base.Shape)
  (properties
    (prop x 0)
    (prop y))
  (properties (attrs (= Access private) Constant)
    (prop Origin (matrix (row 0 0)))
    (prop name 'p'))
  (methods
    (function Point (outputs obj) (params x y)
      (assign (field obj x) x);
      (if
        (clause (> nargin 1)
          (assign (field obj y) y);)))
    (function dist (outputs d) (params obj)
      (assign d (index sqrt (+ (^ (field obj x) 2) (^ (field obj y) 2))));
      (expr (index properties obj));)
    (function set.x (outputs obj) (params obj v)
      (assign (field obj x) v);))
  (methods (attrs Static (= Access 'public'))
    (function origin (outputs p) (params)
      (assign p (index Point 0 0));)
    (signature declared (outputs r) (params a b)))
  (events
    (event Moved)
    (event Deleted))
  (enumeration
    (enum Red 1 0 0)
    (enum Blue)))
(assign x 1);`
	runParseCases(t, []parseCase{
		{src, want},
		{"classdef A\nendclassdef", "(classdef A)"},
		{"classdef A\n properties\n  p\n endproperties\n methods\n endmethods\n events\n endevents\n enumeration\n endenumeration\nend",
			"(classdef A\n  (properties\n    (prop p))\n  (methods)\n  (events)\n  (enumeration))"},
	})
}

func TestComments(t *testing.T) {
	src := "% header\nx = 1; # trailing\n%{\nblock\n%}\ny = [1 ... cont\n 2];\n"
	f, errs := Parse("", []byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	checkSpans(t, src, f)
	var got []string
	for _, c := range f.Comments {
		got = append(got, c.Text)
	}
	want := []string{"% header", "# trailing", "%{\nblock\n%}"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("comments = %q, want %q", got, want)
	}
	if !f.Comments[2].Block || f.Comments[0].Block {
		t.Error("Block flag wrong")
	}
	if f.Comments[1].Span().Start.Line != 2 {
		t.Errorf("comment line = %d", f.Comments[1].Span().Start.Line)
	}
}

func TestSpansAndSuppression(t *testing.T) {
	src := "x = 1;\n  yy = foo(2)\n"
	f, errs := Parse("", []byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	a := f.Body[0].(*ast.AssignStmt)
	b := f.Body[1].(*ast.AssignStmt)
	if !a.Suppressed || b.Suppressed {
		t.Error("Suppressed flags wrong")
	}
	if got := src[a.Sp.Start.Offset:a.Sp.End.Offset]; got != "x = 1" {
		t.Errorf("statement span text = %q", got)
	}
	sp := b.RHS.Span()
	if got := src[sp.Start.Offset:sp.End.Offset]; got != "foo(2)" || sp.Start.Line != 2 || sp.Start.Col != 8 {
		t.Errorf("RHS span = %v %q", sp, got)
	}
	if f.Span().Start.Offset != 0 || f.Span().End.Offset != len(src) {
		t.Errorf("file span = %v", f.Span())
	}
}
