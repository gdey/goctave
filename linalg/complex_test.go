package linalg

import (
	"errors"
	"math"
	"math/cmplx"
	"math/rand"
	"testing"
)

func TestCBasics(t *testing.T) {
	a := CFromRows([][]complex128{{1 + 1i, 2}, {3, 4 - 1i}})
	b := CFromRows([][]complex128{{1i, 0}, {1, 1}})
	got, err := CMul(a, b)
	want := CFromRows([][]complex128{{1 + 1i, 2}, {4 + 2i, 4 - 1i}})
	if err != nil || cmaxDiff(got, want) != 0 {
		t.Errorf("CMul = %v, %v", got, err)
	}
	if _, err := CMul(a, NewC(3, 1)); !errors.As(err, &ErrDimMismatch{}) {
		t.Errorf("want ErrDimMismatch, got %v", err)
	}
	h := a.ConjT()
	if h.At(0, 1) != 3 || h.At(1, 0) != 2 || h.At(0, 0) != 1-1i || a.T().At(0, 0) != 1+1i {
		t.Errorf("ConjT/T wrong: %v", h)
	}
	d, err := CDet(a)
	if err != nil || cmplx.Abs(d-(-1+3i)) > 1e-14 {
		t.Errorf("CDet = %v, %v", d, err)
	}
	if d, _ = CDet(NewC(0, 0)); d != 1 {
		t.Errorf("CDet([]) = %v", d)
	}
	// Norms of [3+4i 0; 0 1]: all column/row sums 5 and 1.
	n := CFromRows([][]complex128{{3 + 4i, 0}, {0, 1}})
	n2, err := CNorm2(n)
	if CNorm1(n) != 5 || CNormInf(n) != 5 || !near(CNormFro(n), math.Sqrt(26), 1e-14) || err != nil || !near(n2, 5, 1e-13) {
		t.Errorf("complex norms: %g %g %g %g", CNorm1(n), CNormInf(n), CNormFro(n), n2)
	}
	if v := CVecNorm([]complex128{3i, 4}, 2); !near(v, 5, 1e-15) {
		t.Errorf("CVecNorm = %g", v)
	}
	if v := CVecNorm([]complex128{3i, 4}, 1); v != 7 {
		t.Errorf("CVecNorm(1) = %g", v)
	}
	if !a.Real().IsSquare() || a.Imag().At(0, 0) != 1 || a.IsReal() || !Identity(2).ToComplex().IsReal() {
		t.Errorf("Real/Imag/IsReal wrong")
	}
	bad := &CMat{Rows: 2, Cols: 2}
	if _, err := CMul(bad, bad); !errors.Is(err, ErrBadShape) {
		t.Errorf("want ErrBadShape, got %v", err)
	}
	if !cmplx.IsNaN(a.At(9, 9)) {
		t.Errorf("At out of range should be NaN")
	}
}

func TestCLUSolveInv(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		a := randCMat(rng, n, n)
		l, u, p, _, err := CLU(a)
		if err != nil {
			t.Fatal(err)
		}
		tol := 50 * float64(n) * Eps * CNormFro(a)
		if d := cmaxDiff(mustCMul(t, p.ToComplex(), a), mustCMul(t, l, u)); d > tol {
			t.Errorf("n=%d: ||PA-LU|| = %g", n, d)
		}
		b := randCMat(rng, n, 2)
		x, rc, sing, err := CSolve(a, b)
		if err != nil || sing {
			t.Fatalf("n=%d: %v singular=%v", n, err, sing)
		}
		if d := cmaxDiff(mustCMul(t, a, x), b); d > 100*float64(n)*Eps*(CNormFro(a)*CNormFro(x)+1) {
			t.Errorf("n=%d: ||Ax-b|| = %g", n, d)
		}
		inv, rc2, _ := CInv(a)
		if d := cmaxDiff(mustCMul(t, a, inv), CIdentity(n)); d > 50*float64(n)*Eps/rc {
			t.Errorf("n=%d: ||A*inv(A)-I|| = %g", n, d)
		}
		exact := 1 / (CNorm1(a) * CNorm1(inv))
		if rc != rc2 || rc < exact*0.999999 || rc > 10*exact {
			t.Errorf("n=%d: rcond %g vs exact %g", n, rc, exact)
		}
		// det(A) * det(inv(A)) = 1
		da, _ := CDet(a)
		di, _ := CDet(inv)
		if cmplx.Abs(da*di-1) > 1e-8 {
			t.Errorf("n=%d: det(A)det(inv A) = %v", n, da*di)
		}
		y, info, err := CRightDivide(b.T(), a)
		if err != nil || info.Singular || cmaxDiff(mustCMul(t, y, a), b.T()) > 1e-9 {
			t.Errorf("n=%d: CRightDivide residual too large (%v)", n, err)
		}
	}
	// Known inverse: inv([1 i; 0 1]) = [1 -i; 0 1].
	inv, _, _ := CInv(CFromRows([][]complex128{{1, 1i}, {0, 1}}))
	if cmaxDiff(inv, CFromRows([][]complex128{{1, -1i}, {0, 1}})) > 1e-15 {
		t.Errorf("CInv = %v", inv)
	}
	// Singular: [1 i; i -1].
	s := CFromRows([][]complex128{{1, 1i}, {1i, -1}})
	inv, rc, _ := CInv(s)
	if rc != 0 || !cmplx.IsInf(inv.At(0, 0)) {
		t.Errorf("singular CInv: rc=%g inv=%v", rc, inv)
	}
	_, info, err := CLeftDivide(s, NewC(2, 1))
	if err != nil || !info.Singular {
		t.Errorf("singular CLeftDivide: %+v %v", info, err)
	}
	if _, _, _, err := CSolve(NewC(2, 3), NewC(2, 1)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if x, rc, _ := CInv(NewC(0, 0)); x.Rows != 0 || !math.IsInf(rc, 1) {
		t.Errorf("CInv([]) wrong")
	}
}

