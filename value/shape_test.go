package value

import (
	"math"
	"math/cmplx"
	"sort"
	"sync"
	"testing"
)

func TestReshape(t *testing.T) {
	A := mat([]float64{1, 2, 3}, []float64{4, 5, 6})
	got, err := Reshape(A, 3, 2)
	wantVal(t, "3x2", got, err, mat([]float64{1, 5}, []float64{4, 3}, []float64{2, 6}))
	got, err = Reshape(A, -1, 2)
	wantVal(t, "[],2", got, err, mat([]float64{1, 5}, []float64{4, 3}, []float64{2, 6}))
	got, err = Reshape(A, 1, 3, 2)
	wantVal(t, "1x3x2", got, err, New([]int{1, 3, 2}, []float64{1, 4, 2, 5, 3, 6}))
	got, err = Reshape(A, 6, 1, 1)
	wantVal(t, "trailing ones squeezed", got, err, Col(1, 4, 2, 5, 3, 6))
	got, err = Reshape(A, 4, 2)
	wantErr(t, "bad count", got, err, "reshape: can't reshape 2x3 array to 4x2 array")
	got, err = Reshape(A, -1, 4)
	wantErr(t, "not divisible", got, err, "reshape: SIZE is not divisible by the product of known dimensions (= 4)")
	if _, err = Reshape(A, -1, -1); err == nil {
		t.Error("two placeholders must fail")
	}
	got, err = Reshape(CellRow(Scalar(1), Scalar(2)), 2, 1)
	wantVal(t, "cell", got, err, CellFrom([]int{2, 1}, []Value{Scalar(1), Scalar(2)}))
	wantVal(t, "Flatten", Flatten(A), nil, Col(1, 4, 2, 5, 3, 6))
	// Reshape must not alias the argument's storage.
	r, _ := Reshape(A, 3, 2)
	r, _ = IndexAssignInPlace(r, idx(1), Scalar(99))
	if A.Float(0) != 1 || r.(*Array).Float(0) != 99 {
		t.Error("Reshape result aliases its argument")
	}
}

