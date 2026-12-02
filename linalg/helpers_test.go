package linalg

import (
	"math"
	"math/cmplx"
	"math/rand"
	"testing"
)

const testSeed = 20240607

func randMat(rng *rand.Rand, m, n int) *Mat {
	a := New(m, n)
	for i := range a.Data {
		a.Data[i] = rng.NormFloat64()
	}
	return a
}

func randCMat(rng *rand.Rand, m, n int) *CMat {
	a := NewC(m, n)
	for i := range a.Data {
		a.Data[i] = complex(rng.NormFloat64(), rng.NormFloat64())
	}
	return a
}

func magic3() *Mat { return FromRows([][]float64{{8, 1, 6}, {3, 5, 7}, {4, 9, 2}}) }

func magic4() *Mat {
	return FromRows([][]float64{{16, 2, 3, 13}, {5, 11, 10, 8}, {9, 7, 6, 12}, {4, 14, 15, 1}})
}

func hilbert(n int) *Mat {
	h := New(n, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			h.Set(i, j, 1/float64(i+j+1))
		}
	}
	return h
}

// maxDiff returns max |a-b| (Inf on shape mismatch).
func maxDiff(a, b *Mat) float64 {
	if a.Rows != b.Rows || a.Cols != b.Cols {
		return math.Inf(1)
	}
	d := 0.0
	for i := range a.Data {
		v := math.Abs(a.Data[i] - b.Data[i])
		if v > d || v != v {
			d = v
		}
	}
	return d
}

func cmaxDiff(a, b *CMat) float64 {
	if a.Rows != b.Rows || a.Cols != b.Cols {
		return math.Inf(1)
	}
	d := 0.0
	for i := range a.Data {
		v := cmplx.Abs(a.Data[i] - b.Data[i])
		if v > d || v != v {
			d = v
		}
	}
	return d
}

func mustMul(t *testing.T, ms ...*Mat) *Mat {
	t.Helper()
	r := ms[0]
	for _, m := range ms[1:] {
		var err error
		if r, err = Mul(r, m); err != nil {
			t.Fatalf("Mul: %v", err)
		}
	}
	return r
}

func mustCMul(t *testing.T, ms ...*CMat) *CMat {
	t.Helper()
	r := ms[0]
	for _, m := range ms[1:] {
		var err error
		if r, err = CMul(r, m); err != nil {
			t.Fatalf("CMul: %v", err)
		}
	}
	return r
}

// tolFor returns c * max(m,n) * eps * max(norm, tiny).
func tolFor(a *Mat, c float64) float64 {
	return c * float64(max(a.Rows, a.Cols, 1)) * Eps * math.Max(NormFro(a), 1e-300)
}

func checkOrthonormal(t *testing.T, name string, q *Mat) {
	t.Helper()
	g := mustMul(t, q.T(), q)
	if d := maxDiff(g, Identity(q.Cols)); d > 50*float64(max(q.Rows, 1))*Eps {
		t.Errorf("%s: columns not orthonormal, max deviation %g", name, d)
	}
}

func checkUnitary(t *testing.T, name string, q *CMat) {
	t.Helper()
	g := mustCMul(t, q.ConjT(), q)
	if d := cmaxDiff(g, CIdentity(q.Cols)); d > 100*float64(max(q.Rows, 1))*Eps {
		t.Errorf("%s: columns not orthonormal, max deviation %g", name, d)
	}
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// testSizes are the matrix orders used by the property tests.
var testSizes = []int{1, 2, 3, 4, 5, 6, 7, 8, 10, 13, 16, 21, 30, 41, 60}

// matchSpectrum reports the largest distance in a greedy matching of two
// eigenvalue multisets.
func matchSpectrum(got, want []complex128) float64 {
	if len(got) != len(want) {
		return math.Inf(1)
	}
	used := make([]bool, len(got))
	worst := 0.0
	for _, w := range want {
		best, bi := math.Inf(1), -1
		for i, g := range got {
			if !used[i] {
				if d := cmplx.Abs(g - w); d < best {
					best, bi = d, i
				}
			}
		}
		used[bi] = true
		worst = math.Max(worst, best)
	}
	return worst
}