func TestCQRLeastSquares(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	for _, sh := range [][2]int{{0, 0}, {1, 1}, {4, 4}, {7, 3}, {3, 7}, {30, 18}, {18, 30}, {45, 45}} {
		m, n := sh[0], sh[1]
		a := randCMat(rng, m, n)
		for _, econ := range []bool{false, true} {
			q, r, err := CQR(a, econ)
			if err != nil {
				t.Fatal(err)
			}
			checkUnitary(t, "CQR", q)
			if d := cmaxDiff(mustCMul(t, q, r), a); d > 50*float64(max(m, n, 1))*Eps*(1+CNormFro(a)) {
				t.Errorf("%v econ=%v: ||QR-A|| = %g", sh, econ, d)
			}
			for j := 0; j < r.Cols; j++ {
				for i := j + 1; i < r.Rows; i++ {
					if r.At(i, j) != 0 {
						t.Fatalf("%v: R not upper triangular", sh)
					}
				}
				if j < r.Rows && imag(r.At(j, j)) != 0 {
					t.Errorf("%v: diag(R) not real", sh)
				}
			}
		}
		if m == 0 {
			continue
		}
		b := randCMat(rng, m, 2)
		x, info, err := CLeftDivide(a, b)
		if err != nil || info.Singular {
			t.Fatalf("%v: %v %+v", sh, err, info)
		}
		// Normal equations A^H (A x - b) = 0.
		res := mustCMul(t, a, x)
		for i := range res.Data {
			res.Data[i] -= b.Data[i]
		}
		if d := CNormFro(mustCMul(t, a.ConjT(), res)); d > 1e-10*CNormFro(a)*CNormFro(b) {
			t.Errorf("%v: ||A^H(Ax-b)|| = %g", sh, d)
		}
		if m < n {
			// Minimum norm: x = A^H * w for some w, i.e. x = A^H (A A^H)^-1 b.
			w, _, _, _ := CSolve(mustCMul(t, a, a.ConjT()), b)
			if d := cmaxDiff(x, mustCMul(t, a.ConjT(), w)); d > 1e-9 {
				t.Errorf("%v: not the minimum-norm solution (%g)", sh, d)
			}
		}
	}
}

func cEigResidual(t *testing.T, a *CMat, vals []complex128, v *CMat) float64 {
	t.Helper()
	av := mustCMul(t, a, v)
	vd := v.Clone()
	for j, l := range vals {
		col := vd.col(j)
		for i := range col {
			col[i] *= l
		}
	}
	return cmaxDiff(av, vd)
}

