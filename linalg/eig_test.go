package linalg

import (
	"errors"
	"math"
	"math/cmplx"
	"math/rand"
	"testing"
)

func TestSymEigKnown(t *testing.T) {
	cases := []struct {
		name string
		a    *Mat
		want []float64
		tol  float64
	}{
		{"2x2", FromRows([][]float64{{2, 1}, {1, 2}}), []float64{1, 3}, 1e-15},
		{"1x1", FromRows([][]float64{{-4}}), []float64{-4}, 0},
		{"empty", New(0, 0), []float64{}, 0},
		{"diag", Diag([]float64{3, -1, 2}), []float64{-1, 2, 3}, 0},
		{"identity", Identity(4), []float64{1, 1, 1, 1}, 0},
		{"zero", New(3, 3), []float64{0, 0, 0}, 0},
		// tridiag(-1,2,-1) of order 3: 2-sqrt2, 2, 2+sqrt2
		{"laplace3", FromRows([][]float64{{2, -1, 0}, {-1, 2, -1}, {0, -1, 2}}),
			[]float64{2 - math.Sqrt2, 2, 2 + math.Sqrt2}, 1e-14},
		{"ones3", FromRows([][]float64{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}), []float64{0, 0, 3}, 1e-14},
		{"huge", FromRows([][]float64{{2e200, 1e200}, {1e200, 2e200}}), []float64{1e200, 3e200}, 1e186},
	}
	for _, c := range cases {
		vals, v, err := SymEig(c.a)
		if err != nil || len(vals) != len(c.want) {
			t.Errorf("%s: %v %v", c.name, vals, err)
			continue
		}
		for i := range vals {
			if !near(vals[i], c.want[i], c.tol) {
				t.Errorf("%s: vals = %v, want %v", c.name, vals, c.want)
				break
			}
		}
		checkOrthonormal(t, c.name, v)
	}
	if _, _, err := SymEig(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if _, _, err := SymEig(FromRows([][]float64{{math.Inf(1)}})); !errors.Is(err, ErrNonFinite) {
		t.Errorf("want ErrNonFinite, got %v", err)
	}
}

func TestSymEigRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		g := randMat(rng, n, n)
		a, _ := Add(g, g.T())
		vals, v, err := SymEig(a)
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		checkOrthonormal(t, "SymEig V", v)
		for i := 1; i < n; i++ {
			if vals[i] < vals[i-1] {
				t.Fatalf("n=%d: eigenvalues not ascending", n)
			}
		}
		if d := maxDiff(mustMul(t, a, v), mustMul(t, v, Diag(vals))); d > tolFor(a, 30) {
			t.Errorf("n=%d: ||AV-VD|| = %g", n, d)
		}
		only, _ := SymEigVals(a)
		for i := range vals {
			if math.Abs(only[i]-vals[i]) > tolFor(a, 30) {
				t.Errorf("n=%d: SymEigVals differs from SymEig", n)
				break
			}
		}
	}
	// Known spectrum with a repeated eigenvalue cluster.
	for _, n := range []int{6, 25, 50} {
		q, _, _ := QR(randMat(rng, n, n), false)
		want := make([]float64, n)
		for i := range want {
			want[i] = float64(i/3) - 2 // triples of equal eigenvalues
		}
		a := mustMul(t, q, Diag(want), q.T())
		sym, _ := Add(a, a.T())
		vals, _, _ := SymEig(Scale(sym, 0.5))
		for i := range vals {
			if math.Abs(vals[i]-want[i]) > 200*float64(n)*Eps*float64(n) {
				t.Errorf("n=%d: eig %d = %.15g, want %g", n, i, vals[i], want[i])
			}
		}
	}
}

// eigResidual returns max |A*V - V*D|.
func eigResidual(t *testing.T, a *Mat, vals []complex128, v *CMat) float64 {
	t.Helper()
	av := mustCMul(t, a.ToComplex(), v)
	vd := v.Clone()
	for j, l := range vals {
		col := vd.col(j)
		for i := range col {
			col[i] *= l
		}
	}
	return cmaxDiff(av, vd)
}

