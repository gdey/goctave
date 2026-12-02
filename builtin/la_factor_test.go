package builtin_test

import (
	"context"
	"strings"
	"testing"
)

// laErrOf runs src, which must fail, and returns the error message.
func laErrOf(t *testing.T, src string) string {
	t.Helper()
	in, _ := newInterp()
	err := in.EvalString(context.Background(), "test", src)
	if err == nil {
		t.Errorf("%q: expected an error", src)
		return ""
	}
	return strings.TrimPrefix(err.Error(), "error: ")
}

// laPrint runs src and returns everything it printed.
func laPrint(t *testing.T, src string) string {
	t.Helper()
	in, out := newInterp()
	in.SetStderr(out)
	if err := in.EvalString(context.Background(), "test", src); err != nil {
		t.Errorf("%q: unexpected error: %v", src, err)
	}
	return out.String()
}

// laErrTable checks a table of failing snippets against their messages.
func laErrTable(t *testing.T, cases [][2]string) {
	t.Helper()
	for _, c := range cases {
		if got := laErrOf(t, c[0]); got != c[1] {
			t.Errorf("%s\n  got  %q\n  want %q", c[0], got, c[1])
		}
	}
}

func TestLaLU(t *testing.T) {
	const a = "A = [4 3 2; 6 3 1; 2 5 7]; "
	check(t, "three outputs", a+"[L, U, P] = lu(A);",
		"norm(P*A - L*U) < 1e-12", "isequal(tril(L), L)", "isequal(triu(U), U)", "isequal(diag(L)', [1 1 1])",
		"isequal(P, [0 1 0; 0 0 1; 1 0 0])")
	check(t, "two outputs", a+"[L, U] = lu(A);", "norm(A - L*U) < 1e-12", "isequal(triu(U), U)")
	check(t, "one output", a+"Y = lu(A); [L, U, P] = lu(A);", "norm(Y - (L + U - eye(3))) < 1e-14")
	check(t, "vector", a+"[L, U, p] = lu(A, 'vector');", "isequal(p, [2 3 1])", "norm(A(p, :) - L*U) < 1e-12")
	check(t, "rectangular", "A = [1 2; 3 4; 5 6]; [L, U, P] = lu(A); B = A'; [L2, U2, P2] = lu(B);",
		"isequal(size(L), [3 2])", "isequal(size(U), [2 2])", "norm(P*A - L*U) < 1e-12",
		"isequal(size(L2), [2 2])", "isequal(size(U2), [2 3])", "norm(P2*B - L2*U2) < 1e-12")
	check(t, "complex", "A = [1+2i 2; 3 4-1i]; [L, U, P] = lu(A);", "norm(P*A - L*U) < 1e-12", "iscomplex(U)")
	check(t, "single and empty", "[L, U] = lu(single([4 3; 6 3])); E = lu([]);", "isa(L, 'single')", "isa(U, 'single')", "isempty(E)")
	laErrTable(t, [][2]string{
		{"lu()", "Invalid call to lu"},
		{"lu(int8([1 2; 3 4]))", "lu: wrong type argument 'int8 matrix'"},
		{"lu({1})", "lu: wrong type argument 'cell'"},
	})
}

func TestLaQR(t *testing.T) {
	const a = "A = [4 3 2; 6 3 1; 2 5 7]; "
	check(t, "two outputs", a+"[Q, R] = qr(A);",
		"norm(Q*R - A) < 1e-12", "norm(Q'*Q - eye(3)) < 1e-12", "isequal(triu(R), R)",
		"R(1, 1) < 0") // LAPACK sign convention: the first Householder reflection flips a positive column
	check(t, "R only", a+"R = qr(A); [Q, R2] = qr(A);", "isequal(R, R2)")
	check(t, "pivoted", a+"[Q, R, P] = qr(A);",
		"norm(Q*R - A*P) < 1e-12", "abs(R(1,1)) >= abs(R(2,2))", "abs(R(2,2)) >= abs(R(3,3))", "isequal(sum(P), [1 1 1])")
	check(t, "economy", "A = [1 2; 3 4; 5 6]; [Q, R] = qr(A, 0); [Q2, R2] = qr(A, 'econ'); [Q3, R3] = qr(A);",
		"isequal(size(Q), [3 2])", "isequal(size(R), [2 2])", "norm(Q*R - A) < 1e-12", "isequal(Q, Q2)",
		"isequal(size(Q3), [3 3])", "isequal(size(R3), [3 2])", "norm(Q3*R3 - A) < 1e-12")
	check(t, "economy pivot vector", "A = [1 2; 3 4; 5 6]; [Q, R, p] = qr(A, 0);",
		"isequal(sort(p), [1 2])", "norm(Q*R - A(:, p)) < 1e-12")
	check(t, "complex", "A = [1+1i 2; 3 4i]; [Q, R] = qr(A);", "norm(Q*R - A) < 1e-12", "norm(Q'*Q - eye(2)) < 1e-12")
	check(t, "wide", "A = [1 2 3; 4 5 6]; [Q, R] = qr(A);", "isequal(size(Q), [2 2])", "isequal(size(R), [2 3])", "norm(Q*R - A) < 1e-12")
}

