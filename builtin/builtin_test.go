package builtin_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gdey/goctave/builtin"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

func newInterp() (*interp.Interp, *bytes.Buffer) {
	in := interp.New()
	builtin.RegisterAll(in)
	var out bytes.Buffer
	in.SetStdout(&out)
	return in, &out
}

// check runs src and requires every Octave expression in checks to be true.
func check(t *testing.T, name, src string, checks ...string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		in, out := newInterp()
		ctx := context.Background()
		if err := in.EvalString(ctx, "test", src); err != nil {
			t.Fatalf("unexpected error: %v (output %q)", err, out.String())
		}
		for _, c := range checks {
			vals, err := in.EvalValues(ctx, c, 1)
			if err != nil || len(vals) != 1 {
				t.Errorf("check %q: %v", c, err)
				continue
			}
			if ok, err := value.IsTrue(vals[0]); err != nil || !ok {
				t.Errorf("check failed: %s", c)
			}
		}
	})
}

func TestSizeFamily(t *testing.T) {
	check(t, "size", "a = size(zeros(2, 3)); [r, c] = size(zeros(2, 3)); d = size(zeros(2, 3), 2); e = size(5);",
		"isequal(a, [2 3])", "r == 2", "c == 3", "d == 3", "isequal(e, [1 1])")
	check(t, "size nd", "x = zeros(2, 3, 4); a = size(x); [r, c] = size(x); [p, q, s, u] = size(x); d = size(x, 3); e = size(x, 5); f = size(x, [1 3]);",
		"isequal(a, [2 3 4])", "r == 2", "c == 12", "p == 2 && q == 3 && s == 4 && u == 1", "d == 4", "e == 1", "isequal(f, [2 4])")
	check(t, "size one output var", "sz = size('hello');", "isequal(sz, [1 5])")
	check(t, "numel ndims", "a = numel(zeros(3, 4)); b = ndims(zeros(2, 3, 4)); c = ndims(5); d = numel({1, 2, 3}); e = numel('abc');",
		"a == 12", "b == 3", "c == 2", "d == 3", "e == 3")
	check(t, "rows columns length", "x = zeros(3, 7); a = rows(x); b = columns(x); c = length(x); d = length([]); e = length(zeros(0, 5));",
		"a == 3", "b == 7", "c == 7", "d == 0", "e == 0")
	check(t, "isempty", "a = isempty([]); b = isempty(0); c = isempty(''); d = isempty({}); e = isempty(zeros(0, 3)); f = isempty(struct_free());\nfunction s = struct_free(), s.a = 1; end",
		"a", "!b", "c", "d", "e", "!f")
}

func TestConstructors(t *testing.T) {
	check(t, "zeros forms", "function r = any_nonzero(x), r = false; for v = x(:)', if v, r = true; end, end, end\na = zeros(2); b = zeros(2, 3); c = zeros([2 3]); d = zeros(); e = zeros(2, 3, 'int32'); f = zeros(0, 3); g = zeros(-1, 2);",
		"isequal(size(a), [2 2])", "isequal(size(b), [2 3])", "isequal(size(c), [2 3])", "isequal(d, 0)",
		"isa(e, 'int32') && isequal(size(e), [2 3])", "isequal(size(f), [0 3])", "isequal(size(g), [0 2])", "!any_nonzero(b)")
	check(t, "ones", "a = ones(2, 2); b = ones(1, 3, 'uint8'); c = ones(2, 3, 2);",
		"isequal(a, [1 1; 1 1])", "isa(b, 'uint8')", "isequal(size(c), [2 3 2])")
	check(t, "eye", "a = eye(2); b = eye(2, 3); c = eye([3 2]); d = eye();",
		"isequal(a, [1 0; 0 1])", "isequal(b, [1 0 0; 0 1 0])", "isequal(c, [1 0; 0 1; 0 0])", "d == 1")
	check(t, "cell", "a = cell(2, 3); b = cell(2); c = cell(); d = cell(1, 2);",
		"iscell(a) && isequal(size(a), [2 3])", "isequal(size(b), [2 2])", "isequal(size(c), [0 0])", "isempty(d{2})")
	check(t, "true false", "a = true; b = false(2, 2); c = true(1, 3);",
		"islogical(a) && a", "islogical(b) && isequal(size(b), [2 2]) && !b(1)", "isequal(c, [true true true])")
	check(t, "constants", "a = pi; b = e; c = Inf; d = -inf; f = NaN; g = eps; h = i; k = NaN(2, 2); m = Inf(1, 3); n = pi(1, 2);",
		"a > 3.14159 && a < 3.1416", "b > 2.718 && b < 2.719", "isinf(c)", "isinf(d) && d < 0", "isnan(f)", "g == 2^-52",
		"h * h == -1", "isequal(size(k), [2 2]) && isnan(k(2, 2))", "isequal(size(m), [1 3])", "isequal(size(n), [1 2])")
	check(t, "NA and nan compare", "a = NA; b = nan == nan;", "isnan(a)", "!b")
	check(t, "eps of x", "a = eps(1); b = eps(1e10); c = eps('single'); d = eps(single(1));",
		"a == 2^-52", "b > 1e-6 && b < 1e-5", "c == 2^-23", "d == 2^-23 && isa(d, 'single')")
	check(t, "limits", "a = intmax('int8'); b = intmin('int8'); c = intmax(); d = intmax('uint64'); f = realmax; g = realmin; h = flintmax; k = intmin(int16(5));",
		"a == 127 && isa(a, 'int8')", "b == -128", "c == 2147483647 && isa(c, 'int32')", "isa(d, 'uint64') && d > 1e19",
		"f > 1e308", "g > 0 && g < 1e-307", "h == 2^53", "k == -32768 && isa(k, 'int16')")
}