func TestEigKnown(t *testing.T) {
	s5 := math.Sqrt(5)
	cases := []struct {
		name string
		a    *Mat
		want []complex128
		tol  float64
	}{
		{"rotation", FromRows([][]float64{{0, -1}, {1, 0}}), []complex128{1i, -1i}, 1e-15},
		{"rot45", FromRows([][]float64{{1, -1}, {1, 1}}), []complex128{1 + 1i, 1 - 1i}, 1e-15},
		{"upper", FromRows([][]float64{{1, 2}, {0, 3}}), []complex128{1, 3}, 1e-15},
		{"[1 2;3 4]", FromRows([][]float64{{1, 2}, {3, 4}}),
			[]complex128{complex((5-math.Sqrt(33))/2, 0), complex((5+math.Sqrt(33))/2, 0)}, 1e-14},
		{"magic3", magic3(), []complex128{15, complex(math.Sqrt(24), 0), complex(-math.Sqrt(24), 0)}, 1e-13},
		{"magic4", magic4(), []complex128{34, complex(4*s5, 0), complex(-4*s5, 0), 0}, 1e-13},
		{"jordan2", FromRows([][]float64{{2, 1}, {0, 2}}), []complex128{2, 2}, 0},
		{"jordan3", FromRows([][]float64{{2, 1, 0}, {0, 2, 1}, {0, 0, 2}}), []complex128{2, 2, 2}, 0},
		// Non-triangular defective matrix: eigenvalue 1 twice (perturbation ~sqrt(eps)).
		{"defective", FromRows([][]float64{{3, -2}, {2, -1}}), []complex128{1, 1}, 1e-7},
		// Companion of (x-1)(x-2)(x-3) = x^3 - 6x^2 + 11x - 6.
		{"companion", FromRows([][]float64{{6, -11, 6}, {1, 0, 0}, {0, 1, 0}}), []complex128{1, 2, 3}, 1e-13},
		// Cyclic permutation: cube roots of unity.
		{"cyclic3", FromRows([][]float64{{0, 0, 1}, {1, 0, 0}, {0, 1, 0}}),
			[]complex128{1, complex(-0.5, math.Sqrt(3)/2), complex(-0.5, -math.Sqrt(3)/2)}, 1e-14},
		// Block diagonal: rotation scaled by 2 plus real eigenvalue 5.
		{"block", FromRows([][]float64{{0, -2, 0}, {2, 0, 0}, {0, 0, 5}}), []complex128{2i, -2i, 5}, 1e-14},
		{"1x1", FromRows([][]float64{{7}}), []complex128{7}, 0},
		{"empty", New(0, 0), []complex128{}, 0},
		{"zero", New(3, 3), []complex128{0, 0, 0}, 0},
		{"nilpotent", FromRows([][]float64{{0, 1, 0}, {0, 0, 1}, {0, 0, 0}}), []complex128{0, 0, 0}, 0},
	}
	for _, c := range cases {
		vals, v, err := Eig(c.a)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if d := matchSpectrum(vals, c.want); d > c.tol {
			t.Errorf("%s: eigenvalues %v, want %v (dist %g)", c.name, vals, c.want, d)
		}
		if d := eigResidual(t, c.a, vals, v); d > 1e-13*(1+NormFro(c.a)) {
			t.Errorf("%s: ||AV-VD|| = %g", c.name, d)
		}
		for j := 0; j < v.Cols; j++ {
			if nv := cnrm2(v.col(j)); !near(nv, 1, 1e-14) {
				t.Errorf("%s: eigenvector %d has norm %g", c.name, j, nv)
			}
		}
		only, err := EigVals(c.a)
		if err != nil || matchSpectrum(only, c.want) > c.tol {
			t.Errorf("%s: EigVals = %v (%v)", c.name, only, err)
		}
	}
	// Exact conjugate pairs and exactly real eigenvalues for real input.
	vals, _, _ := Eig(FromRows([][]float64{{1, 2, 3}, {-4, 5, 6}, {7, -8, 9}}))
	nreal := 0
	for i := 0; i < len(vals); i++ {
		if imag(vals[i]) == 0 {
			nreal++
		} else if i+1 >= len(vals) || vals[i+1] != cmplx.Conj(vals[i]) || imag(vals[i]) < 0 {
			t.Errorf("complex eigenvalues not in exact (+,-) conjugate pairs: %v", vals)
		} else {
			i++
		}
	}
	if nreal != 1 {
		t.Errorf("expected exactly one real eigenvalue, got %v", vals)
	}
	if _, _, err := Eig(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if _, _, err := Eig(FromRows([][]float64{{1, math.NaN()}, {0, 1}})); !errors.Is(err, ErrNonFinite) {
		t.Errorf("want ErrNonFinite, got %v", err)
	}
	// Symmetric input goes to the symmetric solver: ascending real, orthonormal V.
	vals, v, _ := Eig(FromRows([][]float64{{2, 1}, {1, 2}}))
	if vals[0] != 1 && !near(real(vals[0]), 1, 1e-15) || !near(real(vals[1]), 3, 1e-15) || !v.IsReal() {
		t.Errorf("symmetric dispatch: %v", vals)
	}
	checkOrthonormal(t, "symmetric dispatch", v.Real())
	// Jordan block eigenvectors: Octave gives [1 -1; 0 4.4e-16]-like output;
	// both columns must be (numerically) parallel to e1.
	_, v, _ = Eig(FromRows([][]float64{{2, 1}, {0, 2}}))
	for j := 0; j < 2; j++ {
		if !near(cmplx.Abs(v.At(0, j)), 1, 1e-14) || cmplx.Abs(v.At(1, j)) > 1e-14 {
			t.Errorf("Jordan eigenvector %d = (%v, %v)", j, v.At(0, j), v.At(1, j))
		}
	}
}

func TestEigRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range testSizes {
		for rep := 0; rep < 3; rep++ {
			a := randMat(rng, n, n)
			vals, v, err := Eig(a)
			if err != nil {
				t.Fatalf("n=%d: %v", n, err)
			}
			if d := eigResidual(t, a, vals, v); d > tolFor(a, 100) {
				t.Errorf("n=%d: ||AV-VD|| = %g (tol %g)", n, d, tolFor(a, 100))
			}
			// trace = sum of eigenvalues, imaginary parts cancel exactly.
			var sum complex128
			for _, l := range vals {
				sum += l
			}
			tr, _ := Trace(a)
			if math.Abs(real(sum)-tr) > tolFor(a, 100) || math.Abs(imag(sum)) > 1e-12 {
				t.Errorf("n=%d: sum(eig) = %v, trace = %g", n, sum, tr)
			}
			for j := 0; j < n; j++ {
				col := v.col(j)
				if nv := cnrm2(col); !near(nv, 1, 1e-13) {
					t.Errorf("n=%d: eigenvector %d has norm %g", n, j, nv)
				}
				// Real eigenvalue -> real vector; complex -> largest component real.
				big := 0
				for i, e := range col {
					if cmplx.Abs(e) > cmplx.Abs(col[big]) {
						big = i
					}
					if imag(vals[j]) == 0 && imag(e) != 0 {
						t.Fatalf("n=%d: real eigenvalue %d has a complex eigenvector", n, j)
					}
				}
				if math.Abs(imag(col[big])) > 1e-13 {
					t.Errorf("n=%d: largest component of eigenvector %d is not real: %v", n, j, col[big])
				}
			}
		}
	}
	// Known spectrum: block-diagonal real form hidden by an orthogonal similarity.
	for _, n := range []int{4, 9, 24, 51} {
		d := New(n, n)
		want := make([]complex128, 0, n)
		for i := 0; i < n; {
			if i+1 < n && i%3 == 0 {
				re, im := float64(i)-3, 1+float64(i)/4
				d.Set(i, i, re)
				d.Set(i+1, i+1, re)
				d.Set(i, i+1, im)
				d.Set(i+1, i, -im)
				want = append(want, complex(re, im), complex(re, -im))
				i += 2
			} else {
				d.Set(i, i, float64(i)+0.5)
				want = append(want, complex(float64(i)+0.5, 0))
				i++
			}
		}
		q, _, _ := QR(randMat(rng, n, n), false)
		a := mustMul(t, q, d, q.T())
		vals, err := EigVals(a)
		if err != nil {
			t.Fatal(err)
		}
		if dist := matchSpectrum(vals, want); dist > 1e-11*float64(n) {
			t.Errorf("n=%d: spectrum off by %g", n, dist)
		}
	}
	// Badly scaled matrix (balancing): D\A*D has the eigenvalues of A.
	a := FromRows([][]float64{{1, 2, 3}, {4, 5, 6}, {7, 8, 10}})
	dd := Diag([]float64{1, 1e8, 1e-8})
	di := Diag([]float64{1, 1e-8, 1e8})
	want, _ := EigVals(a)
	got, v, err := Eig(mustMul(t, di, a, dd))
	if err != nil || matchSpectrum(got, want) > 1e-11 {
		t.Errorf("balanced eig: %v vs %v (%v)", got, want, err)
	}
	for j := 0; j < 3; j++ {
		if !near(cnrm2(v.col(j)), 1, 1e-13) {
			t.Errorf("balanced eigenvector not normalised")
		}
	}
}

