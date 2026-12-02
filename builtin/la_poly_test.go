package builtin_test

import "testing"

func TestLaRootsPoly(t *testing.T) {
	check(t, "roots", "r = roots([1 -6 11 -6]); r2 = roots([1 -3 2]); rc = roots([1 0 1]); z = roots([0 0 1 -3 2 0 0]); q = roots([2 -4]);",
		"isequal(size(r), [3 1])", "norm(sort(r) - [1; 2; 3]) < 1e-10", "norm(sort(r2) - [1; 2]) < 1e-12",
		"iscomplex(rc) && norm(sort(imag(rc)) - [-1; 1]) < 1e-14", "isequal(size(z), [4 1])",
		"norm(sort(z) - [0; 0; 1; 2]) < 1e-12", "q == 2")
	check(t, "roots degenerate", "a = roots([]); b = roots(5); c = roots([0 0]); d = roots([1; -3; 2]); f = roots([1 0 0]);",
		"isempty(a)", "isempty(b)", "isempty(c)", "isequal(size(d), [2 1])", "isequal(f, [0; 0])")
	check(t, "poly", "a = poly([1 2]); b = poly([1 2 3]); c = poly([]); d = poly([1 2; 3 4]); f = poly([1i -1i]); g = poly([1i 2]); h = poly(3); k = poly([1; 2]);",
		"isequal(a, [1 -3 2])", "isequal(b, [1 -6 11 -6])", "c == 1", "isequal(size(d), [1 3])", "norm(d - [1 -5 -2]) < 1e-12",
		"isreal(f) && isequal(f, [1 0 1])", "iscomplex(g) && norm(g - [1, -2-1i, 2i]) < 1e-15", "isequal(h, [1 -3])",
		"isequal(k, [1 -3 2])")
	check(t, "round trip", "p = [1 -10 35 -50 24]; q = poly(roots(p));", "isreal(q)", "norm(q - p) < 1e-9")
	laErrTable(t, [][2]string{
		{"roots([1 2; 3 4])", "roots: P must be a vector"},
		{"roots([1 Inf 2])", "roots: inputs must not contain Inf or NaN"},
		{"poly([1 2 3; 4 5 6])", "poly: input must be square matrix or vector"},
	})
}

func TestLaPolyval(t *testing.T) {
	check(t, "polyval", "a = polyval([1 2 3], 2); b = polyval([1 0 -1], [0 1 2 3]); c = polyval([1 2 3], [1 2; 3 4]); d = polyval([], 3); f = polyval([1 0 1], 1i); g = polyval(5, [1 2 3]'); h = polyval(single([1 1]), 2); k = polyval([1 2], []);",
		"a == 11", "isequal(b, [-1 0 3 8])", "isequal(c, [6 11; 18 27])", "d == 0", "f == 0", "isequal(g, [5; 5; 5])",
		"isa(h, 'single') && h == 3", "isempty(k)")
	check(t, "polyval mu", "y = polyval([2 1], [1 3], [], [1 2]);", "isequal(y, [1 3])")
	check(t, "polyvalm", "A = [1 2; 3 4]; a = polyvalm([1 0 1], A); b = polyvalm([2 3], A); c = polyvalm([1 -5 -2], A);",
		"isequal(a, A*A + eye(2))", "isequal(b, 2*A + 3*eye(2))", "norm(c) < 1e-13")
	laErrTable(t, [][2]string{
		{"polyval([1 2; 3 4], 1)", "polyval: P must be a numeric floating point vector"},
		{"polyvalm([1 2], [1 2 3])", "polyvalm: X must be a square matrix"},
	})
}

func TestLaPolyfit(t *testing.T) {
	check(t, "exact", "p = polyfit([0 1 2 3], [1 3 5 7], 1); q = polyfit([0 1 2 3], [3 2 3 6], 2); c = polyfit([1 2 3], [4 4 4], 0); r = polyfit([0; 1; 2], [1; 2; 5], 2);",
		"isequal(size(p), [1 2])", "norm(p - [2 1]) < 1e-13", "norm(q - [1 -2 3]) < 1e-12", "abs(c - 4) < 1e-14",
		"isequal(size(r), [1 3])", "norm(r - [1 0 1]) < 1e-12")
	check(t, "least squares", "x = [0 1 2 3 4]'; y = 2*x + 1 + [0.1 -0.1 0.2 -0.2 0]'; p = polyfit(x, y, 1); A = [x ones(5, 1)]; c = A \\ y;",
		"norm(p' - c) < 1e-13")
	check(t, "S output", "x = [0 1 2 3]; y = [1 3 5 7.5]; [p, S] = polyfit(x, y, 1);",
		"isstruct(S)", "S.df == 2", "abs(S.normr - norm(polyval(p, x) - y)) < 1e-13", "isequal(size(S.R), [2 2])",
		"S.R(2, 1) == 0", "norm(S.yf - polyval(p, x)) < 1e-13", "norm(S.R'*S.R - S.X'*S.X) < 1e-12",
		"isequal(S.X, [0 1; 1 1; 2 1; 3 1])")
	check(t, "mu output", "x = [10 20 30 40]; y = [1 3 5 7.5]; [p, S, mu] = polyfit(x, y, 1); p0 = polyfit(x, y, 1); [yy, dy] = polyval(p, x, S, mu);",
		"isequal(size(mu), [2 1])", "mu(1) == 25", "abs(mu(2) - std(x)) < 1e-13",
		"norm(polyval(p, x, [], mu) - polyval(p0, x)) < 1e-12", "isequal(size(dy), [1 4])", "all(dy > 0)", "norm(yy - polyval(p0, x)) < 1e-12")
	laErrTable(t, [][2]string{
		{"polyfit([1 2 3], [1 2], 1)", "polyfit: X and Y must be vectors of the same size"},
		{"polyfit([1 2 3], [1 2 3], -1)", "polyfit: N must be a non-negative integer"},
		{"polyfit([1 2 3], [1 2 3], 1.5)", "polyfit: N must be a non-negative integer"},
	})
}

