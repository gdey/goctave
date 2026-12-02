package builtin_test

import "testing"

func TestLaDetInv(t *testing.T) {
	check(t, "det", "a = det([4 7; 2 6]); b = det(eye(3)); c = det([]); d = det(5); f = det([1 2; 2 4]); g = det([1 2i; 3 4]); [h, rc] = det([4 7; 2 6]);",
		"abs(a - 10) < 1e-13", "b == 1", "c == 1", "d == 5", "abs(f) < 1e-15", "abs(g - (4 - 6i)) < 1e-14", "abs(h - 10) < 1e-13",
		"rc > 0 && rc < 1")
	check(t, "inv", "A = [4 7; 2 6]; Ai = inv(A); [X, rc] = inv(A); E = inv([]); s = inv(4); C = inv([1 2i; 3 4]); Y = inverse(A);",
		"norm(Ai - [0.6 -0.7; -0.2 0.4]) < 1e-14", "isequal(X, Ai)", "abs(rc - rcond(A)) < 1e-15", "isempty(E)", "s == 0.25",
		"norm(C*[1 2i; 3 4] - eye(2)) < 1e-14", "isequal(Y, Ai)")
	check(t, "single", "x = inv(single([2 0; 0 4])); d = det(single(3));", "isa(x, 'single')", "isequal(x, single([0.5 0; 0 0.25]))", "isa(d, 'single')")
	check(t, "singular two outputs do not warn", "[x, rc] = inv([1 2; 2 4]);", "rc == 0", "all(isinf(x(:)))")
	if got, want := laPrint(t, "x = inv([1 2; 2 4]); disp(all(isinf(x(:))))"), "warning: matrix singular to machine precision\n1\n"; got != want {
		t.Errorf("inv singular: got %q want %q", got, want)
	}
	if got, want := laPrint(t, "x = inv(0); disp(x)"), "Inf\n"; got != want {
		t.Errorf("inv(0): got %q want %q", got, want)
	}
	laErrTable(t, [][2]string{
		{"inv([1 2 3; 4 5 6])", "inv: A must be a square matrix"},
		// UNVERIFIED: the alias reports its own name.
		{"inverse([1 2 3])", "inverse: A must be a square matrix"},
		{"det([1 2 3])", "det: A must be a square matrix"},
		{"inv()", "Invalid call to inv"},
		// UNVERIFIED: exact wording for integer-class input.
		{"inv('a')", "inv: wrong type argument 'sq_string'"},
	})
}

func TestLaTraceKron(t *testing.T) {
	check(t, "trace", "a = trace([1 2; 3 4]); b = trace([]); c = trace(7); d = trace([1+1i 0; 0 2]); f = trace(int8([100 0; 0 100])); g = trace(single(eye(2)));",
		"a == 5", "b == 0", "c == 7", "d == 3 + 1i", "isa(f, 'int8') && f == 127", "isa(g, 'single') && g == 2")
	check(t, "kron", "a = kron([1 2], [1; 1]); b = kron([1 2; 3 4], eye(2)); c = kron([1 2], [1; 1], [1 2]); d = kron([1i 1], [1 2]); f = kron(2, 3);",
		"isequal(a, [1 2; 1 2])", "isequal(b, [1 0 2 0; 0 1 0 2; 3 0 4 0; 0 3 0 4])", "isequal(c, [1 2 2 4; 1 2 2 4])",
		"isequal(d, [1i 2i 1 2])", "f == 6")
	laErrTable(t, [][2]string{
		{"trace(ones(2, 2, 2))", "trace: only valid on 2-D objects"},
		{"trace(ones(2, 2, 2))", "trace: only valid on 2-D objects"},
		{"kron([1 2])", "Invalid call to kron"},
	})
}