func TestPermuteSqueezeResize(t *testing.T) {
	A := mat([]float64{1, 2, 3}, []float64{4, 5, 6})
	got, err := Permute(A, []int{2, 1})
	wantVal(t, "permute [2 1]", got, err, mat([]float64{1, 4}, []float64{2, 5}, []float64{3, 6}))
	got, err = Permute(A, []int{1, 2})
	wantVal(t, "identity", got, err, A)
	got, err = Permute(A, []int{3, 1, 2})
	wantVal(t, "to 1x2x3", got, err, New([]int{1, 2, 3}, []float64{1, 4, 2, 5, 3, 6}))
	nd := New([]int{2, 3, 2}, []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
	got, err = Permute(nd, []int{3, 1, 2})
	// result(k,i,j) = nd(i,j,k)
	wantVal(t, "3-d", got, err, New([]int{2, 2, 3}, []float64{1, 7, 2, 8, 3, 9, 4, 10, 5, 11, 6, 12}))
	back, err := Permute(got, []int{2, 3, 1})
	wantVal(t, "inverse", back, err, nd)
	for _, bad := range [][]int{{1}, {1, 1}, {0, 1}, {1, 3}} {
		_, err = Permute(A, bad)
		wantErr(t, "bad perm", nil, err, "permute: PERM is not a valid permutation vector")
	}

	wantVal(t, "squeeze 1x1x3", Squeeze(New([]int{1, 1, 3}, []float64{1, 2, 3})), nil, Col(1, 2, 3))
	wantVal(t, "squeeze 2x1x3", Squeeze(New([]int{2, 1, 3}, []float64{1, 2, 3, 4, 5, 6})), nil, mat([]float64{1, 3, 5}, []float64{2, 4, 6}))
	wantVal(t, "squeeze 2-d unchanged", Squeeze(Row(1, 2)), nil, Row(1, 2))

	got, err = Resize(A, 3, 2)
	wantVal(t, "resize 3x2", got, err, mat([]float64{1, 2}, []float64{4, 5}, []float64{0, 0}))
	got, err = Resize(A, 1, 5)
	wantVal(t, "resize 1x5", got, err, Row(1, 2, 3, 0, 0))
	got, err = Resize(A, 2)
	wantVal(t, "resize n", got, err, mat([]float64{1, 2}, []float64{4, 5}))
	got, err = Resize(A, 2, 3, 2)
	wantVal(t, "resize 3-d", got, err, New([]int{2, 3, 2}, []float64{1, 4, 2, 5, 3, 6, 0, 0, 0, 0, 0, 0}))
	got, err = Resize(CellRow(Scalar(1)), 1, 2)
	wantVal(t, "resize cell", got, err, CellRow(Scalar(1), Empty()))
	if A.Numel() != 6 || A.Float(5) != 6 {
		t.Error("Resize modified its argument")
	}
}

func TestRealImagConjAbs(t *testing.T) {
	z := cplx(3+4i, -1i)
	got, err := Real(z)
	wantVal(t, "real", got, err, Row(3, 0))
	got, err = Imag(z)
	wantVal(t, "imag", got, err, Row(4, -1))
	got, err = Conj(z)
	wantVal(t, "conj", got, err, cplx(3-4i, 1i))
	got, err = Abs(z)
	wantVal(t, "abs complex", got, err, Row(5, 1))
	got, err = Imag(cv(Int8, 1, 2))
	wantVal(t, "imag int8", got, err, cv(Int8, 0, 0))
	got, err = Abs(cv(Int8, -128, -5, 5))
	wantVal(t, "abs int8 saturates", got, err, cv(Int8, 127, 5, 5))
	got, err = Abs(New([]int{1, 2}, []int64{math.MinInt64, -(1<<53 + 1)}))
	wantVal(t, "abs int64", got, err, New([]int{1, 2}, []int64{math.MaxInt64, 1<<53 + 1}))
	got, err = Abs(Bool(true))
	wantVal(t, "abs logical", got, err, Scalar(1))
	got, err = Abs(Row(-1.5, 2))
	wantVal(t, "abs double", got, err, Row(1.5, 2))
	if _, err = Abs(NewCell(1, 1)); err == nil || err.Error() != "abs: wrong type argument 'cell array'" {
		t.Errorf("abs(cell): %v", err)
	}
}

func TestMapHelpers(t *testing.T) {
	got, err := MapFloat(Row(1.5, -2.5), math.Floor)
	wantVal(t, "floor", got, err, Row(1, -3))
	got, err = MapFloat(cv(Single, 1.5), math.Floor)
	wantVal(t, "floor single", got, err, cv(Single, 1))
	got, err = MapFloat(cv(Int8, 100), func(x float64) float64 { return x * 2 })
	wantVal(t, "int keeps class", got, err, cv(Int8, 127))
	got, err = MapFloat(Bool(true), math.Exp)
	wantVal(t, "logical -> double", got, err, Scalar(math.E))
	if _, err = MapFloat(Complex(1, 1), math.Floor); err == nil {
		t.Error("MapFloat(complex) must fail")
	}
	if _, err = MapFloat(NewCell(1, 1), math.Floor); err == nil {
		t.Error("MapFloat(cell) must fail")
	}

	sqrtR := func(x float64) (float64, bool) { return math.Sqrt(x), x >= 0 }
	got, err = MapFloatOrComplex(Row(4, 9), sqrtR, cmplx.Sqrt)
	wantVal(t, "sqrt real", got, err, Row(2, 3))
	got, err = MapFloatOrComplex(Row(4, -9), sqrtR, cmplx.Sqrt)
	wantVal(t, "sqrt negative", got, err, cplx(2, 3i))
	got, err = MapFloatOrComplex(Complex(-4, 0), sqrtR, cmplx.Sqrt)
	wantVal(t, "sqrt complex input", got, err, Complex(0, 2))
	got, err = MapComplex(cplx(1i, 2i), func(z complex128) complex128 { return z * z })
	wantVal(t, "MapComplex narrows", got, err, Row(-1, -4))
	got, err = MapBool(Row(1, nan), math.IsNaN)
	wantVal(t, "isnan", got, err, ints(false, true))

	got, err = BroadcastFloat("atan2", Col(1, -1), Row(1, -1), math.Atan2)
	wantVal(t, "atan2", got, err, mat([]float64{math.Pi / 4, 3 * math.Pi / 4}, []float64{-math.Pi / 4, -3 * math.Pi / 4}))
	got, err = BroadcastFloat("max", cv(Int8, 1, 5), Scalar(3.7), math.Max)
	wantVal(t, "max int", got, err, cv(Int8, 4, 5))
	got, err = BroadcastFloat("mod", Row(1, 2), Row(1, 2, 3), math.Mod)
	wantErr(t, "nonconformant", got, err, "mod: nonconformant arguments (op1 is 1x2, op2 is 1x3)")
	if _, err = BroadcastFloat("mod", cv(Int8, 1), cv(Int16, 1), math.Mod); err == nil {
		t.Error("mixed ints must fail")
	}
}

func sum(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s
}

func TestReduceAndApplyDim(t *testing.T) {
	A := mat([]float64{1, 2, 3}, []float64{4, 5, 6})
	got, err := ReduceDim(A, 0, sum)
	wantVal(t, "sum default dim", got, err, Row(5, 7, 9))
	got, err = ReduceDim(A, 1, sum)
	wantVal(t, "sum dim 1", got, err, Row(5, 7, 9))
	got, err = ReduceDim(A, 2, sum)
	wantVal(t, "sum dim 2", got, err, Col(6, 15))
	got, err = ReduceDim(A, 3, sum)
	wantVal(t, "sum dim 3", got, err, A)
	got, err = ReduceDim(Row(1, 2, 3), 0, sum)
	wantVal(t, "row default dim", got, err, Scalar(6))
	got, err = ReduceDim(Col(1, 2, 3), 0, sum)
	wantVal(t, "col default dim", got, err, Scalar(6))
	got, err = ReduceDim(Scalar(4), 0, sum)
	wantVal(t, "scalar", got, err, Scalar(4))
	got, err = ReduceDim(Zeros(Double, 0, 3), 0, sum)
	wantVal(t, "0x3 -> 1x3 zeros", got, err, Row(0, 0, 0))
	got, err = ReduceDim(Empty(), 0, sum)
	wantVal(t, "0x0 -> 1x0", got, err, Zeros(Double, 1, 0))
	got, err = ReduceDim(cv(Single, 1, 2), 0, sum)
	wantVal(t, "single", got, err, cv(Single, 3))
	got, err = ReduceDim(cv(Int8, 100, 100), 0, sum)
	wantVal(t, "int gives double", got, err, Scalar(200))
	nd := New([]int{2, 2, 2}, []float64{1, 2, 3, 4, 5, 6, 7, 8})
	got, err = ReduceDim(nd, 3, sum)
	wantVal(t, "3-d dim 3", got, err, mat([]float64{6, 10}, []float64{8, 12}))
	got, err = ReduceDim(nd, 2, sum)
	wantVal(t, "3-d dim 2", got, err, New([]int{2, 1, 2}, []float64{4, 6, 12, 14}))
	if _, err = ReduceDim(A, -1, sum); err == nil {
		t.Error("negative dim must fail")
	}
	if DefaultDim([]int{1, 1, 3}) != 3 || DefaultDim([]int{1, 1}) != 1 || DefaultDim([]int{0, 0}) != 1 {
		t.Error("DefaultDim")
	}

	got, err = ReduceDimComplex(cplx(1i, -1i, 2), 0, func(zs []complex128) complex128 {
		var s complex128
		for _, z := range zs {
			s += z
		}
		return s
	})
	wantVal(t, "complex sum narrows", got, err, Scalar(2))

	cumsum := func(in, out []float64) {
		s := 0.0
		for i, x := range in {
			s += x
			out[i] = s
		}
	}
	same := func(n int) int { return n }
	got, err = ApplyDim(A, 2, same, cumsum)
	wantVal(t, "cumsum dim 2", got, err, mat([]float64{1, 3, 6}, []float64{4, 9, 15}))
	got, err = ApplyDim(A, 0, same, func(in, out []float64) {
		copy(out, in)
		sort.Sort(sort.Reverse(sort.Float64Slice(out)))
	})
	wantVal(t, "sort descend", got, err, mat([]float64{4, 5, 6}, []float64{1, 2, 3}))
	got, err = ApplyDim(Row(1, 4, 9, 16), 0, func(n int) int { return n - 1 }, func(in, out []float64) {
		for i := range out {
			out[i] = in[i+1] - in[i]
		}
	})
	wantVal(t, "diff", got, err, Row(3, 5, 7))
	got, err = ApplyDim(Scalar(5), 0, func(n int) int { return n - 1 }, func(in, out []float64) {})
	wantVal(t, "diff of scalar", got, err, Zeros(Double, 0, 1))
}

func TestConcurrentReadsAreRaceFree(t *testing.T) {
	// Values are immutable to their holders; concurrent readers (including
	// the getters that set the shared mark) must be safe under -race.
	c := CellRow(Row(1, 2, 3), Str("abc"), NewStruct().Set("f", Scalar(1)))
	s := NewStruct().Set("c", c)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				vals, _ := CellIndex(c, idx(":"))
				_, _ = Binary(OpAdd, vals[0], Scalar(1))
				_, _ = Index(c, idx([]int{1, 2}))
				_, _ = GetField(s, "c")
				_, _ = IndexAssign(c, idx(1), CellRow(Scalar(2)))
				_, _ = HorzCat(c, c)
				_ = Equal(c, c)
				_ = Clone(s)
			}
		}()
	}
	wg.Wait()
	if !same(c.At(0), Row(1, 2, 3)) {
		t.Error("value changed")
	}
}
