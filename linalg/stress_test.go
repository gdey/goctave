package linalg

import (
	"math"
	"math/cmplx"
	"math/rand"
	"testing"
)

// cyclic returns the n-by-n cyclic shift, whose eigenvalues are the n-th
// roots of unity. Unshifted (and plain double-shift) QR stagnates on it, so
// it exercises the exceptional shifts.
func cyclic(n int) *Mat {
	c := New(n, n)
	for i := 0; i < n; i++ {
		c.Set((i+1)%n, i, 1)
	}
	return c
}

func TestEigStress(t *testing.T) {
	rng := rand.New(rand.NewSource(testSeed + 1))
	for _, n := range []int{2, 3, 4, 5, 8, 16, 33} {
		c := cyclic(n)
		want := make([]complex128, n)
		for k := range want {
			want[k] = cmplx.Rect(1, 2*math.Pi*float64(k)/float64(n))
		}
		vals, v, err := Eig(c)
		if err != nil {
			t.Fatalf("cyclic(%d): %v", n, err)
		}
		if d := matchSpectrum(vals, want); d > 1e-12 {
			t.Errorf("cyclic(%d): spectrum off by %g", n, d)
		}
		if d := eigResidual(t, c, vals, v); d > 1e-12 {
			t.Errorf("cyclic(%d): residual %g", n, d)
		}
		cv, cvec, err := CEig(c.ToComplex())
		if err != nil || matchSpectrum(cv, want) > 1e-12 || cEigResidual(t, c.ToComplex(), cv, cvec) > 1e-12 {
			t.Errorf("cyclic(%d) complex: err=%v", n, err)
		}
		// Random permutation matrix.
		p := New(n, n)
		for i, j := range rng.Perm(n) {
			p.Set(i, j, 1)
		}
		vals, v, err = Eig(p)
		if err != nil || eigResidual(t, p, vals, v) > 1e-12 {
			t.Errorf("perm(%d): err=%v", n, err)
		}
		for _, l := range vals {
			if math.Abs(cmplx.Abs(l)-1) > 1e-12 {
				t.Errorf("perm(%d): eigenvalue %v not on the unit circle", n, l)
			}
		}
	}
	kinds := []struct {
		name string
		gen  func(n int) *Mat
	}{
		{"integer", func(n int) *Mat {
			a := New(n, n)
			for i := range a.Data {
				a.Data[i] = float64(rng.Intn(7) - 3)
			}
			return a
		}},
		{"sparse", func(n int) *Mat {
			a := New(n, n)
			for i := range a.Data {
				if rng.Intn(4) == 0 {
					a.Data[i] = rng.NormFloat64()
				}
			}
			return a
		}},
		{"graded", func(n int) *Mat {
			a := randMat(rng, n, n)
			for j := 0; j < n; j++ {
				for i := 0; i < n; i++ {
					a.Data[i+j*n] *= math.Pow(10, float64(i-j)/2)
				}
			}
			return a
		}},
		{"skew", func(n int) *Mat {
			g := randMat(rng, n, n)
			a, _ := Sub(g, g.T())
			return a
		}},
		{"orthogonal", func(n int) *Mat {
			q, _, _ := QR(randMat(rng, n, n), false)
			return q
		}},
		{"rank1", func(n int) *Mat {
			return mul(randMat(rng, n, 1), randMat(rng, 1, n))
		}},
		{"triangular", func(n int) *Mat {
			a := randMat(rng, n, n)
			for j := 0; j < n; j++ {
				for i := j + 1; i < n; i++ {
					a.Data[i+j*n] = 0
				}
			}
			return a
		}},
	}
	for _, k := range kinds {
		for _, n := range []int{1, 2, 3, 6, 11, 24, 47} {
			for rep := 0; rep < 4; rep++ {
				a := k.gen(n)
				vals, v, err := Eig(a)
				if err != nil {
					t.Fatalf("%s n=%d: %v", k.name, n, err)
				}
				tol := tolFor(a, 200)
				if d := eigResidual(t, a, vals, v); d > tol {
					t.Errorf("%s n=%d: ||AV-VD|| = %g (tol %g)", k.name, n, d, tol)
				}
				tt, z, err := Schur(a)
				if err != nil {
					t.Fatalf("%s n=%d: Schur: %v", k.name, n, err)
				}
				if d := maxDiff(mustMul(t, z, tt, z.T()), a); d > tol {
					t.Errorf("%s n=%d: ||ZTZ'-A|| = %g", k.name, n, d)
				}
				u, s, vv, err := SVD(a, false)
				if err != nil {
					t.Fatalf("%s n=%d: SVD: %v", k.name, n, err)
				}
				if d := maxDiff(mustMul(t, u, Diag(s), vv.T()), a); d > tol {
					t.Errorf("%s n=%d: ||USV'-A|| = %g", k.name, n, d)
				}
				checkOrthonormal(t, k.name+" U", u)
				checkOrthonormal(t, k.name+" V", vv)
				sym, _ := Add(a, a.T())
				ev, q, err := SymEig(sym)
				if err != nil {
					t.Fatalf("%s n=%d: SymEig: %v", k.name, n, err)
				}
				if d := maxDiff(mustMul(t, sym, q), mustMul(t, q, Diag(ev))); d > tolFor(sym, 100) {
					t.Errorf("%s n=%d: symmetric residual %g", k.name, n, d)
				}
				checkOrthonormal(t, k.name+" Q", q)
			}
		}
	}
	// Orthogonal matrices have singular values 1 and eigenvalues on the unit circle.
	q, _, _ := QR(randMat(rng, 30, 30), false)
	s, _ := SingularValues(q)
	vals, _ := EigVals(q)
	for i := range s {
		if math.Abs(s[i]-1) > 1e-13 || math.Abs(cmplx.Abs(vals[i])-1) > 1e-12 {
			t.Errorf("orthogonal: s=%g |lambda|=%g", s[i], cmplx.Abs(vals[i]))
		}
	}
	// Larger sizes once.
	for _, n := range []int{100, 150} {
		a := randMat(rng, n, n)
		vals, v, err := Eig(a)
		if err != nil || eigResidual(t, a, vals, v) > tolFor(a, 200) {
			t.Errorf("n=%d: general eig failed (%v)", n, err)
		}
		u, s, vv, err := SVD(a, true)
		if err != nil || maxDiff(mustMul(t, u, Diag(s), vv.T()), a) > tolFor(a, 100) {
			t.Errorf("n=%d: SVD failed (%v)", n, err)
		}
	}
}

