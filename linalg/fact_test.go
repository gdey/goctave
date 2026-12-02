package linalg

import (
	"errors"
	"math"
	"math/rand"
	"sort"
	"testing"
)

func TestCholesky(t *testing.T) {
	r, err := Cholesky(FromRows([][]float64{{4, 2}, {2, 3}}))
	want := FromRows([][]float64{{2, 1}, {0, math.Sqrt2}})
	if err != nil || maxDiff(r, want) > 1e-15 {
		t.Fatalf("chol = %v, %v", r, err)
	}
	// Not positive definite: [1 2;2 1] fails at the 2nd minor; R = 1.
	r, err = Cholesky(FromRows([][]float64{{1, 2}, {2, 1}}))
	var npd ErrNotPosDef
	if !errors.As(err, &npd) || npd.Index != 2 || r.Rows != 1 || r.Cols != 1 || r.Data[0] != 1 {
		t.Errorf("non-PD: r=%v err=%v", r, err)
	}
	r, err = Cholesky(FromRows([][]float64{{-1}}))
	if !errors.As(err, &npd) || npd.Index != 1 || r.Rows != 0 {
		t.Errorf("negative 1x1: r=%v err=%v", r, err)
	}
	if _, err = Cholesky(magic4()); !errors.As(err, &npd) {
		t.Errorf("magic4 should not be PD: %v", err)
	}
	if _, err = Cholesky(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if r, err = Cholesky(New(0, 0)); err != nil || r.Rows != 0 {
		t.Errorf("chol([]) = %v, %v", r, err)
	}
	if r, err = Cholesky(hilbert(8)); err != nil || maxDiff(mustMul(t, r.T(), r), hilbert(8)) > 1e-15 {
		t.Errorf("chol(hilb(8)) failed: %v", err)
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		g := randMat(rng, n+2, n)
		a := mustMul(t, g.T(), g)
		r, err := Cholesky(a)
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		if !IsUpperTriangular(r) {
			t.Errorf("n=%d: R not upper triangular", n)
		}
		if d := maxDiff(mustMul(t, r.T(), r), a); d > tolFor(a, 10) {
			t.Errorf("n=%d: ||R'R-A|| = %g", n, d)
		}
	}
}

func TestQRKnown(t *testing.T) {
	// A = [3 0; 4 0; 0 5]: |R| = [5 0; 0 5].
	a := FromRows([][]float64{{3, 0}, {4, 0}, {0, 5}})
	q, r, err := QR(a, true)
	if err != nil {
		t.Fatal(err)
	}
	if !near(math.Abs(r.At(0, 0)), 5, 1e-14) || !near(math.Abs(r.At(1, 1)), 5, 1e-14) || !near(r.At(0, 1), 0, 1e-14) {
		t.Errorf("R = %v", r)
	}
	if q.Rows != 3 || q.Cols != 2 || maxDiff(mustMul(t, q, r), a) > 1e-14 {
		t.Errorf("Q*R != A")
	}
	// LAPACK sign convention: diag(R) is the negative of the column sign.
	if r.At(0, 0) != -5 {
		t.Errorf("R(1,1) = %g, want -5", r.At(0, 0))
	}
}

func TestQRRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	shapes := [][2]int{{0, 0}, {0, 3}, {3, 0}, {1, 4}, {4, 1}, {5, 9}, {9, 5}, {40, 23}, {23, 40}}
	for _, n := range testSizes {
		shapes = append(shapes, [2]int{n, n})
	}
	for _, sh := range shapes {
		m, n := sh[0], sh[1]
		a := randMat(rng, m, n)
		for _, econ := range []bool{false, true} {
			q, r, err := QR(a, econ)
			if err != nil {
				t.Fatal(err)
			}
			wantQ, wantR := m, m
			if econ {
				wantQ, wantR = min(m, n), min(m, n)
			}
			if q.Rows != m || q.Cols != wantQ || r.Rows != wantR || r.Cols != n {
				t.Fatalf("%v econ=%v: shapes Q %dx%d R %dx%d", sh, econ, q.Rows, q.Cols, r.Rows, r.Cols)
			}
			checkOrthonormal(t, "QR", q)
			if !IsUpperTriangular(r) {
				t.Errorf("%v: R not upper triangular", sh)
			}
			if d := maxDiff(mustMul(t, q, r), a); d > tolFor(a, 20) {
				t.Errorf("%v econ=%v: ||QR-A|| = %g", sh, econ, d)
			}
			q, r, perm, err := QRPivot(a, econ)
			if err != nil {
				t.Fatal(err)
			}
			checkOrthonormal(t, "QRPivot", q)
			ap := New(m, n)
			for j, p := range perm {
				copy(ap.col(j), a.col(p))
			}
			if d := maxDiff(mustMul(t, q, r), ap); d > tolFor(a, 20) {
				t.Errorf("%v econ=%v: ||QR-AP|| = %g", sh, econ, d)
			}
			for i := 1; i < min(r.Rows, n); i++ {
				if math.Abs(r.At(i, i)) > math.Abs(r.At(i-1, i-1))*(1+1e-12) {
					t.Errorf("%v: pivoted diag(R) not non-increasing at %d", sh, i)
				}
			}
			sorted := append([]int(nil), perm...)
			sort.Ints(sorted)
			for i, p := range sorted {
				if p != i {
					t.Fatalf("%v: perm %v is not a permutation", sh, perm)
				}
			}
		}
	}
	// Rank-deficient with pivoting: trailing diagonal of R vanishes.
	a := mustMul(t, randMat(rng, 8, 2), randMat(rng, 2, 6))
	_, r, _, _ := QRPivot(a, true)
	if math.Abs(r.At(2, 2)) > 1e-13*math.Abs(r.At(0, 0)) {
		t.Errorf("rank-2 matrix: R(3,3) = %g", r.At(2, 2))
	}
	f, _ := QRFactor(a, false)
	qtb, _ := f.QTMul(a)
	back, _ := f.QMul(qtb)
	if maxDiff(back, a) > 1e-13 {
		t.Errorf("Q*(Q'*A) != A")
	}
}

