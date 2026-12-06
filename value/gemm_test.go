package value

import (
	"math"
	"testing"
)

func TestGemmColumnsMatchesAxpy(t *testing.T) {
	for _, sz := range [][3]int{{1, 1, 1}, {3, 5, 7}, {8, 4, 4}, {37, 29, 41}, {64, 64, 9}} {
		m, k, n := sz[0], sz[1], sz[2]
		a, b := make([]float64, m*k), make([]float64, k*n)
		for i := range a {
			a[i] = float64((i*7919)%101)/13 - 3
		}
		for i := range b {
			b[i] = float64((i*104729)%97)/7 - 6
		}
		want := make([]float64, m*n)
		for j := 0; j < n; j++ {
			for p := 0; p < k; p++ {
				axpy(want[j*m:(j+1)*m], a[p*m:(p+1)*m], b[p+j*k], GemmFused(k))
			}
		}
		got := make([]float64, m*n)
		for j := 0; j < n; j += 3 { // uneven chunks exercise the remainder path
			GemmColumns(got, a, b, m, k, n, j, min(j+3, n))
		}
		for i := range want {
			if math.Float64bits(want[i]) != math.Float64bits(got[i]) {
				t.Fatalf("%v: element %d: %v != %v", sz, i, got[i], want[i])
			}
		}
	}
}

// Range elements equal the fused base + i*step on every platform: the
// shortcut for exact products must not change any result.
func TestRangeElemMatchesFMA(t *testing.T) {
	for _, base := range []float64{0, -1, 0.1, 1e15, -2.5} {
		for _, step := range []float64{1, -3, 0.1, 1e-7, 7, 1e10} {
			for _, i := range []int{1, 2, 10, 11, 1000, 1 << 20, 1 << 40} {
				want := math.FMA(float64(i), step, base)
				if got := RangeElem(base, step, i); math.Float64bits(got) != math.Float64bits(want) {
					t.Fatalf("RangeElem(%v, %v, %d) = %v, want %v", base, step, i, got, want)
				}
			}
		}
	}
}
