package builtin_test

import (
	"context"
	"strings"
	"testing"
)

// arrCase is one table entry: src is run in a fresh interpreter, then
// every expression in checks must be true.
type arrCase struct {
	name   string
	src    string
	checks []string
}

func arrRun(t *testing.T, cases []arrCase) {
	t.Helper()
	for _, tc := range cases {
		check(t, tc.name, tc.src, tc.checks...)
	}
}

// arrErrCase expects src to fail with exactly the message want.
type arrErrCase struct {
	name, src, want string
}

func arrRunErrors(t *testing.T, cases []arrErrCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, _ := newInterp()
			err := in.EvalString(context.Background(), "test", tc.src)
			if err == nil {
				t.Fatalf("%s: expected error %q, got none", tc.src, tc.want)
			}
			if got := strings.TrimPrefix(err.Error(), "error: "); got != tc.want {
				t.Errorf("%s:\n got %q\nwant %q", tc.src, got, tc.want)
			}
		})
	}
}

// arrOutput runs src and returns what it printed.
func arrOutput(t *testing.T, src string) string {
	t.Helper()
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "test", src); err != nil {
		t.Fatalf("%s: unexpected error: %v", src, err)
	}
	return out.String()
}

func TestArrConstruct(t *testing.T) {
	arrRun(t, []arrCase{
		{"linspace", "a = linspace(0, 1, 5); b = linspace(0, 1); c = linspace(5, 5, 3); d = linspace(0, 1, 1); e = linspace(1, 10, 4); f = linspace([1; 2], [3; 6], 3); g = linspace(0, 1, 0);",
			[]string{"isequal(a, [0 0.25 0.5 0.75 1])", "isequal(size(b), [1 100])", "b(100) == 1", "isequal(c, [5 5 5])", "d == 1",
				"isequal(e, [1 4 7 10])", "isequal(f, [1 2 3; 2 4 6])", "isequal(size(g), [1 0])"}},
		{"linspace class", "a = linspace(single(0), 1, 3); b = linspace(0, 1i, 3);",
			[]string{"isa(a, 'single')", "isequal(b, [0, 0.5i, 1i])"}},
		{"logspace", "a = logspace(0, 2, 3); b = logspace(0, 1); c = logspace(0, pi, 3);",
			[]string{"isequal(a, [1 10 100])", "isequal(size(b), [1 50])", "c(3) > 3.14159 && c(3) < 3.1416 && c(1) == 1"}},
		{"repmat", "a = repmat([1 2], 2, 2); b = repmat('ab', 1, 3); c = repmat(7, 2, 3); d = repmat([1; 2], 1, 3); e = repmat([1 2; 3 4], 2); f = repmat({'x', 1}, 2, 1); g = repmat(int8(3), [1 2]); h = repmat([1 2], [2 1 2]); k = repmat(1:3, 0, 2); m = repmat(true, 2, 2); n = repmat('ab', 2, 1);",
			[]string{"isequal(a, [1 2 1 2; 1 2 1 2])", "ischar(b) && isequal(b, 'ababab')", "isequal(c, [7 7 7; 7 7 7])", "isequal(d, [1 1 1; 2 2 2])",
				"isequal(size(e), [4 4]) && isequal(e(3:4, 3:4), [1 2; 3 4])", "iscell(f) && isequal(size(f), [2 2]) && isequal(f{2, 1}, 'x') && f{2, 2} == 1",
				"isa(g, 'int8') && isequal(g, int8([3 3]))", "isequal(size(h), [2 2 2]) && h(2, 2, 2) == 2", "isequal(size(k), [0 6])",
				"islogical(m) && isequal(size(m), [2 2])", "isequal(n, ['ab'; 'ab'])"}},
		{"repmat struct", "s.a = 1; t = repmat(s, 1, 3);", []string{"isstruct(t) && isequal(size(t), [1 3]) && t(3).a == 1"}},
		{"meshgrid", "[X, Y] = meshgrid(1:3, 1:2); [A, B] = meshgrid(1:2); [P, Q, R] = meshgrid(1:2, 1:3, 1:4); Z = meshgrid(int8(1:2), 1:3);",
			[]string{"isequal(X, [1 2 3; 1 2 3])", "isequal(Y, [1 1 1; 2 2 2])", "isequal(A, [1 2; 1 2]) && isequal(B, [1 1; 2 2])",
				"isequal(size(P), [3 2 4]) && P(1, 2, 1) == 2 && Q(3, 1, 1) == 3 && R(1, 1, 4) == 4", "isa(Z, 'int8') && isequal(size(Z), [3 2])"}},
		{"ndgrid", "[P, Q] = ndgrid(1:2, 1:3); [A, B] = ndgrid(1:2); c = ndgrid(1:3); [U, V, W] = ndgrid(1:2, 1:3, 1:4);",
			[]string{"isequal(P, [1 1 1; 2 2 2])", "isequal(Q, [1 2 3; 1 2 3])", "isequal(A, [1 1; 2 2]) && isequal(B, [1 2; 1 2])", "isequal(c, [1; 2; 3])",
				"isequal(size(U), [2 3 4]) && W(2, 3, 4) == 4 && V(1, 3, 1) == 3"}},
		{"magic", "a = magic(3); b = magic(4); c = magic(6); d = magic(2); e = magic(1); f = magic(0); g = magic(5); h = magic(8);",
			[]string{"isequal(a, [8 1 6; 3 5 7; 4 9 2])", "isequal(b, [16 2 3 13; 5 11 10 8; 9 7 6 12; 4 14 15 1])",
				// UNVERIFIED: singly-even squares follow the classical LUX-style quadrant construction.
				"isequal(c, [35 1 6 26 19 24; 3 32 7 21 23 25; 31 9 2 22 27 20; 8 28 33 17 10 15; 30 5 34 12 14 16; 4 36 29 13 18 11])",
				"isequal(d, [4 3; 1 2])", "e == 1", "isempty(f)",
				"isequal(g, [17 24 1 8 15; 23 5 7 14 16; 4 6 13 20 22; 10 12 19 21 3; 11 18 25 2 9])",
				"isequal(h(1, :), [64 2 3 61 60 6 7 57])"}},
		{"hilb vander", "a = hilb(2); b = vander([1 2 3]); c = vander([2 3], 3);",
			[]string{"isequal(a, [1 1/2; 1/2 1/3])", "isequal(b, [1 1 1; 4 2 1; 9 3 1])", "isequal(c, [4 2 1; 9 3 1])"}},
		{"toeplitz pascal", "a = toeplitz([1 2 3]); b = toeplitz([1 2 3], [1 5 6]); c = pascal(4); d = pascal(3, 1); e = pascal(3, 2); f = toeplitz([1 2i]);",
			[]string{"isequal(a, [1 2 3; 2 1 2; 3 2 1])", "isequal(b, [1 5 6; 2 1 5; 3 2 1])", "isequal(c, [1 1 1 1; 1 2 3 4; 1 3 6 10; 1 4 10 20])",
				"isequal(d, [1 0 0; 1 -1 0; 1 -2 1])",
				// UNVERIFIED: pascal(n, 2) orientation and sign.
				"isequal(e, [1 1 1; -2 -1 0; 1 0 0])", "isequal(f, [1 2i; -2i 1])"}},
		{"diag", "a = diag([1 2 3]); b = diag([1 2], 1); c = diag([1 2], -1); d = diag([1 2; 3 4]); e = diag([1 2 3; 4 5 6; 7 8 9], -1); f = diag([1 2 3; 4 5 6], 1); g = diag([]); h = diag([1 2], 2, 3); k = diag(int8([1 2])); m = diag([1 2; 3 4], 5); n = diag(5, 1);",
			[]string{"isequal(a, [1 0 0; 0 2 0; 0 0 3])", "isequal(b, [0 1 0; 0 0 2; 0 0 0])", "isequal(c, [0 0 0; 1 0 0; 0 2 0])", "isequal(d, [1; 4])",
				"isequal(e, [4; 8])", "isequal(f, [2; 6])", "isequal(size(g), [0 0])", "isequal(h, [1 0 0; 0 2 0])", "isa(k, 'int8') && isequal(k, int8([1 0; 0 2]))",
				"isequal(size(m), [0 1])", "isequal(n, [0 5; 0 0])"}},
		{"blkdiag triu tril", "a = blkdiag([1 2], 3); b = triu([1 2 3; 4 5 6; 7 8 9]); c = tril([1 2 3; 4 5 6; 7 8 9]); d = triu([1 2 3; 4 5 6; 7 8 9], 1); e = tril([1 2 3; 4 5 6; 7 8 9], -1); f = triu(int8([1 2; 3 4])); g = tril([1 2 3; 4 5 6], 1); h = blkdiag([1; 2], [], [3 4]);",
			[]string{"isequal(a, [1 2 0; 0 0 3])", "isequal(b, [1 2 3; 0 5 6; 0 0 9])", "isequal(c, [1 0 0; 4 5 0; 7 8 9])", "isequal(d, [0 2 3; 0 0 6; 0 0 0])",
				"isequal(e, [0 0 0; 4 0 0; 7 8 0])", "isa(f, 'int8') && isequal(f, int8([1 2; 0 4]))", "isequal(g, [1 2 0; 4 5 6])", "isequal(h, [1 0 0; 2 0 0; 0 3 4])"}},
		{"resize pad vec", "a = resize([1 2; 3 4], 3, 3); b = resize([1 2; 3 4], 1, 1); c = postpad([1 2 3], 5); d = prepad([1 2 3], 5); e = postpad([1 2 3], 2); f = prepad([1 2 3], 2); g = postpad([1; 2], 3); h = postpad([1 2], 4, 9); k = postpad([1 2; 3 4], 3, 0, 2); m = vec([1 2; 3 4]); n = vec([1 2; 3 4], 2); p = postpad(1, 3); q = resize([1 2; 3 4], 3);",
			[]string{"isequal(a, [1 2 0; 3 4 0; 0 0 0])", "b == 1", "isequal(c, [1 2 3 0 0])", "isequal(d, [0 0 1 2 3])", "isequal(e, [1 2])", "isequal(f, [2 3])",
				"isequal(g, [1; 2; 0])", "isequal(h, [1 2 9 9])", "isequal(k, [1 2 0; 3 4 0])", "isequal(m, [1; 3; 2; 4])", "isequal(n, [1 3 2 4])",
				"isequal(p, [1; 0; 0])", "isequal(q, [1 2 0; 3 4 0; 0 0 0])"}},
		{"full issparse", "a = full([1 2]); b = issparse([1 2]);", []string{"isequal(a, [1 2])", "!b"}},
		{"accumarray", "a = accumarray([1; 2; 1; 3], [10; 20; 30; 40]); b = accumarray([1 1; 2 2; 1 1], [1 2 3]); c = accumarray([1; 2; 1], [5; 6; 7], [], @(v) numel(v)); d = accumarray([1; 2; 1], [5; 6; 7], [4 1], [], -1); e = accumarray([1; 2; 1], [5; 6; 7], [], @(v) {v}); f = accumarray([1; 3], 1); g = accumarray({[1; 2; 1], [1; 1; 2]}, [1; 2; 3]); h = accumarray([2; 2], int8([100; 100]));",
			[]string{"isequal(a, [40; 20; 40])", "isequal(b, [4 0; 0 2])", "isequal(c, [2; 1])", "isequal(d, [12; 6; -1; -1])",
				"iscell(e) && isequal(e{1}, [5; 7]) && isequal(e{2}, 6)", "isequal(f, [1; 0; 1])", "isequal(g, [1 3; 2 0])", "isa(h, 'int8') && isequal(h, int8([0; 127]))"}},
		{"histc", "[n, i] = histc([1 2 2 3 5], 1:5); m = histc([0.5 1.5 2.5 9]', [0 1 2 3]); k = histc([1 2; 2 3], 1:3);",
			[]string{"isequal(n, [1 2 1 0 1])", "isequal(i, [1 2 2 3 5])", "isequal(m, [1; 1; 1; 0])", "isequal(k, [1 0; 1 1; 0 1])"}},
	})
	arrRunErrors(t, []arrErrCase{
		{"sparse", "x = sparse(3);", "sparse: sparse matrices are not implemented"},
		{"repmat nargs", "x = repmat(1);", "Invalid call to repmat"},
		{"magic nargs", "x = magic();", "Invalid call to magic"},
	})
}
