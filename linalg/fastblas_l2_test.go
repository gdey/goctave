package linalg

import (
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"testing"

	"gonum.org/v1/gonum/blas"
	blasgonum "gonum.org/v1/gonum/blas/gonum"
)

// sameOrClose requires bitwise equality where the compiler cannot fuse
// multiply-adds differently from gonum's own loops (amd64, wasm), and
// closeness elsewhere. NaNs must match in position.
func sameOrClose(t *testing.T, what string, got, want []float64) {
	t.Helper()
	exact := runtime.GOARCH == "amd64" || runtime.GOARCH == "wasm" || runtime.GOARCH == "386"
	for i := range want {
		g, w := got[i], want[i]
		if math.IsNaN(g) || math.IsNaN(w) {
			if math.IsNaN(g) != math.IsNaN(w) {
				t.Fatalf("%s: [%d] got %v want %v", what, i, g, w)
			}
			continue
		}
		if exact && g != w {
			t.Fatalf("%s: [%d] got %v want %v (exactly)", what, i, g, w)
		}
		if !exact && math.Abs(g-w) > 1e-12*(1+math.Abs(w)) {
			t.Fatalf("%s: [%d] got %v want %v", what, i, g, w)
		}
	}
}

// sparsify zeroes some entries and plants Inf/NaN in others, so the
// skipping of zero coefficients is exercised.
func sparsify(r *rand.Rand, s []float64, special bool) {
	for i := range s {
		switch p := r.Intn(10); {
		case p < 3:
			s[i] = 0
		case special && p == 3 && r.Intn(8) == 0:
			s[i] = math.Inf(1)
		case special && p == 4 && r.Intn(8) == 0:
			s[i] = math.NaN()
		}
	}
}

func TestFastDgerMatchesGonum(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	var g blasgonum.Implementation
	for _, m := range []int{0, 1, 3, 4, 5, 9, 17} {
		for _, n := range []int{0, 1, 2, 7, 16} {
			for _, incX := range []int{1, 3, -1} {
				for _, alpha := range []float64{0, 1, -0.75} {
					lda := n + r.Intn(3)
					a := randSlice(r, max(1, lda*m))
					x := randSlice(r, max(1, m*abs(incX)))
					y := randSlice(r, max(1, n))
					sparsify(r, x, true)
					want := append([]float64(nil), a...)
					g.Dger(m, n, alpha, x, incX, y, 1, want, max(1, lda))
					got := append([]float64(nil), a...)
					fastBLAS{}.Dger(m, n, alpha, x, incX, y, 1, got, max(1, lda))
					sameOrClose(t, fmt.Sprintf("Dger m=%d n=%d incX=%d alpha=%v", m, n, incX, alpha), got, want)
				}
			}
		}
	}
}

func TestFastDtrsmMatchesGonum(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	var g blasgonum.Implementation
	for _, side := range []blas.Side{blas.Left, blas.Right} {
		for _, ul := range []blas.Uplo{blas.Lower, blas.Upper} {
			for _, tA := range []blas.Transpose{blas.NoTrans, blas.Trans} {
				for _, d := range []blas.Diag{blas.Unit, blas.NonUnit} {
					for _, m := range []int{0, 1, 3, 4, 5, 9, 23} {
						for _, n := range []int{0, 1, 2, 6} {
							for _, alpha := range []float64{0, 1, 2.5} {
								k := m
								if side == blas.Right {
									k = n
								}
								lda := max(1, k+r.Intn(2))
								ldb := max(1, n+r.Intn(2))
								a := randSlice(r, max(1, lda*k))
								for i := 0; i < k; i++ {
									a[i*lda+i] += 4 // well conditioned
								}
								sparsify(r, a, false)
								for i := 0; i < k; i++ {
									if a[i*lda+i] == 0 {
										a[i*lda+i] = 3
									}
								}
								b := randSlice(r, max(1, ldb*m))
								sparsify(r, b, true)
								want := append([]float64(nil), b...)
								g.Dtrsm(side, ul, tA, d, m, n, alpha, a, lda, want, ldb)
								got := append([]float64(nil), b...)
								fastBLAS{}.Dtrsm(side, ul, tA, d, m, n, alpha, a, lda, got, ldb)
								sameOrClose(t, fmt.Sprintf("Dtrsm %c %c %c %c m=%d n=%d alpha=%v", side, ul, tA, d, m, n, alpha), got, want)
							}
						}
					}
				}
			}
		}
	}
}

func TestFastDtrsmDgerDelegateInvalid(t *testing.T) {
	for name, fn := range map[string]func(blas.Float64){
		"Dger short a": func(i blas.Float64) { i.Dger(2, 2, 1, []float64{1, 1}, 1, []float64{1, 1}, 1, []float64{1}, 2) },
		"Dtrsm bad lda": func(i blas.Float64) {
			i.Dtrsm(blas.Left, blas.Lower, blas.NoTrans, blas.Unit, 3, 1, 1, make([]float64, 9), 1, make([]float64, 3), 1)
		},
	} {
		panics := func(i blas.Float64) (p bool) {
			defer func() { p = recover() != nil }()
			fn(i)
			return
		}
		if panics(blasgonum.Implementation{}) != panics(fastBLAS{}) {
			t.Errorf("%s: fastBLAS and gonum disagree on panicking", name)
		}
	}
}
