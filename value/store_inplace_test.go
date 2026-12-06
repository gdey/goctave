package value

import (
	"runtime"
	"testing"
)

// An interface built by setStoreInPlace is indistinguishable from one made
// by conversion: type switches, assertions, method calls, comparisons of the
// contents, and survival across garbage collections.
func TestStoreInPlace(t *testing.T) {
	var arrs []*Array
	for i := 0; i < 1000; i++ {
		arrs = append(arrs, Scalar(float64(i)), Bool(i%2 == 0))
	}
	runtime.GC()
	runtime.GC()
	for i := 0; i < 1000; i++ {
		f, b := arrs[2*i], arrs[2*i+1]
		v, ok := f.data.(vec[float64])
		if !ok || len(v) != 1 || cap(v) != 1 || v[0] != float64(i) || f.data.length() != 1 {
			t.Fatalf("scalar %d: %#v", i, f.data)
		}
		switch d := b.data.(type) {
		case vec[bool]:
			if len(d) != 1 || d[0] != (i%2 == 0) {
				t.Fatalf("bool %d: %v", i, d)
			}
		default:
			t.Fatalf("bool %d has dynamic type %T", i, b.data)
		}
		if got := f.data.clone().(vec[float64]); got[0] != float64(i) {
			t.Fatalf("clone of %d: %v", i, got)
		}
	}
	// Operations on these scalars give the same results as on converted
	// ones, and modifying a copy never touches the original.
	x := Scalar(2)
	y := newArray(Double, []int{1, 1}, vec[float64]{2})
	if !Equal(x, y) {
		t.Fatal("in-place scalar differs from a converted one")
	}
	z, err := IndexAssign(x, []Idx{IdxInt(2)}, Scalar(5))
	if err != nil {
		t.Fatal(err)
	}
	if x.Numel() != 1 || x.data.(vec[float64])[0] != 2 || z.Numel() != 2 {
		t.Fatalf("growth changed the original: x=%v z=%v", x.data, z.(*Array).data)
	}
}

func BenchmarkScalar(b *testing.B) {
	b.ReportAllocs()
	var keep *Array
	for i := 0; i < b.N; i++ {
		keep = Scalar(float64(i))
	}
	_ = keep
}