func TestSVDKnown(t *testing.T) {
	cases := []struct {
		name string
		a    *Mat
		want []float64
		tol  float64
	}{
		{"diag", FromRows([][]float64{{3, 0}, {0, 4}}), []float64{4, 3}, 1e-15},
		{"magic3", magic3(), []float64{15, 4 * math.Sqrt(3), 2 * math.Sqrt(3)}, 1e-13},
		{"magic4", magic4(), []float64{34, 8 * math.Sqrt(5), 2 * math.Sqrt(5), 0}, 1e-13},
		{"1x1", FromRows([][]float64{{-7}}), []float64{7}, 0},
		{"row", FromRows([][]float64{{3, 4}}), []float64{5}, 1e-15},
		{"col", FromRows([][]float64{{3}, {4}}), []float64{5}, 1e-15},
		{"zero", New(3, 2), []float64{0, 0}, 0},
		{"identity", Identity(4), []float64{1, 1, 1, 1}, 1e-15},
		{"empty", New(0, 3), []float64{}, 0},
		{"tiny", FromRows([][]float64{{3e-200, 0}, {0, 4e-200}}), []float64{4e-200, 3e-200}, 1e-214},
		{"huge", FromRows([][]float64{{3e200, 0}, {0, 4e200}}), []float64{4e200, 3e200}, 1e186},
	}
	for _, c := range cases {
		s, err := SingularValues(c.a)
		if err != nil || len(s) != len(c.want) {
			t.Errorf("%s: s=%v err=%v", c.name, s, err)
			continue
		}
		for i := range s {
			if !near(s[i], c.want[i], c.tol) {
				t.Errorf("%s: s=%v, want %v", c.name, s, c.want)
				break
			}
		}
	}
	if _, _, _, err := SVD(FromRows([][]float64{{1, math.NaN()}}), false); !errors.Is(err, ErrNonFinite) {
		t.Errorf("want ErrNonFinite, got %v", err)
	}
}