func TestBalance(t *testing.T) {
	a := FromRows([][]float64{{1, 1e6}, {1e-6, 1}})
	b, sc, err := Balance(a)
	if err != nil {
		t.Fatal(err)
	}
	// B = D^-1 A D exactly (powers of two).
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if b.At(i, j) != a.At(i, j)*sc[j]/sc[i] {
				t.Errorf("B(%d,%d) = %g is not A scaled", i, j, b.At(i, j))
			}
		}
	}
	if r := math.Abs(b.At(0, 1) / b.At(1, 0)); r > 4 || r < 0.25 {
		t.Errorf("not balanced: %v", b)
	}
	if _, _, err := Balance(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
}

func isHessenberg(h *Mat) bool {
	l, _ := Bandwidth(h)
	return l <= 1
}

func TestHessSchur(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed))
	mats := []*Mat{New(0, 0), FromRows([][]float64{{3}}), magic3(), magic4(), hilbert(6),
		FromRows([][]float64{{0, -1}, {1, 0}}), FromRows([][]float64{{1, 2}, {3, 4}}),
		FromRows([][]float64{{2, 1}, {0, 2}})}
	for _, n := range testSizes {
		mats = append(mats, randMat(rng, n, n))
	}
	for _, a := range mats {
		n := a.Rows
		h, p, err := Hess(a)
		if err != nil {
			t.Fatal(err)
		}
		checkOrthonormal(t, "Hess P", p)
		if !isHessenberg(h) {
			t.Errorf("n=%d: H not Hessenberg", n)
		}
		if d := maxDiff(mustMul(t, p, h, p.T()), a); d > tolFor(a, 30) {
			t.Errorf("n=%d: ||PHP'-A|| = %g", n, d)
		}
		tt, z, err := Schur(a)
		if err != nil {
			t.Fatal(err)
		}
		checkOrthonormal(t, "Schur Z", z)
		if d := maxDiff(mustMul(t, z, tt, z.T()), a); d > tolFor(a, 60) {
			t.Errorf("n=%d: ||ZTZ'-A|| = %g", n, d)
		}
		if l, _ := Bandwidth(tt); l > 1 {
			t.Errorf("n=%d: T not quasi-triangular", n)
		}
		for i := 0; i+1 < n; i++ {
			if tt.At(i+1, i) == 0 {
				continue
			}
			// Standardised 2x2 block: equal diagonal, opposite-sign off-diagonal,
			// and not adjacent to another sub-diagonal entry.
			if tt.At(i, i) != tt.At(i+1, i+1) || tt.At(i, i+1)*tt.At(i+1, i) >= 0 {
				t.Errorf("n=%d: 2x2 block at %d not standardised: [%g %g; %g %g]", n, i,
					tt.At(i, i), tt.At(i, i+1), tt.At(i+1, i), tt.At(i+1, i+1))
			}
			if i+2 < n && tt.At(i+2, i+1) != 0 {
				t.Errorf("n=%d: overlapping blocks at %d", n, i)
			}
		}
		ev, _ := EigVals(a)
		if d := matchSpectrum(SchurEigenvalues(tt), ev); n > 0 && d > 1e-6*(1+NormFro(a)) {
			t.Errorf("n=%d: Schur eigenvalues differ from Eig by %g", n, d)
		}
	}
	// A real-eigenvalue 2x2 must come out triangular.
	tt, _, _ := Schur(FromRows([][]float64{{1, 2}, {3, 4}}))
	if tt.At(1, 0) != 0 {
		t.Errorf("schur([1 2;3 4]) not triangular: %v", tt)
	}
	if _, _, err := Schur(New(1, 2)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
}