func TestLaNorm(t *testing.T) {
	check(t, "vector", "a = norm([3 4]); b = norm([3; 4]); c = norm([1 2 3], 1); d = norm([1 -5 3], Inf); f = norm([1 -5 3], -Inf); g = norm([1 2 2], 'fro'); h = norm([3 4i]); k = norm([1 0 2], 0); m = norm([1 2 3], 3); n = norm([1 -5], 'inf');",
		"a == 5", "b == 5", "c == 6", "d == 5", "f == 1", "g == 3", "h == 5", "k == 2", "abs(m - 36^(1/3)) < 1e-14", "n == 5")
	check(t, "matrix", "M = [1 2; 3 4]; a = norm(M); b = norm(M, 1); c = norm(M, Inf); d = norm(M, 'fro'); f = norm(M, 2); g = norm([1 2i; 3 4], 1);",
		"abs(a - 5.464985704219043) < 1e-13", "b == 6", "c == 7", "abs(d - sqrt(30)) < 1e-14", "f == a", "g == 6")
	check(t, "empty scalar single", "a = norm([]); b = norm(-5); c = norm(single([3 4])); d = norm(zeros(0, 3));",
		"a == 0", "b == 5", "isa(c, 'single') && c == 5", "d == 0")
	check(t, "rows columns", "M = [3 4; 6 8]; r = norm(M, 'rows'); c = norm(M, 'columns'); r1 = norm(M, 1, 'rows'); ci = norm(M, Inf, 'cols');",
		"isequal(r, [5; 10])", "norm(c - [sqrt(45) sqrt(80)]) < 1e-14", "isequal(r1, [7; 14])", "isequal(ci, [6 8])")
	check(t, "vecnorm", "M = [3 4; 6 8]; a = vecnorm(M); b = vecnorm(M, 2, 2); c = vecnorm(M, 1); d = vecnorm([3 4]); f = vecnorm(M, Inf, 2); g = vecnorm([3i 4]);",
		"norm(a - [sqrt(45) sqrt(80)]) < 1e-14", "isequal(b, [5; 10])", "isequal(c, [9 12])", "d == 5", "isequal(f, [4; 8])", "g == 5")
	laErrTable(t, [][2]string{
		{"norm({1})", "xnorm: wrong type argument 'cell'"},
		{"norm([1 2; 3 4], 0.5)", "norm: matrix p-norm is only implemented for p = 1, 2, Inf and \"fro\""},
		{"norm([1 2], 'bad')", "norm: unrecognized option: bad"},
		{"vecnorm([1 2], -1)", "vecnorm: P must be positive real scalar or Inf"},
	})
}

func TestLaCondRank(t *testing.T) {
	check(t, "cond", "a = cond(eye(3)); b = cond([1 2; 3 4]); c = cond([1 2; 3 4], 1); d = cond([1 2; 2 4]); f = cond([]); g = cond([1 2; 3 4], 'fro'); h = cond([1 2; 3 4], Inf); k = cond([1 2; 2 4], 1);",
		"a == 1", "abs(b - 14.933034373659268) < 1e-11", "abs(c - 21) < 1e-12", "d > 1e15", "f == 0", "abs(g - 15) < 1e-12",
		"abs(h - 21) < 1e-12", "isinf(k)")
	check(t, "rcond", "a = rcond(eye(2)); b = rcond([1 2; 3 4]); c = rcond([1 2; 2 4]); d = rcond([]);",
		"a == 1", "abs(b - 1/21) < 1e-15", "c < eps", "isinf(d)")
	check(t, "rank", "a = rank(magic(4)); b = rank(eye(3)); c = rank([1 2; 2 4]); d = rank(zeros(2)); f = rank([1 2 3; 4 5 6]); g = rank([]); h = rank([1 0; 0 1e-10], 1e-5);",
		"a == 3", "b == 3", "c == 1", "d == 0", "f == 2", "g == 0", "h == 1")
	check(t, "null orth", "A = [1 1; 1 1]; N = null(A); O = orth(A); N2 = null(eye(2)); O3 = orth(eye(3)); N4 = null([1 2 3; 4 5 6; 7 8 9]);",
		"isequal(size(N), [2 1])", "norm(A*N) < 1e-14", "abs(norm(N) - 1) < 1e-14", "isequal(size(O), [2 1])",
		"abs(abs(O(1)) - sqrt(0.5)) < 1e-14", "isequal(size(N2), [2 0])", "isequal(size(O3), [3 3])",
		"isequal(size(N4), [3 1])", "norm([1 2 3; 4 5 6; 7 8 9]*N4) < 1e-13")
	check(t, "pinv", "A = [1 2; 3 4; 5 6]; P = pinv(A); Z = pinv(zeros(2, 3)); s = pinv(4); Q = pinv([1 2; 2 4]); E = pinv(zeros(0, 3));",
		"isequal(size(P), [2 3])", "norm(A*P*A - A) < 1e-12", "norm(P*A - eye(2)) < 1e-12", "isequal(Z, zeros(3, 2))", "s == 0.25",
		"norm(Q - [1 2; 2 4]/25) < 1e-14", "isequal(size(E), [3 0])")
	laErrTable(t, [][2]string{
		{"rank([1 2i])", "rank: complex input is not implemented yet"},
		{"rcond([1 2 3])", "rcond: A must be a square matrix"},
		{"cond([1 2 3; 4 5 6], 1)", "cond: A must be a square matrix if P != 2"},
	})
}

