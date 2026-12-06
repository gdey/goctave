package value

import (
	"math"
	"testing"
)

// The scalar fast path of Binary must give exactly what the general path
// gives (class, dims, bits) for every covered operator and edge value.
func TestScalarBinaryMatchesGeneral(t *testing.T) {
	vals := []float64{0, math.Copysign(0, -1), 1, -2.5, 3, 1e308, -1e-320, math.Inf(1), math.Inf(-1), math.NaN(), math.Float64frombits(naDoubleBits)}
	ops := []Op{OpAdd, OpSub, OpMul, OpElMul, OpDiv, OpElDiv, OpLt, OpLe, OpGt, OpGe, OpEq, OpNe}
	for _, op := range ops {
		for _, p := range vals {
			for _, q := range vals {
				fast := scalarBinary(op, Scalar(p), Scalar(q))
				if fast == nil {
					t.Fatalf("%v not covered", op)
				}
				// The general path, bypassing the fast path.
				slow, err := binary(op, newArray(Double, []int{1, 1}, vec[float64]{p}), newArray(Double, []int{1, 1}, vec[float64]{q}))
				if err != nil {
					t.Fatal(err)
				}
				s := slow.(*Array)
				if s.class != fast.class || !dimsEqual(s.dims, fast.dims) {
					t.Fatalf("%v(%v,%v): class/dims %v %v vs %v %v", op, p, q, fast.class, fast.dims, s.class, s.dims)
				}
				if fast.class == Logical {
					if fast.data.(vec[bool])[0] != s.data.(vec[bool])[0] {
						t.Fatalf("%v(%v,%v) differs", op, p, q)
					}
					continue
				}
				fb, sb := math.Float64bits(fast.data.(vec[float64])[0]), math.Float64bits(s.data.(vec[float64])[0])
				// Bit-exact, so NaN payloads (NA) must match too, except when
				// both operands are NaN: which payload then survives depends
				// on the compiler's operand order (Go does not specify it, and
				// it differs between optimized and race builds).
				bothNaN := math.IsNaN(p) && math.IsNaN(q)
				if fb != sb && !(bothNaN && math.IsNaN(math.Float64frombits(fb)) && math.IsNaN(math.Float64frombits(sb))) {
					t.Fatalf("%v(%v,%v): %x vs %x", op, p, q, fb, sb)
				}
			}
		}
	}
	// Not covered: marks, other classes, non-scalars.
	if scalarBinary(OpAdd, ScalarOf(Single, 1), Scalar(1)) != nil || scalarBinary(OpPow, Scalar(2), Scalar(3)) != nil {
		t.Fatal("fast path taken for an uncovered case")
	}
}

// BroadcastFloat's scalar fast path matches its general path.
func TestBroadcastFloatScalarFastPath(t *testing.T) {
	f := func(x, y float64) float64 { return math.Mod(x, y) + x*y }
	for _, p := range []float64{0, -3.5, 7, math.Inf(1), math.NaN()} {
		for _, q := range []float64{0, 2, -0.25, math.Inf(-1)} {
			fast, err := BroadcastFloat("t", Scalar(p), Scalar(q), f)
			if err != nil {
				t.Fatal(err)
			}
			// General path: a 1x1 inside a 1x1x1 shape is not taken by the
			// fast path, but gives the same result.
			slow, err := BroadcastFloat("t", newArray(Double, []int{1, 1, 1}, vec[float64]{p}), Scalar(q), f)
			if err != nil {
				t.Fatal(err)
			}
			fa, sa := fast.(*Array), slow.(*Array)
			if fa.class != sa.class || !dimsEqual(fa.dims, []int{1, 1}) ||
				math.Float64bits(fa.data.(vec[float64])[0]) != math.Float64bits(sa.data.(vec[float64])[0]) {
				t.Fatalf("(%v,%v): fast %v %v %v, general %v %v %v", p, q, fa.class, fa.dims, fa.data, sa.class, sa.dims, sa.data)
			}
		}
	}
}