func TestTypesAndPredicates(t *testing.T) {
	check(t, "class", "a = class(1); b = class('s'); c = class(true); d = class({}); e2 = class(int8(1)); f = class(@numel); s.x = 1; g = class(s); h = class(single(1));",
		"isequal(a, 'double')", "isequal(b, 'char')", "isequal(c, 'logical')", "isequal(d, 'cell')",
		"isequal(e2, 'int8')", "isequal(f, 'function_handle')", "isequal(g, 'struct')", "isequal(h, 'single')")
	check(t, "isa", "a = isa(1, 'double'); b = isa(1, 'numeric'); c = isa(int8(1), 'integer'); d = isa(1, 'float'); f = isa(int8(1), 'float'); g = isa('a', 'numeric');",
		"a", "b", "c", "d", "!f", "!g")
	check(t, "conversions", "a = int8(200); b = uint8(-5); c = int32(2.5); d = int32(-2.5); f = double('A'); g = char(72); h = logical([2 0 -1]); k = single(1) / 3; m = uint8(3.5);",
		"a == 127", "b == 0", "c == 3", "d == -3", "f == 65", "isequal(g, 'H')", "isequal(h, [true false true])", "isa(k, 'single')", "m == 4")
	check(t, "char forms", "a = char([72 105]); b = char('a', 'bcd'); c = char({'x', 'yz'}); d = char(65:67);",
		"isequal(a, 'Hi')", "isequal(size(b), [2 3]) && isequal(b(1, :), 'a  ')", "isequal(size(c), [2 2])", "isequal(d, 'ABC')")
	check(t, "is predicates", "s.a = 1;",
		"isnumeric(1) && !isnumeric('a') && !isnumeric(true) && isnumeric(int8(1))",
		"ischar('a') && !ischar(1)", "iscell({}) && !iscell(1)", "isstruct(s) && !isstruct(1)",
		"islogical(true) && !islogical(1)", "isreal(1) && !isreal(1i) && iscomplex(1i)",
		"isfloat(1) && isfloat(single(1)) && !isfloat(int8(1))", "isinteger(int8(1)) && !isinteger(1)",
		"is_function_handle(@numel) && !is_function_handle(1)",
		"iscellstr({'a', 'b'}) && !iscellstr({'a', 1}) && iscellstr({})",
		"isscalar(1) && !isscalar([1 2])", "isvector([1 2]) && isvector([1; 2]) && !isvector(ones(2))",
		"isrow([1 2]) && !isrow([1; 2])", "iscolumn([1; 2]) && !iscolumn([1 2])",
		"ismatrix(ones(2)) && issquare(ones(2)) && !issquare(ones(2, 3))",
		"isfield(s, 'a') && !isfield(s, 'b') && !isfield(5, 'a')", "isequal(isfield(s, {'a', 'z'}), [true false])",
		"isequal(isnan([1 NaN]), [false true])", "isequal(isinf([Inf 1 -Inf]), [true false true])",
		"isequal([1 2], [1 2]) && !isequal([1 2], [1 3]) && isequal('a', 'a', 'a') && !isequal(1, 1, 2)")
	check(t, "isvarname", "", "isvarname('abc') && isvarname('_a1') && !isvarname('1a') && !isvarname('for') && !isvarname('a b')")
}