func TestLaConvDeconv(t *testing.T) {
	check(t, "conv", "a = conv([1 1], [1 -1]); b = conv([1 2 3], [1 1]); c = conv([1; 2; 3], [1; 1]); d = conv(2, [1 2 3]); f = conv([1 2i], [1 -2i]); g = conv([1 2 3], 2);",
		"isequal(a, [1 0 -1])", "isequal(b, [1 3 5 3])", "isequal(c, [1; 3; 5; 3])", "isequal(d, [2 4 6])", "isequal(f, [1 0 4])",
		"isequal(g, [2 4 6])")
	// UNVERIFIED: with one row and one column argument the result takes
	// the orientation of the longer argument.
	check(t, "conv mixed orientation", "a = conv([1; 2; 3], [1 1]); b = conv([1 1], [1; 2; 3]);", "isequal(a, [1; 3; 5; 3])", "isequal(b, [1; 3; 5; 3])")
	check(t, "conv shape", "a = conv([1 2 3], [1 1 1], 'same'); b = conv([1 2 3 4], [1 1], 'valid'); c = conv([1 2 3], [1 1], 'full'); d = conv([1 1], [1 2 3], 'valid'); f = conv([1 2 3 4], [1 1], 'same');",
		"isequal(a, [3 6 5])", "isequal(b, [3 5 7])", "isequal(c, [1 3 5 3])", "isempty(d)", "isequal(f, [3 5 7 4])")
	check(t, "deconv", "b = deconv([1 0 -1], [1 1]); [q, r] = deconv([1 5 6], [1 2]); [q2, r2] = deconv([1 5 6 1], [1 2]); [q3, r3] = deconv([1 2], [1 2 3]); [q4, r4] = deconv([2 4 6], 2);",
		"isequal(b, [1 -1])", "isequal(q, [1 3])", "isequal(r, [0 0 0])", "isequal(q2, [1 3 0])", "isequal(r2, [0 0 0 1])",
		"q3 == 0", "isequal(r3, [1 2])", "isequal(q4, [1 2 3])", "isequal(r4, [0 0 0])")
	check(t, "deconv inverts conv", "a = [1 2 3]; b = [4 5]; [q, r] = deconv(conv(a, b), b);", "isequal(q, a)", "norm(r) == 0")
	laErrTable(t, [][2]string{
		{"conv([1 2; 3 4], [1 2])", "conv: both arguments A and B must be vectors"},
		{"conv([1 2], [1 2], 'bad')", "conv: SHAPE argument must be \"full\", \"same\", or \"valid\""},
		{"deconv([1 2; 3 4], [1 2])", "deconv: Y and A must be vectors"},
		{"deconv([1 2 3], [0 1])", "filter: the first element of A must be nonzero"},
	})
}

func TestLaPolyderPolyint(t *testing.T) {
	check(t, "polyder", "a = polyder([1 2 3]); b = polyder(5); c = polyder([1 0 0 0]); d = polyder([0 0 1 2]); f = polyder([1; 2; 3]);",
		"isequal(a, [2 2])", "b == 0", "isequal(c, [3 0 0])", "d == 1", "isequal(f, [2 2])")
	check(t, "polyder product and quotient", "k = polyder([1 2], [1 3]); [q, d] = polyder([1 2], [1 3]); [q2, d2] = polyder([1 0], [1 0 1]);",
		"isequal(k, [2 5])", "q == 1", "isequal(d, [1 6 9])", "isequal(q2, [-1 0 1])", "isequal(d2, [1 0 2 0 1])")
	check(t, "polyint", "a = polyint([2 2]); b = polyint([3 2 1]); c = polyint(4); d = polyder(polyint([5 4 3]));",
		"isequal(a, [1 2 0])", "isequal(b, [1 1 1 0])", "isequal(c, [4 0])", "isequal(d, [5 4 3])")
	laErrTable(t, [][2]string{
		{"polyder([1 2; 3 4])", "polyder: argument must be a vector"},
		{"polyint()", "Invalid call to polyint"},
	})
}