func TestRootsPoly(t *testing.T) {
	s3 := math.Sqrt(3) / 2
	cases := []struct {
		name string
		c    []float64
		want []complex128
		tol  float64
	}{
		{"x^2-3x+2", []float64{1, -3, 2}, []complex128{2, 1}, 1e-14},
		{"x^2+1", []float64{1, 0, 1}, []complex128{1i, -1i}, 1e-15},
		{"linear", []float64{2, -6}, []complex128{3}, 0},
		{"constant", []float64{5}, []complex128{}, 0},
		{"empty", nil, []complex128{}, 0},
		{"zeros", []float64{0, 0}, []complex128{}, 0},
		{"leading zeros", []float64{0, 0, 1, -3, 2}, []complex128{2, 1}, 1e-14},
		{"trailing zeros", []float64{1, -3, 2, 0, 0}, []complex128{2, 1, 0, 0}, 1e-14},
		{"x^3-1", []float64{1, 0, 0, -1}, []complex128{1, complex(-0.5, s3), complex(-0.5, -s3)}, 1e-14},
		{"(x-1)^2", []float64{1, -2, 1}, []complex128{1, 1}, 1e-7},
		{"(x-1)^3", []float64{1, -3, 3, -1}, []complex128{1, 1, 1}, 1e-4},
		{"wilkinson6", []float64{1, -21, 175, -735, 1624, -1764, 720}, []complex128{1, 2, 3, 4, 5, 6}, 1e-9},
		{"x^4+4", []float64{1, 0, 0, 0, 4}, []complex128{1 + 1i, 1 - 1i, -1 + 1i, -1 - 1i}, 1e-14},
		{"scaled", []float64{3, 0, -12}, []complex128{2, -2}, 1e-14},
		{"x^2", []float64{1, 0, 0}, []complex128{0, 0}, 0},
	}
	for _, c := range cases {
		got, err := Roots(c.c)
		if err != nil || matchSpectrum(got, c.want) > c.tol {
			t.Errorf("roots(%s) = %v (%v), want %v", c.name, got, err, c.want)
		}
	}
	if _, err := Roots([]float64{1, math.NaN()}); !errors.Is(err, ErrNonFinite) {
		t.Errorf("want ErrNonFinite, got %v", err)
	}
	// Zero roots come last and are exact.
	got, _ := Roots([]float64{1, -3, 2, 0})
	if got[2] != 0 {
		t.Errorf("zero root not last: %v", got)
	}
	// Poly: roots -> coefficients.
	p := Poly([]complex128{1, 2, 3})
	for i, w := range []complex128{1, -6, 11, -6} {
		if cmplx.Abs(p[i]-w) > 1e-14 {
			t.Errorf("poly([1 2 3]) = %v", p)
			break
		}
	}
	p = Poly([]complex128{1i, -1i})
	if p[0] != 1 || p[1] != 0 || p[2] != 1 {
		t.Errorf("poly([i -i]) = %v", p)
	}
	if p = Poly([]complex128{1i}); p[1] != -1i {
		t.Errorf("poly(i) = %v", p)
	}
	if p = Poly(nil); len(p) != 1 || p[0] != 1 {
		t.Errorf("poly([]) = %v", p)
	}
	// Round trip on random real polynomials.
	rng := rand.New(rand.NewSource(testSeed))
	for _, deg := range []int{1, 2, 5, 9, 14} {
		c := make([]float64, deg+1)
		for i := range c {
			c[i] = rng.NormFloat64()
		}
		r, err := Roots(c)
		if err != nil || len(r) != deg {
			t.Fatalf("deg %d: %v", deg, err)
		}
		back := Poly(r)
		for i := range c {
			if cmplx.Abs(back[i]*complex(c[0], 0)-complex(c[i], 0)) > 1e-9*(1+math.Abs(c[i])) {
				t.Errorf("deg %d: poly(roots(c))[%d] = %v, want %g", deg, i, back[i]*complex(c[0], 0), c[i])
			}
			if imag(back[i]) != 0 {
				t.Errorf("deg %d: poly of conjugate-closed roots not real", deg)
			}
		}
	}
	// Characteristic polynomial of magic(3): x^3 - 15x^2 - 24x + 360.
	cp, err := CharPoly(magic3())
	want := []float64{1, -15, -24, 360}
	for i := range want {
		if err != nil || math.Abs(cp[i]-want[i]) > 1e-11 {
			t.Errorf("poly(magic(3)) = %v (%v)", cp, err)
			break
		}
	}
	if cp, _ = CharPoly(New(0, 0)); len(cp) != 1 || cp[0] != 1 {
		t.Errorf("poly([]) = %v", cp)
	}
	// Complex coefficients: (x-i)(x-2) = x^2 - (2+i)x + 2i.
	cr, err := CRoots([]complex128{1, -(2 + 1i), 2i})
	if err != nil || matchSpectrum(cr, []complex128{1i, 2}) > 1e-14 {
		t.Errorf("CRoots = %v (%v)", cr, err)
	}
}

