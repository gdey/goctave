package linalg

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"gonum.org/v1/gonum/blas"
	blasgonum "gonum.org/v1/gonum/blas/gonum"
)

func randSlice(r *rand.Rand, n int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = r.Float64()*2 - 1
	}
	return s
}

func closeSlices(t *testing.T, what string, got, want []float64) {
	t.Helper()
	for i := range want {
		tol := 1e-12 * (1 + math.Abs(want[i]))
		if math.Abs(got[i]-want[i]) > tol || math.IsNaN(got[i]) != math.IsNaN(want[i]) {
			t.Fatalf("%s: element %d = %v, gonum %v", what, i, got[i], want[i])
		}
	}
}

// fastBLAS gives gonum's results (up to rounding) for every transpose
// combination, shape and scaling, including padded leading dimensions.
func TestFastBLASMatchesGonum(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var g blasgonum.Implementation
	var f fastBLAS
	trans := []blas.Transpose{blas.NoTrans, blas.Trans, blas.ConjTrans}
	sizes := []int{0, 1, 3, 4, 5, 8, 13}
	scal := [][2]float64{{1, 0}, {1, 1}, {-0.5, 2}, {0, 1}, {0, 0.5}, {2.5, -1}}
	for _, tA := range trans {
		for _, tB := range trans {
			for _, m := range sizes {
				for _, n := range sizes {
					for _, k := range sizes {
						for si, ab := range scal {
							pad := (m + n + k + si) % 3
							ar, ac := m, k
							if isTrans(tA) {
								ar, ac = k, m
							}
							br, bc := k, n
							if isTrans(tB) {
								br, bc = n, k
							}
							lda, ldb, ldc := max(1, ac)+pad, max(1, bc)+pad, max(1, n)+pad
							a := randSlice(r, max(1, ar)*lda)
							b := randSlice(r, max(1, br)*ldb)
							c0 := randSlice(r, max(1, m)*ldc)
							c1, c2 := append([]float64(nil), c0...), append([]float64(nil), c0...)
							g.Dgemm(tA, tB, m, n, k, ab[0], a, lda, b, ldb, ab[1], c1, ldc)
							f.Dgemm(tA, tB, m, n, k, ab[0], a, lda, b, ldb, ab[1], c2, ldc)
							closeSlices(t, fmt.Sprintf("Dgemm %c%c m=%d n=%d k=%d alpha=%v beta=%v", tA, tB, m, n, k, ab[0], ab[1]), c2, c1)
						}
					}
				}
			}
		}
	}
	for _, tA := range trans {
		for _, m := range sizes {
			for _, n := range sizes {
				for si, ab := range scal {
					lda := max(1, n) + si%2
					a := randSlice(r, max(1, m)*lda)
					lx, ly := n, m
					if isTrans(tA) {
						lx, ly = m, n
					}
					x := randSlice(r, lx)
					y0 := randSlice(r, ly)
					y1, y2 := append([]float64(nil), y0...), append([]float64(nil), y0...)
					g.Dgemv(tA, m, n, ab[0], a, lda, x, 1, ab[1], y1, 1)
					f.Dgemv(tA, m, n, ab[0], a, lda, x, 1, ab[1], y2, 1)
					closeSlices(t, fmt.Sprintf("Dgemv %c m=%d n=%d alpha=%v beta=%v", tA, m, n, ab[0], ab[1]), y2, y1)
				}
			}
		}
	}
}

// beta = 0 clears C and y even where they hold NaN, as BLAS requires.
func TestFastBLASBetaZeroClearsNaN(t *testing.T) {
	var f fastBLAS
	c := []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN()}
	f.Dgemm(blas.NoTrans, blas.NoTrans, 2, 2, 1, 1, []float64{1, 2}, 1, []float64{3, 4}, 2, 0, c, 2)
	closeSlices(t, "Dgemm beta=0", c, []float64{3, 4, 6, 8})
	y := []float64{math.NaN(), math.NaN()}
	f.Dgemv(blas.NoTrans, 2, 1, 1, []float64{1, 2}, 1, []float64{3}, 1, 0, y, 1)
	closeSlices(t, "Dgemv beta=0", y, []float64{3, 6})
}