func diagMN(m, n int, s []float64) *Mat {
	d := New(m, n)
	for i, v := range s {
		d.Set(i, i, v)
	}
	return d
}

func TestSVDRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	shapes := [][2]int{{1, 6}, {6, 1}, {4, 9}, {9, 4}, {50, 20}, {20, 50}, {0, 0}, {3, 0}}
	for _, n := range testSizes {
		shapes = append(shapes, [2]int{n, n})
	}
	check := func(name string, a *Mat) {
		m, n := a.Rows, a.Cols
		k := min(m, n)
		for _, econ := range []bool{false, true} {
			u, s, v, err := SVD(a, econ)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			uc, vc := m, n
			if econ {
				uc, vc = k, k
			}
			if u.Rows != m || u.Cols != uc || v.Rows != n || v.Cols != vc || len(s) != k {
				t.Fatalf("%s econ=%v: shapes U %dx%d V %dx%d s %d", name, econ, u.Rows, u.Cols, v.Rows, v.Cols, len(s))
			}
			checkOrthonormal(t, name+" U", u)
			checkOrthonormal(t, name+" V", v)
			for i := range s {
				if s[i] < 0 || (i > 0 && s[i] > s[i-1]) {
					t.Errorf("%s: singular values not sorted/non-negative: %v", name, s)
					break
				}
			}
			rec := mustMul(t, u, diagMN(uc, vc, s), v.T())
			if d := maxDiff(rec, a); d > tolFor(a, 30) {
				t.Errorf("%s econ=%v: ||USV'-A|| = %g", name, econ, d)
			}
		}
	}
	for _, sh := range shapes {
		check("random", randMat(rng, sh[0], sh[1]))
	}
	// Rank deficient (exercises the orthonormal completion).
	check("rank2 tall", mustMul(t, randMat(rng, 9, 2), randMat(rng, 2, 5)))
	check("rank2 wide", mustMul(t, randMat(rng, 5, 2), randMat(rng, 2, 9)))
	check("zero", New(4, 3))
	check("zero col", FromRows([][]float64{{1, 0, 2}, {3, 0, 4}, {5, 0, 6}}))
	check("magic4", magic4())
	check("hilbert12", hilbert(12))
	check("ones", FromRows([][]float64{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}))
	// Known singular values: A = U*diag(s)*V' with graded s.
	for _, n := range []int{5, 20, 45} {
		qu, _, _ := QR(randMat(rng, n, n), false)
		qv, _, _ := QR(randMat(rng, n, n), false)
		want := make([]float64, n)
		for i := range want {
			want[i] = math.Pow(10, -8*float64(i)/float64(n))
		}
		s, _ := SingularValues(mustMul(t, qu, Diag(want), qv.T()))
		for i := range s {
			if math.Abs(s[i]-want[i]) > 100*float64(n)*Eps {
				t.Errorf("n=%d: s[%d] = %g, want %g", n, i, s[i], want[i])
			}
		}
	}
}