func TestOutputFunctions(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"disp scalar", "disp(5)", "5\n"},
		{"disp string", "disp('hello')", "hello\n"},
		{"printf", `printf("%d %s %5.2f\n", 7, "x", 3.14159)`, "7 x  3.14\n"},
		{"printf no newline", `printf("a"); printf("b\n")`, "ab\n"},
		{"fprintf stdout", `fprintf("%d\n", 3); fprintf(1, "%s\n", "q")`, "3\nq\n"},
		{"fprintf stderr default merged", `fprintf(2, "err\n")`, "err\n"},
		{"puts fputs", `puts("p\n"); fputs(1, "f\n");`, "p\nf\n"},
		// puts and fputs return their status, which an unterminated statement shows.
		{"puts status", `puts("p\n")`, "p\nans = 0\n"},
		{"fdisp", "fdisp(1, 5)", "5\n"},
		{"sprintf", `s = sprintf("%d-%d", 1, 2); disp(s)`, "1-2\n"},
		{"display", "display(5)", "5\n"},
		{"warning format", `warning("w %d", 1)`, "warning: w 1\n"},
		{"warning id", `warning("Pkg:id", "with id %s", "x")`, "warning: with id x\n"},
		{"warning off all", `warning("off", "all"); warning("x"); warning("on", "all"); warning("y")`, "warning: y\n"},
		{"lastwarn", `warning("off", "all"); warning("on", "all"); warning("My:w", "last one"); [m, id] = lastwarn(); printf("%s|%s\n", m, id)`,
			"warning: last one\nlast one|My:w\n"},
		{"who", "ab = 1; c = 2; who", "Variables visible from the current scope:\n\nab  c\n\n"},
		{"evalc", `s = evalc("disp(42)"); printf("[%s]", s)`, "[42\n]"},
		{"eval error message in catch", `eval("error('E:x', 'oops')", "disp(lasterr())")`, "oops\n"},
		{"singular warning", "x = [1 2; 2 4] \\ [1; 2];", "warning: matrix singular to machine precision\n"},
		{"singular warning off", "warning('off', 'Octave:singular-matrix'); x = [1 2; 2 4] \\ [1; 2];", ""},
		{"toc prints", "tic; t = toc; printf('%d\\n', t >= 0)", "1\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, out := newInterp()
			if err := in.EvalString(context.Background(), "test", tc.src); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out.String() != tc.want {
				t.Errorf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}

func TestBuiltinErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"size no args", "size()", "Invalid call to size.  Correct usage is:\n\n -- SZ = size (A)\n -- DIM_SZ = size (A, DIM)\n -- DIM_SZ = size (A, D1, D2, ...)\n -- [ROWS, COLS, ..., DIM_N_SZ] = size (...)"},
		{"zeros bad class", "zeros(2, 'foo')", "invalid data type specified"},
		{"ones char class", "ones(2, 'char')", "ones: invalid class name"},
		{"error id", "error('Octave:my-id', 'msg here')", "msg here"},
		{"error single id", "error('Just:id')", "call to error with message identifier 'Just:id' requires message"},
		{"error with colon text", "error('value: %d', 3)", "value: 3"},
		{"error trailing newline", `error("stop\n")`, "stop"},
		{"fprintf bad fid", `fprintf(7, "x")`, "fprintf: invalid stream number = 7"},
		{"deal mismatch", "[a, b] = deal(1, 2, 3)", "deal: nargin > 1 and nargin != nargout"},
		{"keyboard", "keyboard()", "keyboard: not available in embedded mode"},
		{"nargoutchk", "function r = f(), nargoutchk(1, 1); r = 1; end\nf();", "nargoutchk: Not enough output arguments"},
		{"rethrow non struct", "rethrow(5)", "octave_base_value::map_value(): wrong type argument 'scalar'"},
		{"feval unknown", "feval('no_such_function_xyz')", "feval: function 'no_such_function_xyz' not found"},
		{"int class mix", "int8(1) + int16(1)", "binary operator '+' not implemented for 'int8 scalar' by 'int16 scalar' operations"},
		{"division nonconformant", "[1 2; 3 4] \\ [1 2 3]", `operator \: nonconformant arguments (op1 is 2x2, op2 is 1x3)`},
		{"double of cell", "double({1})", "invalid conversion from cell to double"},
		{"print_usage top level", "print_usage()", "print_usage: only valid inside functions"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, _ := newInterp()
			err := in.EvalString(context.Background(), "test", tc.src)
			var e *interp.Error
			if !errors.As(err, &e) {
				t.Fatalf("got %v, want an *interp.Error", err)
			}
			if e.Message != tc.want {
				t.Errorf("got %q, want %q", e.Message, tc.want)
			}
		})
	}
}