func benchMat(n int) *Mat {
	return randMat(rand.New(rand.NewSource(testSeed)), n, n)
}

// benchSizes runs f at n = 100 and 200 under both backends; the
// sub-benchmark names are <backend>/n=<n>.
func benchSizes(b *testing.B, f func(b *testing.B, a *Mat)) {
	for _, be := range []Backend{BackendGonum, BackendNative} {
		for _, n := range []int{100, 200} {
			a := benchMat(n)
			b.Run(be.String()+"/n="+string(rune('0'+n/100))+"00", func(b *testing.B) {
				defer UseBackend(UseBackend(be))
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					f(b, a)
				}
			})
		}
	}
}

func BenchmarkMul(b *testing.B) {
	benchSizes(b, func(b *testing.B, a *Mat) {
		if _, err := Mul(a, a); err != nil {
			b.Fatal(err)
		}
	})
}

func BenchmarkSolve(b *testing.B) {
	benchSizes(b, func(b *testing.B, a *Mat) {
		rhs := New(a.Rows, 1)
		rhs.Data[0] = 1
		if _, _, _, err := Solve(a, rhs); err != nil {
			b.Fatal(err)
		}
	})
}

func BenchmarkEig(b *testing.B) {
	benchSizes(b, func(b *testing.B, a *Mat) {
		if _, _, err := Eig(a); err != nil {
			b.Fatal(err)
		}
	})
}

func BenchmarkSymEig(b *testing.B) {
	benchSizes(b, func(b *testing.B, a *Mat) {
		s, _ := Add(a, a.T())
		if _, _, err := SymEig(s); err != nil {
			b.Fatal(err)
		}
	})
}

func BenchmarkSVD(b *testing.B) {
	benchSizes(b, func(b *testing.B, a *Mat) {
		if _, _, _, err := SVD(a, false); err != nil {
			b.Fatal(err)
		}
	})
}

func BenchmarkQR(b *testing.B) {
	benchSizes(b, func(b *testing.B, a *Mat) {
		if _, _, err := QR(a, false); err != nil {
			b.Fatal(err)
		}
	})
}