func TestRankPinvNullOrth(t *testing.T) {
	ranks := []struct {
		name string
		a    *Mat
		want int
	}{
		{"magic3", magic3(), 3}, {"magic4", magic4(), 3}, {"zero", New(3, 4), 0},
		{"identity", Identity(5), 5}, {"empty", New(0, 3), 0}, {"hilbert8", hilbert(8), 8},
		{"ones", FromRows([][]float64{{1, 1}, {1, 1}, {1, 1}}), 1},
		{"1x1 zero", New(1, 1), 0},
	}
	for _, c := range ranks {
		if r, err := Rank(c.a, -1); err != nil || r != c.want {
			t.Errorf("rank(%s) = %d (%v), want %d", c.name, r, err, c.want)
		}
	}
	if r, _ := Rank(Diag([]float64{1, 1e-3}), 1e-2); r != 1 {
		t.Errorf("rank with explicit tol = %d, want 1", r)
	}
	// pinv([1 2;2 4]) = [1 2;2 4]/25.
	p, err := Pinv(FromRows([][]float64{{1, 2}, {2, 4}}), -1)
	if err != nil || maxDiff(p, FromRows([][]float64{{0.04, 0.08}, {0.08, 0.16}})) > 1e-15 {
		t.Errorf("pinv = %v, %v", p, err)
	}
	if p, _ = Pinv(New(2, 3), -1); p.Rows != 3 || p.Cols != 2 || NormFro(p) != 0 {
		t.Errorf("pinv(zeros(2,3)) = %v", p)
	}
	if p, _ = Pinv(New(0, 3), -1); p.Rows != 3 || p.Cols != 0 {
		t.Errorf("pinv(zeros(0,3)) is %dx%d", p.Rows, p.Cols)
	}
	rng := rand.New(rand.NewSource(testSeed))
	mats := []*Mat{magic4(), randMat(rng, 7, 4), randMat(rng, 4, 7), randMat(rng, 30, 30),
		mustMul(t, randMat(rng, 10, 3), randMat(rng, 3, 8))}
	for i, a := range mats {
		p, _ := Pinv(a, -1)
		tol := 1e-11 * (1 + NormFro(a)) * (1 + NormFro(p)) * (1 + NormFro(p))
		ap, pa := mustMul(t, a, p), mustMul(t, p, a)
		if d := maxDiff(mustMul(t, ap, a), a); d > tol {
			t.Errorf("case %d: ||A*P*A-A|| = %g", i, d)
		}
		if d := maxDiff(mustMul(t, pa, p), p); d > tol {
			t.Errorf("case %d: ||P*A*P-P|| = %g", i, d)
		}
		if d := maxDiff(ap, ap.T()); d > tol {
			t.Errorf("case %d: A*P not symmetric (%g)", i, d)
		}
		if d := maxDiff(pa, pa.T()); d > tol {
			t.Errorf("case %d: P*A not symmetric (%g)", i, d)
		}
		z, _ := Null(a, -1)
		o, _ := Orth(a, -1)
		r, _ := Rank(a, -1)
		if z.Cols != a.Cols-r || o.Cols != r {
			t.Errorf("case %d: null %d cols, orth %d cols, rank %d", i, z.Cols, o.Cols, r)
		}
		checkOrthonormal(t, "null", z)
		checkOrthonormal(t, "orth", o)
		if d := NormFro(mustMul(t, a, z)); d > 1e-12*NormFro(a) {
			t.Errorf("case %d: ||A*null(A)|| = %g", i, d)
		}
		// orth(A)*orth(A)'*A = A
		if d := maxDiff(mustMul(t, o, o.T(), a), a); d > 1e-12*NormFro(a) {
			t.Errorf("case %d: range projection residual %g", i, d)
		}
	}
	// null(magic(4)) is spanned by [1 3 -3 -1]/sqrt(20).
	z, _ := Null(magic4(), -1)
	if z.Cols != 1 || !near(math.Abs(z.Data[0]), 1/math.Sqrt(20), 1e-13) || !near(z.Data[1]/z.Data[0], 3, 1e-12) {
		t.Errorf("null(magic(4)) = %v", z.Data)
	}
}