func TestPolyfit(t *testing.T) {
	x := []float64{-2, -1, 0, 1, 2, 3}
	y := make([]float64, len(x))
	for i, xi := range x {
		y[i] = 2*xi*xi - 3*xi + 1
	}
	c, err := Polyfit(x, y, 2)
	if err != nil || !near(c[0], 2, 1e-13) || !near(c[1], -3, 1e-13) || !near(c[2], 1, 1e-13) {
		t.Errorf("polyfit quadratic = %v (%v)", c, err)
	}
	// Line through (0,1),(1,2),(2,4): slope 1.5, intercept 5/6.
	c, _ = Polyfit([]float64{0, 1, 2}, []float64{1, 2, 4}, 1)
	if !near(c[0], 1.5, 1e-14) || !near(c[1], 5.0/6, 1e-14) {
		t.Errorf("polyfit line = %v", c)
	}
	c, _ = Polyfit([]float64{1, 2, 3}, []float64{4, 6, 11}, 0)
	if len(c) != 1 || !near(c[0], 7, 1e-14) {
		t.Errorf("polyfit degree 0 = %v", c)
	}
	// Exact interpolation (square Vandermonde).
	c, _ = Polyfit([]float64{0, 1, 2}, []float64{1, 3, 11}, 2)
	if !near(c[0], 3, 1e-13) || !near(c[1], -1, 1e-13) || !near(c[2], 1, 1e-13) {
		t.Errorf("polyfit interpolation = %v", c)
	}
	// Under-determined (more coefficients than points): minimum-norm, still interpolates.
	c, err = Polyfit([]float64{1, 2}, []float64{3, 5}, 3)
	if err != nil || len(c) != 4 {
		t.Fatalf("underdetermined polyfit: %v %v", c, err)
	}
	for i, xi := range []float64{1, 2} {
		v := ((c[0]*xi+c[1])*xi+c[2])*xi + c[3]
		if !near(v, []float64{3, 5}[i], 1e-12) {
			t.Errorf("underdetermined polyfit does not interpolate: p(%g) = %g", xi, v)
		}
	}
	if _, err = Polyfit([]float64{1, 2}, []float64{1}, 1); !errors.As(err, &ErrDimMismatch{}) {
		t.Errorf("want ErrDimMismatch, got %v", err)
	}
}