func TestLaChol(t *testing.T) {
	check(t, "upper", "S = [4 2; 2 3]; R = chol(S);", "norm(R'*R - S) < 1e-14", "R(2, 1) == 0", "R(1, 1) == 2", "R(1, 2) == 1",
		"abs(R(2, 2) - sqrt(2)) < 1e-15")
	check(t, "lower", "S = [4 2; 2 3]; L = chol(S, 'lower'); U = chol(S, 'upper');", "norm(L*L' - S) < 1e-14", "L(1, 2) == 0", "isequal(U, L')")
	check(t, "p output", "[R, p] = chol([4 2; 2 3]); [R2, p2] = chol([1 2; 2 1]); [R3, p3] = chol([-1 0; 0 1]);",
		"p == 0", "p2 == 2", "isequal(R2, 1)", "p3 == 1", "isempty(R3)")
	check(t, "scalar and empty", "a = chol(9); b = chol([]);", "a == 3", "isempty(b)")
	laErrTable(t, [][2]string{
		{"chol([1 2; 2 1])", "chol: input matrix must be positive definite"},
		{"chol(-1)", "chol: input matrix must be positive definite"},
		{"chol([1 2 3; 4 5 6])", "chol: A must be a square matrix"},
		{"chol([2 1i; -1i 2])", "chol: complex input is not implemented yet"},
	})
}

func TestLaSVD(t *testing.T) {
	check(t, "values", "s = svd([3 0; 0 4]); s2 = svd([1 2; 3 4; 5 6]);",
		"isequal(s, [4; 3])", "isequal(size(s2), [2 1])", "s2(1) > s2(2)", "abs(s2(1) - 9.525518091565107) < 1e-12")
	check(t, "full", "A = [1 2; 3 4; 5 6]; [U, S, V] = svd(A);",
		"isequal(size(U), [3 3])", "isequal(size(S), [3 2])", "isequal(size(V), [2 2])", "norm(U*S*V' - A) < 1e-12",
		"norm(U'*U - eye(3)) < 1e-12", "S(1, 1) >= S(2, 2)", "S(2, 2) > 0", "S(3, 1) == 0")
	check(t, "economy", "A = [1 2; 3 4; 5 6]; [U, S, V] = svd(A, 'econ'); [U0, S0, V0] = svd(A, 0);",
		"isequal(size(U), [3 2])", "isequal(size(S), [2 2])", "norm(U*S*V' - A) < 1e-12", "isequal(size(U0), [3 2])")
	check(t, "single", "s = svd(single([3 0; 0 4]));", "isa(s, 'single')", "isequal(s, single([4; 3]))")
	check(t, "empty", "s = svd([]);", "isempty(s)")
	laErrTable(t, [][2]string{
		{"svd([1 2i; 3 4])", "svd: complex input is not implemented yet"},
		{"svd([1 NaN; 3 4])", "svd: cannot take SVD of matrix containing Inf or NaN values"},
	})
}