func TestNormsCond(t *testing.T) {
	m := magic3()
	n2, err := Norm2(m)
	if Norm1(m) != 15 || NormInf(m) != 15 || !near(NormFro(m), math.Sqrt(285), 1e-13) || err != nil || !near(n2, 15, 1e-13) {
		t.Errorf("norms of magic(3): %g %g %g %g", Norm1(m), NormInf(m), NormFro(m), n2)
	}
	a := FromRows([][]float64{{1, -2}, {3, 4}})
	n2, _ = Norm2(a)
	// sigma_max^2 is the larger root of x^2 - 30x + 100.
	if Norm1(a) != 6 || NormInf(a) != 7 || !near(n2, math.Sqrt(15+math.Sqrt(125)), 1e-14) {
		t.Errorf("norms of [1 -2;3 4]: %g %g %g", Norm1(a), NormInf(a), n2)
	}
	if n, _ := Norm2(New(0, 0)); n != 0 || Norm1(New(0, 3)) != 0 || NormFro(New(2, 0)) != 0 {
		t.Errorf("norm of empty should be 0")
	}
	if n, _ := Norm2(FromRows([][]float64{{1, math.NaN()}, {1, 1}})); !math.IsNaN(n) {
		t.Errorf("norm2 with NaN = %g", n)
	}
	x := []float64{3, -4, 0}
	inf := math.Inf(1)
	vec := []struct{ p, want float64 }{
		{1, 7}, {2, 5}, {inf, 4}, {-inf, 0}, {0, 2}, {3, math.Cbrt(91)}, {0.5, math.Pow(math.Sqrt(3)+2, 2)},
	}
	for _, c := range vec {
		if got := VecNorm(x, c.p); !near(got, c.want, 1e-13) {
			t.Errorf("VecNorm(x, %g) = %g, want %g", c.p, got, c.want)
		}
	}
	if got := VecNorm([]float64{2, -4}, -1); !near(got, 1/(0.5+0.25), 1e-14) {
		t.Errorf("VecNorm(-1) = %g", got)
	}
	if got := VecNorm([]float64{3e200, 4e200}, 2); !near(got, 5e200, 1e186) {
		t.Errorf("VecNorm overflow guard: %g", got)
	}
	if got := VecNorm([]float64{3e200, 4e200}, 3); !near(got, math.Cbrt(91)*1e200, 1e187) {
		t.Errorf("VecNorm(3) overflow guard: %g", got)
	}
	if VecNorm(nil, 2) != 0 || !math.IsNaN(VecNorm([]float64{1, math.NaN()}, inf)) {
		t.Errorf("VecNorm edge cases wrong")
	}
	conds := []struct {
		name      string
		a         *Mat
		want, rel float64
	}{
		{"identity", Identity(3), 1, 1e-15},
		{"diag", Diag([]float64{10, 2, 5}), 5, 1e-15},
		{"magic3", magic3(), 15 / (2 * math.Sqrt(3)), 1e-13},
		{"hilbert5", hilbert(5), 4.766072502425e5, 1e-8},
		{"hilbert10", hilbert(10), 1.6025e13, 2e-2},
	}
	for _, c := range conds {
		got, err := Cond(c.a)
		if err != nil || math.Abs(got-c.want) > c.rel*c.want {
			t.Errorf("cond(%s) = %.12g (%v), want %.12g", c.name, got, err, c.want)
		}
	}
	if c, _ := Cond(New(2, 2)); !math.IsInf(c, 1) {
		t.Errorf("cond(zeros) = %g", c)
	}
	if c, _ := Cond(magic4()); c < 1e15 {
		t.Errorf("cond(magic(4)) = %g, want > 1e15", c)
	}
	if c, _ := Cond(New(0, 0)); c != 0 {
		t.Errorf("cond([]) = %g", c)
	}
	// cond1([1 2;3 4]) = 6 * 3.5 = 21; cond1(hilb(5)) = 943656.
	if c, _ := Cond1(FromRows([][]float64{{1, 2}, {3, 4}})); !near(c, 21, 1e-13) {
		t.Errorf("cond1 = %g", c)
	}
	if c, _ := Cond1(hilbert(5)); math.Abs(c-943656) > 1e-3 {
		t.Errorf("cond1(hilb(5)) = %.10g", c)
	}
	if c, _ := Cond1(New(2, 2)); !math.IsInf(c, 1) {
		t.Errorf("cond1(zeros) = %g", c)
	}
}

