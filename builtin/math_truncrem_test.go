package builtin

import (
	"math"
	"testing"
)

// mathTruncRem is bit-identical to math.Mod on integer-valued arguments.
func TestMathTruncRemMatchesMathMod(t *testing.T) {
	vals := []float64{0, math.Copysign(0, -1), 1, -1, 2, -2, 7, -7, 13, -13, 1e15, -1e15 + 1, 3e17, -4.5e18, 1 << 61, 1 << 62, 1 << 63, 9007199254740993 - 1}
	for _, x := range vals {
		for _, y := range vals {
			if y == 0 {
				continue
			}
			want, got := math.Mod(x, y), mathTruncRem(x, y)
			if math.Float64bits(want) != math.Float64bits(got) {
				t.Fatalf("mathTruncRem(%v, %v) = %v, math.Mod = %v", x, y, got, want)
			}
		}
	}
}