func TestLaRrefCompanLinsolve(t *testing.T) {
	check(t, "rref", "[r, k] = rref([1 2 3; 4 5 6; 7 8 9]); r2 = rref([2 4; 1 3]); [r3, k3] = rref([0 0 1; 0 0 2]); r4 = rref([1 2 3]);",
		"norm(r - [1 0 -1; 0 1 2; 0 0 0]) < 1e-12", "isequal(k, [1 2])", "isequal(r2, eye(2))", "isequal(r3, [0 0 1; 0 0 0])",
		"isequal(k3, 3)", "isequal(r4, [1 2 3])")
	check(t, "compan", "a = compan([1 2 3]); b = compan([2 4 6 8]); c = compan(5);",
		"isequal(a, [-2 -3; 1 0])", "isequal(b, [-2 -3 -4; 1 0 0; 0 1 0])", "isequal(size(c), [0 0])")
	check(t, "compan roots", "p = [1 -6 11 -6]; e = sort(eig(compan(p)));", "norm(e - [1; 2; 3]) < 1e-10")
	check(t, "linsolve", "A = [2 1; 1 3]; b = [3; 5]; x = linsolve(A, b); o.TRANSA = true; y = linsolve([1 2; 0 1], [1; 1], o); [z, r] = linsolve(A, b);",
		"norm(A*x - b) < 1e-14", "norm([1 0; 2 1]*y - [1; 1]) < 1e-14", "isequal(z, x)", "abs(r - rcond(A)) < 1e-15")
	laErrTable(t, [][2]string{
		{"compan([1 2; 3 4])", "compan: C must be a vector"},
		{"linsolve([1 2; 3 4], [1 2 3])", "linsolve: A and B must have the same number of rows"},
	})
}

func TestLaPredicates(t *testing.T) {
	check(t, "issymmetric", "a = issymmetric([1 2; 2 1]); b = issymmetric([1 2; 3 1]); c = issymmetric([1 2 3]); d = issymmetric([1 2; 2.001 1], 0.01); f = issymmetric('a'); g = issymmetric([1 2i; 2i 1]); h = issymmetric(5); k = issymmetric([0 1; -1 0], 'skew'); m = issymmetric({1});",
		"a && islogical(a)", "!b", "!c", "d", "!f", "g", "h", "k", "!m")
	check(t, "ishermitian", "a = ishermitian([1 2i; -2i 1]); b = ishermitian([1 2i; 2i 1]); c = ishermitian([1 2; 2 1]);", "a", "!b", "c")
	check(t, "isdefinite", "a = isdefinite([2 0; 0 1]); b = isdefinite([1 2; 2 1]); c = isdefinite([1 0; 0 0]); d = isdefinite([1 2; 3 4]);",
		"a", "!b", "!c", "!d")
	check(t, "shape", "a = isdiag(eye(2)); b = isdiag([1 2; 0 1]); c = istriu([1 2; 0 3]); d = istril([1 2; 0 3]); f = istril([1 0; 2 3]); g = isdiag([1 0 0; 0 2 0]); h = istriu('a'); k = isdiag([]); m = isbanded([1 2 0; 3 4 5; 0 6 7], 1, 1); n = isbanded([1 2 0; 3 4 5; 0 6 7], 0, 1);",
		"a", "!b", "c", "!d", "f", "g", "!h", "k", "m", "!n")
}

func TestLaFunm(t *testing.T) {
	check(t, "expm", "a = expm(zeros(2)); b = expm([0 1; 0 0]); c = expm([1 0; 0 2]); d = expm(1); f = expm([0 1; -1 0]); g = expm(1i*pi); h = expm([]);",
		"isequal(a, eye(2))", "norm(b - [1 1; 0 1]) < 1e-14", "norm(c - diag([e e^2])) < 1e-13", "abs(d - e) < 1e-15",
		"norm(f - [cos(1) sin(1); -sin(1) cos(1)]) < 1e-14", "abs(g + 1) < 1e-14", "isempty(h)")
	check(t, "logm", "A = [1 2; 3 4]; L = logm(expm(A)); z = logm(eye(2)); s = logm(e); n = logm(-1);",
		"norm(L - A) < 1e-10", "isequal(z, zeros(2))", "abs(s - 1) < 1e-15", "abs(n - pi*1i) < 1e-14")
	check(t, "sqrtm", "a = sqrtm([4 0; 0 9]); A = [2 1; 1 3]; X = sqrtm(A); C = sqrtm([1 2; 3 4]); s = sqrtm(16);",
		"norm(a - [2 0; 0 3]) < 1e-14", "isreal(X)", "norm(X*X - A) < 1e-13", "iscomplex(C)", "norm(C*C - [1 2; 3 4]) < 1e-13", "s == 4")
	laErrTable(t, [][2]string{
		{"expm([1 2 3])", "expm: A must be a square matrix"},
		{"sqrtm([1 2 3])", "sqrtm: A must be a square matrix"},
		{"logm([1 2 3])", "logm: A must be a square matrix"},
	})
}