// Strided vectors (positive and negative increments) give gonum's results.
func TestFastBLASStridedDgemv(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	var g blasgonum.Implementation
	var f fastBLAS
	for _, tA := range []blas.Transpose{blas.NoTrans, blas.Trans} {
		for _, incs := range [][2]int{{2, 1}, {1, 3}, {-1, 1}, {1, -2}, {-3, -1}, {4, 5}} {
			for _, mn := range [][2]int{{1, 1}, {5, 3}, {3, 7}, {9, 9}} {
				m, n := mn[0], mn[1]
				lx, ly := n, m
				if isTrans(tA) {
					lx, ly = m, n
				}
				a := randSlice(r, m*n)
				x := randSlice(r, 1+(lx-1)*abs(incs[0]))
				y0 := randSlice(r, 1+(ly-1)*abs(incs[1]))
				y1, y2 := append([]float64(nil), y0...), append([]float64(nil), y0...)
				g.Dgemv(tA, m, n, 0.7, a, n, x, incs[0], -1.5, y1, incs[1])
				f.Dgemv(tA, m, n, 0.7, a, n, x, incs[0], -1.5, y2, incs[1])
				closeSlices(t, fmt.Sprintf("Dgemv %c m=%d n=%d inc=%v", tA, m, n, incs), y2, y1)
			}
		}
	}
}

// Invalid arguments go to gonum: same panics.
func TestFastBLASDelegates(t *testing.T) {
	var g blasgonum.Implementation
	var f fastBLAS
	a := []float64{1, 2, 3, 4, 5, 6}
	x := []float64{1, 0, 2, 0, 3}
	y1 := []float64{1, 1, 1, 1}
	panicMsg := func(fn func()) (msg any) {
		defer func() { msg = recover() }()
		fn()
		return nil
	}
	cases := []func(blas.Float64){
		func(b blas.Float64) { b.Dgemm(blas.NoTrans, blas.NoTrans, -1, 1, 1, 1, a, 1, a, 1, 0, a, 1) },
		func(b blas.Float64) { b.Dgemm(blas.NoTrans, blas.NoTrans, 2, 2, 2, 1, a[:1], 2, a, 2, 0, a, 2) },
		func(b blas.Float64) { b.Dgemm('x', blas.NoTrans, 1, 1, 1, 1, a, 1, a, 1, 0, a, 1) },
		func(b blas.Float64) { b.Dgemv(blas.NoTrans, 2, 3, 1, a, 2, x, 1, 0, y1, 1) },
		func(b blas.Float64) { b.Dgemv(blas.NoTrans, 2, 3, 1, a, 3, x, 0, 0, y1, 1) },
		func(b blas.Float64) { b.Dgemv(blas.NoTrans, 2, 3, 1, a, 3, x[:2], 2, 0, y1, 1) },
	}
	for i, fn := range cases {
		want, got := panicMsg(func() { fn(g) }), panicMsg(func() { fn(f) })
		if want == nil || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("case %d: panic %v, gonum %v", i, got, want)
		}
	}
}

func benchGemm(b *testing.B, impl blas.Float64, tA, tB blas.Transpose) {
	const n = 200
	r := rand.New(rand.NewSource(1))
	x, y, c := randSlice(r, n*n), randSlice(r, n*n), make([]float64, n*n)
	b.ResetTimer()
	for range b.N {
		impl.Dgemm(tA, tB, n, n, n, 1, x, n, y, n, 0, c, n)
	}
}

func BenchmarkGemmGonumNN(b *testing.B) {
	benchGemm(b, blasgonum.Implementation{}, blas.NoTrans, blas.NoTrans)
}
func BenchmarkGemmFastNN(b *testing.B) { benchGemm(b, fastBLAS{}, blas.NoTrans, blas.NoTrans) }
func BenchmarkGemmGonumNT(b *testing.B) {
	benchGemm(b, blasgonum.Implementation{}, blas.NoTrans, blas.Trans)
}
func BenchmarkGemmFastNT(b *testing.B) { benchGemm(b, fastBLAS{}, blas.NoTrans, blas.Trans) }
func BenchmarkGemmGonumTN(b *testing.B) {
	benchGemm(b, blasgonum.Implementation{}, blas.Trans, blas.NoTrans)
}
func BenchmarkGemmFastTN(b *testing.B) { benchGemm(b, fastBLAS{}, blas.Trans, blas.NoTrans) }

func benchGemv(b *testing.B, impl blas.Float64, tA blas.Transpose) {
	const n = 500
	r := rand.New(rand.NewSource(1))
	a, x, y := randSlice(r, n*n), randSlice(r, n), make([]float64, n)
	b.ResetTimer()
	for range b.N {
		impl.Dgemv(tA, n, n, 1, a, n, x, 1, 0, y, 1)
	}
}

func BenchmarkGemvGonumN(b *testing.B) { benchGemv(b, blasgonum.Implementation{}, blas.NoTrans) }
func BenchmarkGemvFastN(b *testing.B)  { benchGemv(b, fastBLAS{}, blas.NoTrans) }
func BenchmarkGemvGonumT(b *testing.B) { benchGemv(b, blasgonum.Implementation{}, blas.Trans) }
func BenchmarkGemvFastT(b *testing.B)  { benchGemv(b, fastBLAS{}, blas.Trans) }
