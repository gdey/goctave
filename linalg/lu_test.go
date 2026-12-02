package linalg

import (
	"errors"
	"math"
	"math/rand"
	"testing"
)

func TestMul(t *testing.T) {
	a := FromRows([][]float64{{1, 2}, {3, 4}, {5, 6}})
	b := FromRows([][]float64{{7, 8, 9}, {10, 11, 12}})
	want := FromRows([][]float64{{27, 30, 33}, {61, 68, 75}, {95, 106, 117}})
	got, err := Mul(a, b)
	if err != nil || maxDiff(got, want) != 0 {
		t.Fatalf("Mul = %v, %v", got, err)
	}
	if _, err := Mul(a, a); !errors.As(err, &ErrDimMismatch{}) {
		t.Errorf("want ErrDimMismatch, got %v", err)
	}
	y, err := MulVec(a, []float64{1, -1})
	if err != nil || y[0] != -1 || y[1] != -1 || y[2] != -1 {
		t.Errorf("MulVec = %v, %v", y, err)
	}
	// 0*Inf must give NaN, as in IEEE arithmetic.
	z, _ := Mul(FromRows([][]float64{{0}}), FromRows([][]float64{{math.Inf(1)}}))
	if !math.IsNaN(z.Data[0]) {
		t.Errorf("0*Inf = %v, want NaN", z.Data[0])
	}
	e, err := Mul(New(3, 0), New(0, 2))
	if err != nil || e.Rows != 3 || e.Cols != 2 || NormFro(e) != 0 {
		t.Errorf("empty product wrong: %v %v", e, err)
	}
}

func TestLUKnown(t *testing.T) {
	a := FromRows([][]float64{{1, 2}, {3, 4}})
	l, u, p, perm, err := LU(a)
	if err != nil {
		t.Fatal(err)
	}
	wantL := FromRows([][]float64{{1, 0}, {1.0 / 3, 1}})
	wantU := FromRows([][]float64{{3, 4}, {0, 2.0 / 3}})
	wantP := FromRows([][]float64{{0, 1}, {1, 0}})
	if maxDiff(l, wantL) > 1e-15 || maxDiff(u, wantU) > 1e-15 || maxDiff(p, wantP) != 0 {
		t.Errorf("LU wrong: L=%v U=%v P=%v", l, u, p)
	}
	if perm[0] != 1 || perm[1] != 0 {
		t.Errorf("perm = %v", perm)
	}
}

func TestLUResidual(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	shapes := [][2]int{{0, 0}, {0, 3}, {3, 0}, {1, 1}, {1, 5}, {5, 1}, {3, 7}, {7, 3}, {20, 31}, {45, 17}}
	for _, n := range testSizes {
		shapes = append(shapes, [2]int{n, n})
	}
	for _, sh := range shapes {
		a := randMat(rng, sh[0], sh[1])
		l, u, p, _, err := LU(a)
		if err != nil {
			t.Fatal(err)
		}
		k := min(sh[0], sh[1])
		if l.Rows != sh[0] || l.Cols != k || u.Rows != k || u.Cols != sh[1] || p.Rows != sh[0] {
			t.Fatalf("%v: bad factor shapes", sh)
		}
		if d := maxDiff(mustMul(t, p, a), mustMul(t, l, u)); d > tolFor(a, 20) {
			t.Errorf("%v: ||PA-LU|| = %g", sh, d)
		}
		if !IsUpperTriangular(u) {
			t.Errorf("%v: U not upper triangular", sh)
		}
		for j := 0; j < l.Cols; j++ {
			for i := 0; i < l.Rows; i++ {
				v := l.At(i, j)
				if (i < j && v != 0) || (i == j && v != 1) || math.Abs(v) > 1 {
					t.Fatalf("%v: L(%d,%d) = %g violates unit-lower / pivoting bound", sh, i, j, v)
				}
			}
		}
	}
}

