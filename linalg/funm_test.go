package linalg

import (
	"errors"
	"math"
	"math/cmplx"
	"math/rand"
	"testing"
)

func TestExpm(t *testing.T) {
	e := math.E
	cases := []struct {
		name string
		a    *Mat
		want *Mat
		tol  float64
	}{
		{"zero", New(3, 3), Identity(3), 0},
		{"empty", New(0, 0), New(0, 0), 0},
		{"1x1", FromRows([][]float64{{1}}), FromRows([][]float64{{e}}), 1e-15},
		{"diag", Diag([]float64{1, 2, -1}), Diag([]float64{e, e * e, 1 / e}), 1e-15},
		{"nilpotent2", FromRows([][]float64{{0, 1}, {0, 0}}), FromRows([][]float64{{1, 1}, {0, 1}}), 1e-15},
		{"nilpotent3", FromRows([][]float64{{0, 1, 2}, {0, 0, 3}, {0, 0, 0}}),
			FromRows([][]float64{{1, 1, 3.5}, {0, 1, 3}, {0, 0, 1}}), 1e-14},
		{"rotation", FromRows([][]float64{{0, -math.Pi}, {math.Pi, 0}}), Diag([]float64{-1, -1}), 1e-14},
		{"rot90", FromRows([][]float64{{0, -math.Pi / 2}, {math.Pi / 2, 0}}), FromRows([][]float64{{0, -1}, {1, 0}}), 1e-15},
		{"jordan", FromRows([][]float64{{1, 1}, {0, 1}}), FromRows([][]float64{{e, e}, {0, e}}), 1e-14},
		{"[1 2;3 4]", FromRows([][]float64{{1, 2}, {3, 4}}),
			FromRows([][]float64{{51.968956198705, 74.736564567003}, {112.104846850505, 164.073803049210}}), 1e-10},
		// Large norm exercises the squaring phase: exp of [0 20; 0 0] + 10*I.
		{"scaled", FromRows([][]float64{{10, 20}, {0, 10}}),
			FromRows([][]float64{{math.Exp(10), 20 * math.Exp(10)}, {0, math.Exp(10)}}), 1e-8},
	}
	for _, c := range cases {
		got, err := Expm(c.a)
		if err != nil || maxDiff(got, c.want) > c.tol {
			t.Errorf("expm(%s) = %v (%v), want %v", c.name, got, err, c.want)
		}
	}
	if _, err := Expm(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	if r, _ := Expm(FromRows([][]float64{{math.NaN(), 0}, {0, 1}})); !math.IsNaN(r.At(1, 1)) {
		t.Errorf("expm with NaN should be NaN-filled")
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range []int{1, 2, 5, 12, 30} {
		for _, scale := range []float64{0.01, 1, 6} {
			a := Scale(randMat(rng, n, n), scale/math.Sqrt(float64(n)))
			ea, _ := Expm(a)
			em, _ := Expm(Scale(a, -1))
			prod := mustMul(t, ea, em)
			if d := maxDiff(prod, Identity(n)); d > 1e-11*NormFro(ea)*NormFro(em) {
				t.Errorf("n=%d scale=%g: ||expm(A)expm(-A)-I|| = %g", n, scale, d)
			}
			// Compare with the eigendecomposition V*exp(D)/V.
			vals, v, _ := Eig(a)
			vd := v.Clone()
			for j, l := range vals {
				col := vd.col(j)
				for i := range col {
					col[i] *= cmplx.Exp(l)
				}
			}
			ref, info, _ := CRightDivide(vd, v)
			if d := cmaxDiff(ref, ea.ToComplex()); d > 1e-13*NormFro(ea)/info.RCond {
				t.Errorf("n=%d scale=%g: expm differs from V*exp(D)/V by %g", n, scale, d)
			}
			// det(expm(A)) = exp(trace(A))
			det, _ := Det(ea)
			tr, _ := Trace(a)
			if math.Abs(det-math.Exp(tr)) > 1e-9*math.Exp(tr)*float64(n) {
				t.Errorf("n=%d scale=%g: det(expm) = %g, exp(trace) = %g", n, scale, det, math.Exp(tr))
			}
		}
	}
	// Symmetric: expm(A) = V*exp(D)*V'.
	g := randMat(rng, 8, 8)
	s, _ := Add(g, g.T())
	vals, v, _ := SymEig(s)
	for i := range vals {
		vals[i] = math.Exp(vals[i])
	}
	es, _ := Expm(s)
	if d := maxDiff(es, mustMul(t, v, Diag(vals), v.T())); d > 1e-12*NormFro(es) {
		t.Errorf("symmetric expm off by %g", d)
	}
}

func TestCExpm(t *testing.T) {
	// exp(i*pi) = -1
	r, err := CExpm(CFromRows([][]complex128{{complex(0, math.Pi)}}))
	if err != nil || cmplx.Abs(r.At(0, 0)+1) > 1e-15 {
		t.Errorf("exp(i*pi) = %v (%v)", r.At(0, 0), err)
	}
	// exp(i*pi*[0 1;1 0]) = -I
	r, _ = CExpm(CFromRows([][]complex128{{0, complex(0, math.Pi)}, {complex(0, math.Pi), 0}}))
	if cmaxDiff(r, CFromRows([][]complex128{{-1, 0}, {0, -1}})) > 1e-14 {
		t.Errorf("exp(i*pi*X) = %v", r)
	}
	if r, _ = CExpm(NewC(2, 2)); cmaxDiff(r, CIdentity(2)) != 0 {
		t.Errorf("CExpm(0) = %v", r)
	}
	rng := rand.New(rand.NewSource(testSeed))
	a := randCMat(rng, 7, 7)
	ea, _ := CExpm(a)
	neg := a.Clone()
	for i := range neg.Data {
		neg.Data[i] = -neg.Data[i]
	}
	em, _ := CExpm(neg)
	if d := cmaxDiff(mustCMul(t, ea, em), CIdentity(7)); d > 1e-11*CNormFro(ea)*CNormFro(em) {
		t.Errorf("||expm(A)expm(-A)-I|| = %g", d)
	}
	// Agrees with the real kernel on real input.
	ra := randMat(rng, 6, 6)
	re, _ := Expm(ra)
	ce, _ := CExpm(ra.ToComplex())
	if d := cmaxDiff(ce, re.ToComplex()); d > 1e-12*NormFro(re) {
		t.Errorf("CExpm vs Expm differ by %g", d)
	}
}

func TestSqrtm(t *testing.T) {
	x, sing, err := Sqrtm(Diag([]float64{4, 9}))
	if err != nil || sing || !x.IsReal() || maxDiff(x.Real(), Diag([]float64{2, 3})) > 1e-15 {
		t.Errorf("sqrtm(diag(4,9)) = %v (%v)", x, err)
	}
	// sqrtm([7 10;15 22]) = [1 2;3 4]? No: [1 2;3 4]^2 = [7 10;15 22] but the
	// principal root has eigenvalues with positive real part; check X*X = A.
	a := FromRows([][]float64{{7, 10}, {15, 22}})
	x, _, _ = Sqrtm(a)
	if !x.IsReal() || maxDiff(mustMul(t, x.Real(), x.Real()), a) > 1e-13 {
		t.Errorf("sqrtm([7 10;15 22]) = %v", x)
	}
	if ev, _ := EigVals(x.Real()); real(ev[0]) <= 0 || real(ev[1]) <= 0 {
		t.Errorf("sqrtm is not the principal root: eig = %v", ev)
	}
	// Quarter turn: sqrtm of rotation by 90 degrees is rotation by 45 degrees.
	x, _, _ = Sqrtm(FromRows([][]float64{{0, -1}, {1, 0}}))
	h := math.Sqrt2 / 2
	if !x.IsReal() || maxDiff(x.Real(), FromRows([][]float64{{h, -h}, {h, h}})) > 1e-15 {
		t.Errorf("sqrtm(rot90) = %v", x)
	}
	// Negative eigenvalue: complex result.
	x, _, _ = Sqrtm(FromRows([][]float64{{-4}}))
	if cmplx.Abs(x.At(0, 0)-2i) > 1e-15 {
		t.Errorf("sqrtm(-4) = %v", x.At(0, 0))
	}
	x, _, _ = Sqrtm(Diag([]float64{-1, 4}))
	if cmaxDiff(x, CFromRows([][]complex128{{1i, 0}, {0, 2}})) > 1e-15 {
		t.Errorf("sqrtm(diag(-1,4)) = %v", x)
	}
	// Singular flag, and sqrtm(0) = 0.
	x, sing, _ = Sqrtm(New(2, 2))
	if !sing || CNormFro(x) != 0 {
		t.Errorf("sqrtm(zeros) = %v sing=%v", x, sing)
	}
	if x, _, err = Sqrtm(New(0, 0)); err != nil || x.Rows != 0 {
		t.Errorf("sqrtm([]) = %v (%v)", x, err)
	}
	if _, _, err = Sqrtm(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range []int{1, 3, 8, 20, 40} {
		g := randMat(rng, n+1, n)
		spd := mustMul(t, g.T(), g)
		x, _, err := Sqrtm(spd)
		if err != nil || !x.IsReal() {
			t.Fatalf("n=%d: %v", n, err)
		}
		xr := x.Real()
		if d := maxDiff(mustMul(t, xr, xr), spd); d > 1e-11*NormFro(spd) {
			t.Errorf("n=%d: SPD ||X*X-A|| = %g", n, d)
		}
		if d := maxDiff(xr, xr.T()); d > 1e-11*NormFro(xr) {
			t.Errorf("n=%d: sqrtm of SPD not symmetric (%g)", n, d)
		}
		// General real matrix: complex root in general.
		a := randMat(rng, n, n)
		cx, _, _ := Sqrtm(a)
		if d := cmaxDiff(mustCMul(t, cx, cx), a.ToComplex()); d > 1e-9*(1+NormFro(a)) {
			t.Errorf("n=%d: general ||X*X-A|| = %g", n, d)
		}
		ca := randCMat(rng, n, n)
		cx, _, _ = CSqrtm(ca)
		if d := cmaxDiff(mustCMul(t, cx, cx), ca); d > 1e-9*(1+CNormFro(ca)) {
			t.Errorf("n=%d: complex ||X*X-A|| = %g", n, d)
		}
	}
}

func TestLogm(t *testing.T) {
	l, err := Logm(Identity(3))
	if err != nil || CNormFro(l) != 0 {
		t.Errorf("logm(I) = %v (%v)", l, err)
	}
	l, _ = Logm(Diag([]float64{1, math.E, math.E * math.E}))
	if !l.IsReal() || maxDiff(l.Real(), Diag([]float64{0, 1, 2})) > 1e-15 {
		t.Errorf("logm(diag) = %v", l)
	}
	// logm([1 1;0 1]) = [0 1;0 0]
	l, _ = Logm(FromRows([][]float64{{1, 1}, {0, 1}}))
	if !l.IsReal() || maxDiff(l.Real(), FromRows([][]float64{{0, 1}, {0, 0}})) > 1e-14 {
		t.Errorf("logm(jordan) = %v", l)
	}
	// logm of a quarter turn is [0 -pi/2; pi/2 0].
	l, _ = Logm(FromRows([][]float64{{0, -1}, {1, 0}}))
	if !l.IsReal() || maxDiff(l.Real(), FromRows([][]float64{{0, -math.Pi / 2}, {math.Pi / 2, 0}})) > 1e-14 {
		t.Errorf("logm(rot90) = %v", l)
	}
	l, _ = Logm(FromRows([][]float64{{-1}}))
	if cmplx.Abs(l.At(0, 0)-complex(0, math.Pi)) > 1e-15 {
		t.Errorf("logm(-1) = %v", l.At(0, 0))
	}
	if _, err = Logm(New(2, 2)); !errors.Is(err, ErrSingular) {
		t.Errorf("logm(zeros): want ErrSingular, got %v", err)
	}
	if _, err = Logm(New(2, 3)); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range []int{1, 2, 5, 12, 25} {
		// logm(expm(A)) = A when the eigenvalues of A have |imag| < pi.
		a := Scale(randMat(rng, n, n), 0.5/math.Sqrt(float64(n)))
		ea, _ := Expm(a)
		l, err := Logm(ea)
		if err != nil || !l.IsReal() {
			t.Fatalf("n=%d: %v real=%v", n, err, l != nil && l.IsReal())
		}
		if d := maxDiff(l.Real(), a); d > 1e-11 {
			t.Errorf("n=%d: ||logm(expm(A))-A|| = %g", n, d)
		}
		// expm(logm(B)) = B for SPD B with a wide spectrum.
		g := randMat(rng, n+2, n)
		b := mustMul(t, g.T(), g)
		lb, _ := Logm(b)
		eb, _ := Expm(lb.Real())
		if d := maxDiff(eb, b); !lb.IsReal() || d > 1e-10*NormFro(b) {
			t.Errorf("n=%d: ||expm(logm(B))-B|| = %g", n, d)
		}
		// Complex round trip.
		c := randCMat(rng, n, n)
		lc, err := CLogm(c)
		if err != nil {
			t.Fatal(err)
		}
		ec, _ := CExpm(lc)
		if d := cmaxDiff(ec, c); d > 1e-9*(1+CNormFro(c)) {
			t.Errorf("n=%d: complex ||expm(logm(C))-C|| = %g", n, d)
		}
	}
}

func TestMatrixPower(t *testing.T) {
	j := FromRows([][]float64{{1, 1}, {0, 1}})
	ints := []struct {
		p    int
		want *Mat
	}{
		{0, Identity(2)}, {1, j}, {2, FromRows([][]float64{{1, 2}, {0, 1}})},
		{5, FromRows([][]float64{{1, 5}, {0, 1}})}, {-1, FromRows([][]float64{{1, -1}, {0, 1}})},
		{-3, FromRows([][]float64{{1, -3}, {0, 1}})}, {10, FromRows([][]float64{{1, 10}, {0, 1}})},
	}
	for _, c := range ints {
		got, rc, err := MatrixPowerInt(j, c.p)
		if err != nil || maxDiff(got, c.want) > 1e-15 || rc <= 0 {
			t.Errorf("J^%d = %v (%v)", c.p, got, err)
		}
		re, cx, _, err := MatrixPower(j, float64(c.p))
		if err != nil || cx != nil || maxDiff(re, c.want) > 1e-15 {
			t.Errorf("MatrixPower(J,%d) = %v (%v)", c.p, re, err)
		}
	}
	// [1 2;3 4]^3 = [37 54;81 118]
	got, _, _ := MatrixPowerInt(FromRows([][]float64{{1, 2}, {3, 4}}), 3)
	if maxDiff(got, FromRows([][]float64{{37, 54}, {81, 118}})) != 0 {
		t.Errorf("[1 2;3 4]^3 = %v", got)
	}
	// Singular ^-1: Inf with rcond 0.
	got, rc, _ := MatrixPowerInt(FromRows([][]float64{{1, 2}, {2, 4}}), -1)
	if rc != 0 || !math.IsInf(got.At(0, 0), 1) {
		t.Errorf("singular^-1 = %v rc=%g", got, rc)
	}
	if got, _, _ = MatrixPowerInt(New(0, 0), 3); got.Rows != 0 {
		t.Errorf("[]^3 = %v", got)
	}
	if _, _, _, err := MatrixPower(New(2, 3), 2); !errors.Is(err, ErrNotSquare) {
		t.Errorf("want ErrNotSquare, got %v", err)
	}
	// Fractional: [4 0;0 9]^0.5 = [2 0;0 3]; (-8)^(1/3) is complex (principal).
	_, cx, _, err := MatrixPower(Diag([]float64{4, 9}), 0.5)
	if err != nil || !cx.IsReal() || maxDiff(cx.Real(), Diag([]float64{2, 3})) > 1e-14 {
		t.Errorf("diag(4,9)^0.5 = %v (%v)", cx, err)
	}
	_, cx, _, _ = MatrixPower(FromRows([][]float64{{-8}}), 1.0/3)
	if cmplx.Abs(cx.At(0, 0)-complex(1, math.Sqrt(3))) > 1e-14 {
		t.Errorf("(-8)^(1/3) = %v", cx.At(0, 0))
	}
	rng := rand.New(rand.NewSource(testSeed))
	for _, n := range []int{2, 5, 11} {
		g := randMat(rng, n+1, n)
		spd := mustMul(t, g.T(), g)
		_, h, _, _ := MatrixPower(spd, 0.5)
		if !h.IsReal() || maxDiff(mustMul(t, h.Real(), h.Real()), spd) > 1e-10*NormFro(spd) {
			t.Errorf("n=%d: (A^0.5)^2 != A", n)
		}
		// A^1.5 * A^-1.5 = I for a general matrix (complex intermediate).
		a := randMat(rng, n, n)
		_, p1, _, _ := MatrixPower(a, 1.5)
		_, p2, _, _ := MatrixPower(a, -1.5)
		if d := cmaxDiff(mustCMul(t, p1, p2), CIdentity(n)); d > 1e-7 {
			t.Errorf("n=%d: A^1.5*A^-1.5 off by %g", n, d)
		}
		// Integer powers: A^3 * A^-3 = I, and A^2 = A*A.
		p3, _, _ := MatrixPowerInt(a, 3)
		m3, rc, _ := MatrixPowerInt(a, -3)
		if d := maxDiff(mustMul(t, p3, m3), Identity(n)); d > 1e-8/rc {
			t.Errorf("n=%d: A^3*A^-3 off by %g", n, d)
		}
		ca := randCMat(rng, n, n)
		c2, _, _ := CMatrixPowerInt(ca, 2)
		cm, _, _ := CMatrixPowerInt(ca, -2)
		if cmaxDiff(c2, mustCMul(t, ca, ca)) != 0 || cmaxDiff(mustCMul(t, c2, cm), CIdentity(n)) > 1e-7 {
			t.Errorf("n=%d: complex integer power wrong", n)
		}
	}
	if c0, _, _ := CMatrixPowerInt(NewC(3, 3), 0); cmaxDiff(c0, CIdentity(3)) != 0 {
		t.Errorf("complex A^0 != I")
	}
}