func TestKronTracePredicates(t *testing.T) {
	a := FromRows([][]float64{{1, 2}, {3, 4}})
	b := FromRows([][]float64{{0, 5}, {6, 7}})
	want := FromRows([][]float64{{0, 5, 0, 10}, {6, 7, 12, 14}, {0, 15, 0, 20}, {18, 21, 24, 28}})
	k, err := Kron(a, b)
	if err != nil || maxDiff(k, want) != 0 {
		t.Errorf("kron = %v, %v", k, err)
	}
	k, _ = Kron(FromRows([][]float64{{1, 2, 3}}), FromRows([][]float64{{1}, {10}}))
	if maxDiff(k, FromRows([][]float64{{1, 2, 3}, {10, 20, 30}})) != 0 {
		t.Errorf("kron row x col = %v", k)
	}
	if k, _ = Kron(a, New(0, 3)); k.Rows != 0 || k.Cols != 6 {
		t.Errorf("kron with empty is %dx%d", k.Rows, k.Cols)
	}
	if tr, err := Trace(magic4()); err != nil || tr != 34 {
		t.Errorf("trace = %g, %v", tr, err)
	}
	if tr, _ := Trace(New(0, 0)); tr != 0 {
		t.Errorf("trace([]) = %g", tr)
	}
	if _, err := Trace(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	up := FromRows([][]float64{{1, 2, 3}, {0, 4, 5}, {0, 0, 6}})
	tri := FromRows([][]float64{{1, 2, 0}, {3, 4, 5}, {0, 6, 7}})
	sym := FromRows([][]float64{{1, 2}, {2, 5}})
	checks := []struct {
		name      string
		got, want bool
	}{
		{"upper(up)", IsUpperTriangular(up), true}, {"lower(up)", IsLowerTriangular(up), false},
		{"lower(up')", IsLowerTriangular(up.T()), true}, {"diag(up)", IsDiagonal(up), false},
		{"diag(I)", IsDiagonal(Identity(3)), true}, {"upper(I)", IsUpperTriangular(Identity(3)), true},
		{"banded(tri,1,1)", IsBanded(tri, 1, 1), true}, {"banded(tri,0,1)", IsBanded(tri, 0, 1), false},
		{"banded(up,0,2)", IsBanded(up, 0, 2), true}, {"sym", IsSymmetric(sym, 0), true},
		{"sym(magic)", IsSymmetric(magic3(), 0), false}, {"sym(rect)", IsSymmetric(New(2, 3), 0), false},
		{"sym tol", IsSymmetric(FromRows([][]float64{{1, 2}, {2 + 1e-12, 5}}), 1e-10), true},
		{"sym exact", IsSymmetric(FromRows([][]float64{{1, 2}, {2 + 1e-12, 5}}), 0), false},
		{"upper(rect)", IsUpperTriangular(FromRows([][]float64{{1, 2, 3}, {0, 4, 5}})), true},
		{"diag(empty)", IsDiagonal(New(0, 0)), true},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if l, u := Bandwidth(tri); l != 1 || u != 1 {
		t.Errorf("bandwidth = %d,%d", l, u)
	}
}

func TestBadShapes(t *testing.T) {
	bad := &Mat{Rows: 2, Cols: 2, Data: []float64{1, 2, 3}}
	if _, err := Mul(bad, bad); !errors.Is(err, ErrBadShape) {
		t.Errorf("Mul: %v", err)
	}
	if _, err := Det(nil); !errors.Is(err, ErrBadShape) {
		t.Errorf("Det(nil): %v", err)
	}
	if _, _, _, err := SVD(bad, false); !errors.Is(err, ErrBadShape) {
		t.Errorf("SVD: %v", err)
	}
	if _, _, err := Eig(bad); !errors.Is(err, ErrBadShape) {
		t.Errorf("Eig: %v", err)
	}
	if _, _, err := LeftDivide(bad, bad); !errors.Is(err, ErrBadShape) {
		t.Errorf("LeftDivide: %v", err)
	}
	if _, err := NewFromData(2, 2, []float64{1}); !errors.Is(err, ErrBadShape) {
		t.Errorf("NewFromData: %v", err)
	}
	if m := New(-1, 3); m.Rows != 0 || len(m.Data) != 0 {
		t.Errorf("New(-1,3) = %v", m)
	}
	m := Identity(2)
	m.Set(5, 5, 1) // ignored
	if !math.IsNaN(m.At(2, 0)) || m.At(1, 1) != 1 {
		t.Errorf("At out of range")
	}
	if r := FromRows([][]float64{{1, 2, 3}, {4}}); r.Rows != 2 || r.Cols != 3 || r.At(1, 0) != 4 || r.At(1, 2) != 0 {
		t.Errorf("FromRows ragged = %v", r)
	}
}