func TestSolve(t *testing.T) {
	x, rc, sing, err := Solve(FromRows([][]float64{{2, 1}, {1, 3}}), FromRows([][]float64{{3}, {5}}))
	if err != nil || sing || !near(x.Data[0], 0.8, 1e-15) || !near(x.Data[1], 1.4, 1e-15) {
		t.Fatalf("Solve = %v rc=%g sing=%v err=%v", x, rc, sing, err)
	}
	// rcond of [2 1;1 3]: norm1 = 4, inv = [3 -1;-1 2]/5 with norm1 0.8.
	if !near(rc, 1/3.2, 1e-14) {
		t.Errorf("rcond = %g, want 0.3125", rc)
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		a := randMat(rng, n, n)
		b := randMat(rng, n, 3)
		x, rc, sing, err := Solve(a, b)
		if err != nil || sing {
			t.Fatalf("n=%d: err=%v singular=%v", n, err, sing)
		}
		r, _ := Sub(mustMul(t, a, x), b)
		if d := NormFro(r); d > 100*float64(n)*Eps*(NormFro(a)*NormFro(x)+NormFro(b)) {
			t.Errorf("n=%d: ||Ax-b|| = %g", n, d)
		}
		inv, rc2, _ := Inv(a)
		exact := 1 / (Norm1(a) * Norm1(inv))
		if rc < exact*0.999999 || rc > 10*exact || rc != rc2 {
			t.Errorf("n=%d: rcond estimate %g vs exact %g", n, rc, exact)
		}
	}
	if _, _, _, err := Solve(New(2, 3), New(2, 1)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if _, _, _, err := Solve(New(2, 2), New(3, 1)); !errors.As(err, &ErrDimMismatch{}) {
		t.Errorf("want ErrDimMismatch, got %v", err)
	}
}

func TestSingularDetection(t *testing.T) {
	cases := []struct {
		name string
		a    *Mat
		sing bool
	}{
		{"magic4", magic4(), true},
		{"hilbert5", hilbert(5), false},
		{"hilbert13", hilbert(13), true},
		{"identity", Identity(4), false},
		{"zero", New(3, 3), true},
		{"rank1", FromRows([][]float64{{1, 2}, {2, 4}}), true},
		{"nan", FromRows([][]float64{{1, math.NaN()}, {2, 4}}), true},
	}
	for _, c := range cases {
		_, rc, sing, err := Solve(c.a, New(c.a.Rows, 1))
		if err != nil || sing != c.sing {
			t.Errorf("%s: singular=%v (rcond %g), want %v", c.name, sing, rc, c.sing)
		}
	}
	// cond1(hilb(5)) = 943656, so rcond = 1.0597e-06.
	_, rc, _, _ := Solve(hilbert(5), New(5, 1))
	if math.Abs(rc*943656-1) > 1e-3 {
		t.Errorf("rcond(hilb(5)) = %g", rc)
	}
}

func TestDet(t *testing.T) {
	cases := []struct {
		name string
		a    *Mat
		want float64
		tol  float64
	}{
		{"empty", New(0, 0), 1, 0},
		{"1x1", FromRows([][]float64{{-3}}), -3, 0},
		{"2x2", FromRows([][]float64{{1, 2}, {3, 4}}), -2, 1e-15},
		{"magic3", magic3(), -360, 1e-12},
		{"magic4", magic4(), 0, 1e-10},
		{"identity", Identity(5), 1, 0},
		{"diag", Diag([]float64{2, 3, 4}), 24, 0},
		{"triangular", FromRows([][]float64{{2, 5, 1}, {0, 3, 7}, {0, 0, -1}}), -6, 1e-14},
		{"swap", FromRows([][]float64{{0, 1}, {1, 0}}), -1, 0},
	}
	for _, c := range cases {
		got, err := Det(c.a)
		if err != nil || !near(got, c.want, c.tol) {
			t.Errorf("%s: det = %g (err %v), want %g", c.name, got, err, c.want)
		}
	}
	if _, err := Det(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	// det(A*B) = det(A)*det(B)
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range []int{2, 5, 9} {
		a, b := randMat(rng, n, n), randMat(rng, n, n)
		da, _ := Det(a)
		db, _ := Det(b)
		dab, _ := Det(mustMul(t, a, b))
		if math.Abs(dab-da*db) > 1e-10*math.Abs(da*db) {
			t.Errorf("n=%d: det(AB)=%g, det(A)det(B)=%g", n, dab, da*db)
		}
	}
}

func TestInv(t *testing.T) {
	inv, rc, err := Inv(FromRows([][]float64{{4, 7}, {2, 6}}))
	want := FromRows([][]float64{{0.6, -0.7}, {-0.2, 0.4}})
	if err != nil || maxDiff(inv, want) > 1e-15 || rc <= 0 {
		t.Fatalf("Inv = %v rc=%g err=%v", inv, rc, err)
	}
	// UNVERIFIED: Octave prints a warning and returns an all-Inf matrix for
	// an exactly singular matrix.
	inv, rc, err = Inv(FromRows([][]float64{{1, 2}, {2, 4}}))
	if err != nil || rc != 0 {
		t.Fatalf("singular Inv: rc=%g err=%v", rc, err)
	}
	for _, v := range inv.Data {
		if !math.IsInf(v, 1) {
			t.Fatalf("singular Inv = %v, want all Inf", inv)
		}
	}
	inv, rc, err = Inv(New(0, 0))
	if err != nil || inv.Rows != 0 || inv.Cols != 0 || !math.IsInf(rc, 1) {
		t.Errorf("inv([]) = %v rc=%g err=%v", inv, rc, err)
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		a := randMat(rng, n, n)
		inv, rc, _ := Inv(a)
		if d := maxDiff(mustMul(t, a, inv), Identity(n)); d > 50*float64(n)*Eps/rc {
			t.Errorf("n=%d: ||A*inv(A)-I|| = %g (rcond %g)", n, d, rc)
		}
	}
	// Ill-conditioned but invertible: Hilbert(6); inverse has integer entries.
	inv, rc, _ = Inv(hilbert(6))
	if !near(inv.At(0, 0), 36, 1e-6) || !near(inv.At(5, 5), 698544, 1e-1) || rc > 1e-6 || rc < 1e-9 {
		t.Errorf("inv(hilb(6)): (1,1)=%g (6,6)=%g rcond=%g", inv.At(0, 0), inv.At(5, 5), rc)
	}
}

func TestTriangularSubst(t *testing.T) {
	u := FromRows([][]float64{{2, 1, 1}, {0, 3, 2}, {0, 0, 4}})
	b := FromRows([][]float64{{7}, {13}, {12}})
	x, err := BackSubst(u, b)
	if err != nil || maxDiff(x, FromRows([][]float64{{5.0 / 6}, {7.0 / 3}, {3}})) > 1e-15 {
		t.Errorf("BackSubst = %v, %v", x, err)
	}
	x, err = ForwardSubst(u.T(), FromRows([][]float64{{2}, {4}, {9}}))
	if err != nil || maxDiff(x, FromRows([][]float64{{1}, {1}, {1.5}})) > 1e-15 {
		t.Errorf("ForwardSubst = %v, %v", x, err)
	}
	if _, err := BackSubst(New(2, 3), b); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
}

func TestLeftDivide(t *testing.T) {
	// Upper triangular -> substitution.
	u := FromRows([][]float64{{2, 1}, {0, 4}})
	x, info, err := LeftDivide(u, FromRows([][]float64{{4}, {8}}))
	if err != nil || info.Singular || info.LeastSquares || maxDiff(x, FromRows([][]float64{{1}, {2}})) > 1e-15 {
		t.Errorf("triangular: %v %+v %v", x, info, err)
	}
	if !near(info.RCond, 0.4, 1e-14) { // norm1 = 5; inv = [0.5 -0.125; 0 0.25], norm1 0.5
		t.Errorf("triangular rcond = %g", info.RCond)
	}
	// Lower triangular.
	x, info, err = LeftDivide(u.T(), FromRows([][]float64{{2}, {9}}))
	if err != nil || info.Singular || maxDiff(x, FromRows([][]float64{{1}, {2}})) > 1e-15 {
		t.Errorf("lower triangular: %v %+v %v", x, info, err)
	}
	// General square.
	x, info, err = LeftDivide(magic3(), FromRows([][]float64{{15}, {15}, {15}}))
	if err != nil || info.Singular || maxDiff(x, FromRows([][]float64{{1}, {1}, {1}})) > 1e-14 {
		t.Errorf("magic3: %v %+v %v", x, info, err)
	}
	// Singular square: warning flag + minimum-norm solution.
	// UNVERIFIED: Octave's [1 2;2 4]\[1;2] warns and gives [0.2; 0.4].
	x, info, err = LeftDivide(FromRows([][]float64{{1, 2}, {2, 4}}), FromRows([][]float64{{1}, {2}}))
	if err != nil || !info.Singular || !info.LeastSquares || info.Rank != 1 ||
		maxDiff(x, FromRows([][]float64{{0.2}, {0.4}})) > 1e-14 {
		t.Errorf("singular: %v %+v %v", x, info, err)
	}
	// magic(4) is singular; magic(4)\ones gives the min-norm solution, all 1/34.
	x, info, _ = LeftDivide(magic4(), FromRows([][]float64{{1}, {1}, {1}, {1}}))
	if !info.Singular || info.Rank != 3 {
		t.Errorf("magic4 info = %+v", info)
	}
	for _, v := range x.Data {
		if !near(v, 1.0/34, 1e-14) {
			t.Errorf("magic4\\ones = %v", x.Data)
			break
		}
	}
	// Overdetermined: fit y = 1 + 2x exactly.
	a := FromRows([][]float64{{1, 0}, {1, 1}, {1, 2}, {1, 3}})
	x, info, err = LeftDivide(a, FromRows([][]float64{{1}, {3}, {5}, {7}}))
	if err != nil || !info.LeastSquares || info.Rank != 2 || maxDiff(x, FromRows([][]float64{{1}, {2}})) > 1e-13 {
		t.Errorf("overdetermined: %v %+v %v", x, info, err)
	}
	// Inconsistent overdetermined: [1;1;1]\[1;2;6] = mean = 3.
	x, _, _ = LeftDivide(FromRows([][]float64{{1}, {1}, {1}}), FromRows([][]float64{{1}, {2}, {6}}))
	if !near(x.Data[0], 3, 1e-14) {
		t.Errorf("mean fit = %v", x.Data)
	}
	// Underdetermined: minimum norm.
	x, _, err = LeftDivide(FromRows([][]float64{{1, 1}}), FromRows([][]float64{{2}}))
	if err != nil || maxDiff(x, FromRows([][]float64{{1}, {1}})) > 1e-14 {
		t.Errorf("underdetermined: %v %v", x, err)
	}
	// Empty.
	x, _, err = LeftDivide(New(0, 0), New(0, 3))
	if err != nil || x.Rows != 0 || x.Cols != 3 {
		t.Errorf("empty: %v %v", x, err)
	}
	x, _, err = LeftDivide(New(0, 4), New(0, 3))
	if err != nil || x.Rows != 4 || x.Cols != 3 || NormFro(x) != 0 {
		t.Errorf("0x4 \\ 0x3: %v %v", x, err)
	}
	if _, _, err = LeftDivide(New(2, 2), New(3, 1)); !errors.As(err, &ErrDimMismatch{}) {
		t.Errorf("want ErrDimMismatch, got %v", err)
	}
	// NaN input: no error, NaN result, flagged.
	x, info, err = LeftDivide(FromRows([][]float64{{1, math.NaN()}, {2, 3}}), FromRows([][]float64{{1}, {1}}))
	if err != nil || !info.Singular || !math.IsNaN(x.Data[0]) {
		t.Errorf("NaN system: %v %+v %v", x, info, err)
	}
}

func TestRightDivide(t *testing.T) {
	a := FromRows([][]float64{{4, 7}, {2, 6}})
	b := FromRows([][]float64{{1, 2}, {3, 4}, {5, 6}})
	x, info, err := RightDivide(b, a)
	if err != nil || info.Singular {
		t.Fatal(err, info)
	}
	if d := maxDiff(mustMul(t, x, a), b); d > 1e-13 {
		t.Errorf("||X*A-B|| = %g", d)
	}
	if _, _, err := RightDivide(New(2, 3), a); !errors.As(err, &ErrDimMismatch{}) {
		t.Errorf("want ErrDimMismatch, got %v", err)
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range []int{1, 4, 17, 40} {
		a, b := randMat(rng, n, n), randMat(rng, 3, n)
		x, _, _ := RightDivide(b, a)
		if d := maxDiff(mustMul(t, x, a), b); d > 1e-9 {
			t.Errorf("n=%d: ||X*A-B|| = %g", n, d)
		}
	}
}

func TestLeastSquaresRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	for _, sh := range [][2]int{{5, 3}, {30, 7}, {60, 59}, {3, 5}, {7, 30}, {12, 12}} {
		m, n := sh[0], sh[1]
		a, b := randMat(rng, m, n), randMat(rng, m, 2)
		x, rank, err := LeastSquares(a, b, -1)
		if err != nil || rank != min(m, n) {
			t.Fatalf("%v: rank=%d err=%v", sh, rank, err)
		}
		// Normal equations: A'(Ax-b) = 0.
		r, _ := Sub(mustMul(t, a, x), b)
		if d := NormFro(mustMul(t, a.T(), r)); d > 1e-10*NormFro(a)*NormFro(b) {
			t.Errorf("%v: ||A'(Ax-b)|| = %g", sh, d)
		}
		if m < n {
			// Minimum norm: x lies in the row space, i.e. x = pinv(A)*b.
			p, _ := Pinv(a, -1)
			if d := maxDiff(x, mustMul(t, p, b)); d > 1e-10 {
				t.Errorf("%v: x differs from pinv(A)*b by %g", sh, d)
			}
		}
	}
	// Rank-deficient: A = u*v' (rank 1); minimum-norm solution is orthogonal to null(A).
	a := mustMul(t, randMat(rng, 6, 1), randMat(rng, 1, 4))
	b := randMat(rng, 6, 1)
	x, rank, _ := LeastSquares(a, b, -1)
	z, _ := Null(a, -1)
	if rank != 1 || z.Cols != 3 || NormFro(mustMul(t, z.T(), x)) > 1e-12 {
		t.Errorf("rank-deficient: rank=%d null=%dx%d", rank, z.Rows, z.Cols)
	}
}