func TestErrorIdentifiers(t *testing.T) {
	check(t, "ids", `
try, error('Pkg:sub:id', 'm'); catch e1, end
try, error('no id: %d', 1); catch e2, end
try, x = [1 2 3]; x(9); catch e3, end
try, undefined_name_q; catch e4, end
try, [1 2] + [1 2 3]; catch e5, end`,
		"isequal(e1.identifier, 'Pkg:sub:id')", "isempty(e2.identifier)", "isequal(e2.message, 'no id: 1')",
		"isequal(e3.identifier, 'Octave:index-out-of-bounds')", "isequal(e4.identifier, 'Octave:undefined-function')",
		"isequal(e5.identifier, 'Octave:nonconformant-args')")
}

func TestOperatorFunctions(t *testing.T) {
	check(t, "binary forms", "",
		"plus(1, 2) == 3", "plus(1, 2, 3) == 6", "minus(5, 2) == 3", "isequal(times([1 2], [3 4]), [3 8])",
		"isequal(mtimes([1 2], [3; 4]), 11)", "rdivide(6, 3) == 2", "ldivide(2, 6) == 3",
		"isequal(mrdivide([2 4], 2), [1 2])", "isequal(mldivide([2 0; 0 4], [2; 4]), [1; 1])",
		"isequal(power([1 2 3], 2), [1 4 9])", "isequal(mpower([1 1; 0 1], 2), [1 2; 0 1])",
		"eq(1, 1) && ne(1, 2) && lt(1, 2) && le(2, 2) && gt(3, 2) && ge(2, 2)",
		"and(1, 1) && !and(1, 0) && or(0, 1) && !or(0, 0) && and(1, 1, 1) && xor(1, 0) && !xor(1, 1)",
		"uminus(3) == -3", "not(0)", "isequal(transpose([1 2]), [1; 2])", "ctranspose(1i) == -1i")
	check(t, "colon cat", "",
		"isequal(colon(1, 4), 1:4)", "isequal(colon(1, 2, 7), [1 3 5 7])", "isequal(horzcat([1 2], 3), [1 2 3])",
		"isequal(vertcat([1 2], [3 4]), [1 2; 3 4])", "isequal(cat(1, [1 2], [3 4]), [1 2; 3 4])",
		"isequal(cat(2, [1 2], [3 4]), [1 2 3 4])", "isequal(size(cat(3, [1 2], [3 4])), [1 2 2])",
		"isequal(horzcat('ab', 'cd'), 'abcd')", "isempty(horzcat())")
}

func TestLinearAlgebraHooks(t *testing.T) {
	check(t, "solve", "function m = max_abs(v), m = 0; for e = v(:)', if e < 0, e = -e; end, if e > m, m = e; end, end, end\nA = [4 1; 2 3]; b = [1; 2]; x = A \\ b; r = A * x - b; y = b' / A; r2 = y * A - b';",
		"max_abs(r) < 1e-12", "max_abs(r2) < 1e-12")
	check(t, "least squares", "A = [1 0; 0 1; 1 1]; b = [1; 1; 2]; x = A \\ b;", "isequal(size(x), [2 1])", "x(1) > 0.999 && x(1) < 1.001")
	check(t, "matrix power", "A = [2 0; 0 3]; B = A ^ -1; C = A ^ 0.5; D = 2 ^ [1 0; 0 2];",
		"B(1, 1) == 0.5", "C(2, 2) > 1.7320 && C(2, 2) < 1.7321", "D(1, 1) > 1.999 && D(1, 1) < 2.001 && D(2, 2) > 3.999 && D(2, 2) < 4.001")
	check(t, "scalar cases untouched", "a = 6 / 3; b = 2 \\ 6; c = 2 ^ 10; d = [2 4] / 2; f = 2 \\ [2 4];",
		"a == 2", "b == 3", "c == 1024", "isequal(d, [1 2])", "isequal(f, [1 2])")
	// The process-wide hooks serve value.Binary callers without an interpreter.
	newInterp()
	r, err := value.Binary(value.OpLeftDiv, value.Matrix(2, 2, []float64{2, 0, 0, 4}), value.Col(2, 4))
	if err != nil || !value.Equal(r, value.Col(1, 1)) {
		t.Errorf("value.Hooks.LeftDivide: %v %v", r, err)
	}
}