func TestCEig(t *testing.T) {
	known := []struct {
		name string
		a    *CMat
		want []complex128
		tol  float64
	}{
		{"diag", CFromRows([][]complex128{{1i, 0}, {0, 2}}), []complex128{1i, 2}, 0},
		{"triangular", CFromRows([][]complex128{{1 + 1i, 5}, {0, 2 - 1i}}), []complex128{1 + 1i, 2 - 1i}, 1e-15},
		// [0 1; -1 0] * i has eigenvalues i*(+-i) = -+1
		{"i*rot", CFromRows([][]complex128{{0, 1i}, {-1i, 0}}), []complex128{1, -1}, 1e-15},
		{"[1 i; i 1]", CFromRows([][]complex128{{1, 1i}, {1i, 1}}), []complex128{1 + 1i, 1 - 1i}, 1e-15},
		{"jordan", CFromRows([][]complex128{{1i, 1}, {0, 1i}}), []complex128{1i, 1i}, 0},
		{"1x1", CFromRows([][]complex128{{3 - 2i}}), []complex128{3 - 2i}, 0},
		{"empty", NewC(0, 0), []complex128{}, 0},
		{"zero", NewC(3, 3), []complex128{0, 0, 0}, 0},
	}
	for _, c := range known {
		vals, v, err := CEig(c.a)
		if err != nil || matchSpectrum(vals, c.want) > c.tol {
			t.Errorf("%s: %v (%v), want %v", c.name, vals, err, c.want)
			continue
		}
		if d := cEigResidual(t, c.a, vals, v); d > 1e-14 {
			t.Errorf("%s: residual %g", c.name, d)
		}
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		a := randCMat(rng, n, n)
		tol := 200 * float64(n) * Eps * CNormFro(a)
		h, p, err := CHess(a)
		if err != nil {
			t.Fatal(err)
		}
		checkUnitary(t, "CHess P", p)
		for j := 0; j < n; j++ {
			for i := j + 2; i < n; i++ {
				if h.At(i, j) != 0 {
					t.Fatalf("n=%d: H not Hessenberg", n)
				}
			}
		}
		if d := cmaxDiff(mustCMul(t, p, h, p.ConjT()), a); d > tol {
			t.Errorf("n=%d: ||PHP^H-A|| = %g", n, d)
		}
		tt, z, err := CSchur(a)
		if err != nil {
			t.Fatal(err)
		}
		checkUnitary(t, "CSchur Z", z)
		if d := cmaxDiff(mustCMul(t, z, tt, z.ConjT()), a); d > tol {
			t.Errorf("n=%d: ||ZTZ^H-A|| = %g", n, d)
		}
		vals, v, err := CEig(a)
		if err != nil {
			t.Fatal(err)
		}
		if d := cEigResidual(t, a, vals, v); d > tol {
			t.Errorf("n=%d: ||AV-VD|| = %g (tol %g)", n, d, tol)
		}
		var sum, tr complex128
		for i, l := range vals {
			sum += l
			tr += a.At(i, i)
			if !near(cnrm2(v.col(i)), 1, 1e-13) {
				t.Errorf("n=%d: eigenvector %d not normalised", n, i)
			}
		}
		if cmplx.Abs(sum-tr) > tol {
			t.Errorf("n=%d: sum(eig) = %v, trace = %v", n, sum, tr)
		}
		only, _ := CEigVals(a)
		if d := matchSpectrum(only, vals); d > 1e-8*(1+CNormFro(a)) {
			t.Errorf("n=%d: CEigVals differs from CEig by %g", n, d)
		}
	}
	if _, _, err := CEig(NewC(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if _, _, err := CEig(CFromRows([][]complex128{{cmplx.NaN()}})); !errors.Is(err, ErrNonFinite) {
		t.Errorf("want ErrNonFinite, got %v", err)
	}
}

func TestCEigHermitian(t *testing.T) {
	// [2 i; -i 2] has eigenvalues 1 and 3.
	vals, v, err := CEigHermitian(CFromRows([][]complex128{{2, 1i}, {-1i, 2}}))
	if err != nil || !near(vals[0], 1, 1e-15) || !near(vals[1], 3, 1e-15) {
		t.Fatalf("Hermitian 2x2: %v %v", vals, err)
	}
	checkUnitary(t, "Hermitian 2x2", v)
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		g := randCMat(rng, n, n)
		a := g.Clone()
		gh := g.ConjT()
		for i := range a.Data {
			a.Data[i] += gh.Data[i]
		}
		vals, v, err := CEigHermitian(a)
		if err != nil {
			t.Fatal(err)
		}
		checkUnitary(t, "CEigHermitian", v)
		cv := make([]complex128, n)
		for i, l := range vals {
			cv[i] = complex(l, 0)
			if i > 0 && l < vals[i-1] {
				t.Fatalf("n=%d: not ascending", n)
			}
		}
		if d := cEigResidual(t, a, cv, v); d > 200*float64(n)*Eps*CNormFro(a) {
			t.Errorf("n=%d: ||AV-VD|| = %g", n, d)
		}
		// CEig dispatches Hermitian input to the same path.
		ev, _, _ := CEig(a)
		for i := range ev {
			if imag(ev[i]) != 0 || real(ev[i]) != vals[i] {
				t.Errorf("n=%d: CEig of Hermitian matrix differs", n)
				break
			}
		}
		// A real symmetric matrix must agree with the real solver.
		s, _ := Add(g.Real(), g.Real().T())
		rv, _ := SymEigVals(s)
		hv, _, _ := CEigHermitian(s.ToComplex())
		for i := range rv {
			if math.Abs(rv[i]-hv[i]) > 200*float64(n)*Eps*(1+NormFro(s)) {
				t.Errorf("n=%d: Hermitian vs symmetric eigenvalue %d: %g vs %g", n, i, hv[i], rv[i])
			}
		}
		// CNorm2 agrees with the real SVD on real input.
		r := randMat(rng, n, n+2)
		want, _ := Norm2(r)
		got, _ := CNorm2(r.ToComplex())
		if math.Abs(got-want) > 1e-12*want {
			t.Errorf("n=%d: CNorm2 = %g, Norm2 = %g", n, got, want)
		}
	}
}