func TestLaEig(t *testing.T) {
	check(t, "symmetric ascending", "e = eig([2 1; 1 2]); e3 = eig([2 -1 0; -1 2 -1; 0 -1 2]);",
		"isequal(size(e), [2 1])", "norm(e - [1; 3]) < 1e-14", "isreal(e3)", "e3(1) < e3(2) && e3(2) < e3(3)",
		"abs(e3(1) - (2 - sqrt(2))) < 1e-13")
	check(t, "vectors", "T = [2 -1 0; -1 2 -1; 0 -1 2]; [V, D] = eig(T);",
		"norm(T*V - V*D) < 1e-12", "norm(V'*V - eye(3)) < 1e-12", "isequal(D, diag(diag(D)))", "D(1, 1) < D(3, 3)")
	check(t, "nonsymmetric", "A = [4 1; 2 3]; e = sort(eig(A)); [V, D] = eig(A);",
		"norm(e - [2; 5]) < 1e-12", "norm(A*V - V*D) < 1e-12", "abs(norm(V(:, 1)) - 1) < 1e-12")
	check(t, "complex pair", "e = eig([0 1; -1 0]); [V, D] = eig([0 1; -1 0]);",
		"iscomplex(e)", "norm(sort(imag(e)) - [-1; 1]) < 1e-14", "norm(real(e)) < 1e-14", "norm([0 1; -1 0]*V - V*D) < 1e-12")
	check(t, "complex input", "A = [2 1i; -1i 2]; e = eig(A); [V, D] = eig(A);",
		"isreal(e)", "norm(e - [1; 3]) < 1e-12", "norm(A*V - V*D) < 1e-12")
	check(t, "options", "[V, d] = eig([2 0; 0 3], 'vector'); D = eig([2 0; 0 3], 'matrix');",
		"isequal(d, [2; 3])", "isequal(D, [2 0; 0 3])")
	check(t, "scalar and empty", "a = eig(5); b = eig([]);", "a == 5", "isempty(b)")
	// UNVERIFIED: generalized problems are solved through chol(B) for a
	// symmetric-definite pair and through B\A otherwise; Octave uses
	// LAPACK's generalized drivers, whose eigenvalue order and vector
	// scaling may differ.
	check(t, "generalized", "A = [2 1; 1 2]; B = [2 0; 0 1]; e = eig(A, B); [V, D] = eig(A, B); g = sort(eig([1 2; 3 4], [1 1; 0 1]));",
		"isequal(size(e), [2 1])", "e(1) < e(2)", "norm(A*V - B*V*D) < 1e-12", "norm(V'*B*V - eye(2)) < 1e-12",
		"abs(prod(g) - det([1 2; 3 4])) < 1e-10")
	laErrTable(t, [][2]string{
		{"eig([1 2 3; 4 5 6])", "eig: argument must be a square matrix"},
		{"eig(int32([1 2; 3 4]))", "eig: wrong type argument 'int32 matrix'"},
		{"eig([1 NaN; 2 3])", "eig: matrix contains Inf or NaN values, cannot compute"},
	})
}

func TestLaHessSchurBalance(t *testing.T) {
	check(t, "hess", "A = [1 2 3; 4 5 6; 7 8 10]; [P, H] = hess(A); H1 = hess(A);",
		"norm(P*H*P' - A) < 1e-12", "norm(P'*P - eye(3)) < 1e-12", "H(3, 1) == 0", "isequal(H, H1)")
	check(t, "schur", "A = [1 2; 3 4]; [U, S] = schur(A); S1 = schur(A);",
		"norm(U*S*U' - A) < 1e-12", "norm(U'*U - eye(2)) < 1e-12", "S(2, 1) == 0", "isequal(S, S1)",
		"abs(S(1, 1) + S(2, 2) - 5) < 1e-12")
	check(t, "schur complex", "A = [0 1; -1 0]; S = schur(A); [U, T] = schur(A, 'complex');",
		"isreal(S)", "iscomplex(T)", "abs(T(2, 1)) < 1e-14", "norm(U*T*U' - A) < 1e-12")
	check(t, "balance", "A = [1 1e4; 1e-4 1]; [DD, AA] = balance(A); B = balance(A);",
		"norm(DD \\ A * DD - AA) < 1e-12", "isequal(AA, B)", "isequal(DD, diag(diag(DD)))")
	laErrTable(t, [][2]string{
		{"hess([1 2 3])", "hess: argument must be a square matrix"},
		{"schur([1 2 3])", "schur: argument must be a square matrix"},
	})
}