func TestWorkspaceFunctions(t *testing.T) {
	check(t, "exist", "x = 1; function f(), end",
		"exist('x') == 1", "exist('x', 'var') == 1", "exist('f') == 103", "exist('zeros') == 5",
		"exist('zeros', 'builtin') == 5", "exist('zzz_none') == 0", "exist('x', 'builtin') == 0")
	check(t, "clear patterns", "aa = 1; ab = 2; b = 3; clear a*; n = who();", "isequal(n, {'b'})")
	check(t, "clear -x", "aa = 1; b = 3; clear -x aa; n = who();", "isequal(n, {'aa'})")
	check(t, "clear global", "global g; g = 5; clear -all; global g; e = isempty(g);", "e")
	check(t, "isglobal", "global g; x = 1; a = isglobal('g'); b = isglobal('x');", "a", "!b")
	check(t, "func handles", "f = str2func('numel'); g = str2func('@(x) x + 1'); s = func2str(g);",
		"f([1 2 3]) == 3", "g(1) == 2", "isequal(s, '@(x) x + 1')")
	check(t, "feval", "a = feval(@plus, 1, 2); b = feval('minus', 5, 1); [r, c] = feval(@size, zeros(2, 3));",
		"a == 3", "b == 4", "r == 2 && c == 3")
	check(t, "eval forms", "eval('a = 1;'); b = eval('2 * 3'); eval('bad syntax here (', 'c = 9;'); eval('error(\"x\")', 'd = 1;');",
		"a == 1", "b == 6", "c == 9", "d == 1")
	check(t, "nargchk", "m1 = nargchk(1, 2, 0); m2 = nargchk(1, 2, 3); m3 = nargchk(1, 2, 1);",
		"isequal(m1, 'not enough input arguments')", "isequal(m2, 'too many input arguments')", "isempty(m3)")
	check(t, "time", "t0 = time(); c = clock(); n = now(); d = date(); id = tic; el = toc(id);",
		"t0 > 1e9", "numel(c) == 6 && c(1) >= 2024", "n > 7e5", "ischar(d) && numel(d) == 11", "el >= 0", "isa(id, 'uint64')")
	check(t, "format", "format long; format short; format;", "true")
	check(t, "version", "v = version();", "ischar(v)", "exist('OCTAVE_VERSION', 'builtin') == 5")
}

func TestRegisterAllIsIdempotent(t *testing.T) {
	in := interp.New()
	builtin.RegisterAll(in)
	n := len(in.FunctionNames())
	builtin.RegisterAll(in)
	if m := len(in.FunctionNames()); m != n {
		t.Errorf("second RegisterAll changed the function count: %d -> %d", n, m)
	}
	names := " " + strings.Join(in.FunctionNames(), " ") + " "
	for _, want := range strings.Fields("size numel ndims rows columns length isempty zeros ones eye cell class isa " +
		"double single int8 int16 int32 int64 uint8 uint16 uint32 uint64 logical char true false pi e Inf inf NaN nan NA eps " +
		"i j I J realmax realmin intmax intmin flintmax disp display printf fprintf sprintf puts fputs fdisp error warning " +
		"rethrow lasterr print_usage isargout narginchk nargoutchk exist isvarname func2str str2func feval eval evalc tic toc " +
		"clock time now date rand randn randi randperm format more clear who whos deal input keyboard exit quit colon horzcat " +
		"vertcat cat plus minus times rdivide ldivide mtimes mrdivide mldivide power mpower uminus not and or eq ne lt le gt ge " +
		"transpose ctranspose nargin nargout") {
		if !strings.Contains(names, " "+want+" ") {
			t.Errorf("built-in %q is not registered", want)
		}
	}
}
