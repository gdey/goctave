package value

import (
	"math"
	"testing"
)

var arrayClasses = []Class{Double, Single, Int8, Int16, Int32, Int64, UInt8, UInt16, UInt32, UInt64, Logical, Char}

// TestClassMatrix checks the result class (or the error) of every operator
// family for every pair of array classes.
func TestClassMatrix(t *testing.T) {
	want := func(a, b Class) (Class, bool) {
		switch {
		case a.IsInteger() && b.IsInteger():
			return a, a == b
		case a.IsInteger():
			return a, true
		case b.IsInteger():
			return b, true
		case a == Single || b == Single:
			return Single, true
		}
		return Double, true
	}
	for _, ca := range arrayClasses {
		for _, cb := range arrayClasses {
			a, b := Filled(ca, 6, 1, 2), Filled(cb, 3, 1, 2)
			wc, ok := want(ca, cb)
			va, vb := a.Float(0), b.Float(0)
			for _, op := range []Op{OpAdd, OpSub, OpElMul, OpElDiv, OpElLeftDiv, OpElPow} {
				got, err := Binary(op, a, b)
				if !ok {
					if err == nil {
						t.Errorf("%s %s %s: expected error", ca, op, cb)
					}
					continue
				}
				if err != nil || got.Class() != wc {
					t.Errorf("%s %s %s: got %v, %v; want class %s", ca, op, cb, got, err, wc)
					continue
				}
				x := got.(*Array).Float(0)
				exp := map[Op]float64{OpAdd: va + vb, OpSub: va - vb, OpElMul: va * vb, OpElDiv: va / vb, OpElLeftDiv: vb / va, OpElPow: math.Pow(va, vb)}[op]
				if wc.IsInteger() {
					lo, hi := IntRange(wc)
					exp = math.Max(math.Min(math.Round(exp), hi), lo)
				}
				if wc == Single {
					exp = float64(float32(exp))
				}
				if x != exp {
					t.Errorf("%s %s %s = %v, want %v", ca, op, cb, x, exp)
				}
			}
			for _, op := range []Op{OpLt, OpLe, OpEq, OpGe, OpGt, OpNe, OpElAnd, OpElOr} {
				got, err := Binary(op, a, b)
				if (op == OpElAnd || op == OpElOr) && ca.IsInteger() && cb.IsInteger() && ca != cb {
					// & and | are not defined between different integer classes.
					if err == nil {
						t.Errorf("%s %s %s: expected error", ca, op, cb)
					}
					continue
				}
				if err != nil || got.Class() != Logical {
					t.Errorf("%s %s %s: %v, %v", ca, op, cb, got, err)
					continue
				}
				exp := map[Op]bool{OpLt: va < vb, OpLe: va <= vb, OpEq: va == vb, OpGe: va >= vb, OpGt: va > vb, OpNe: va != vb, OpElAnd: true, OpElOr: true}[op]
				if got.(*Array).Float(0) != map[bool]float64{false: 0, true: 1}[exp] {
					t.Errorf("%s %s %s = %s, want %v", ca, op, cb, show(got), exp)
				}
			}
			// Conversion, concatenation and assignment are defined for
			// every pair.
			if _, err := Convert(a, cb); err != nil {
				t.Errorf("Convert %s -> %s: %v", ca, cb, err)
			}
			if _, err := HorzCat(a, b); err != nil {
				t.Errorf("[%s %s]: %v", ca, cb, err)
			}
			if got, err := IndexAssign(a, idx(4), b.gatherOne()); err != nil || got.Numel() != 4 {
				t.Errorf("%s(4) = %s: %v", ca, cb, err)
			}
			if !Equal(a, a) || Equal(a, b) != (ca == Logical && cb == Logical) {
				t.Errorf("Equal %s %s", ca, cb)
			}
		}
	}
}

func (a *Array) gatherOne() Value { v, _ := Index(a, []Idx{IdxInt(1)}); return v }

func TestMiscCoverage(t *testing.T) {
	u64 := func(x uint64) *Array { return New([]int{1, 1}, []uint64{x}) }
	i64 := func(x int64) *Array { return New([]int{1, 1}, []int64{x}) }
	cases := []struct {
		name string
		op   Op
		a, b Value
		want Value
	}{
		{"uint64 mul sat", OpElMul, u64(1 << 40), u64(1 << 40), u64(math.MaxUint64)},
		{"uint64 mul", OpElMul, u64(1 << 40), u64(1 << 20), u64(1 << 60)},
		{"uint64 * 0.5", OpElMul, u64(1<<63 + 2), Scalar(0.5), u64(1<<62 + 1)},
		{"uint64 + 0.5", OpAdd, u64(1<<63 + 2), Scalar(0.5), u64(1<<63 + 3)},
		{"uint64 ^ 0.5", OpElPow, u64(16), Scalar(0.5), u64(4)},
		{"2 ^ uint64", OpElPow, Scalar(2), u64(10), u64(1024)},
		{"uint64 + NaN", OpAdd, u64(5), Scalar(nan), u64(0)},
		{"uint64 - Inf", OpSub, u64(5), Scalar(inf), u64(0)},
		{"1.5 / uint64(0)", OpElDiv, Scalar(1.5), u64(0), u64(math.MaxUint64)},
		{"7 / uint64(2)", OpElDiv, Scalar(7), u64(2), u64(4)},
		{"int64 ^ int64(-1)", OpElPow, i64(2), i64(-1), i64(0)},
		{"int64(-1) ^ int64(-3)", OpElPow, i64(-1), i64(-3), i64(-1)},
		{"int64(1) ^ int64(-3)", OpElPow, i64(1), i64(-3), i64(1)},
		{"int64(0) ^ int64(-1)", OpElPow, i64(0), i64(-1), i64(math.MaxInt64)},
		{"int64 ^ 0.5", OpElPow, i64(16), Scalar(0.5), i64(4)},
		{"2 ^ int64", OpElPow, Scalar(2), i64(10), i64(1024)},
		{"int64 ^ NaN", OpElPow, i64(2), Scalar(nan), i64(0)},
		{"int8(-1) ^ int8(-3)", OpElPow, ScalarOf(Int8, -1), ScalarOf(Int8, -3), ScalarOf(Int8, -1)},
		{"int8(-1) ^ int8(-2)", OpElPow, ScalarOf(Int8, -1), ScalarOf(Int8, -2), ScalarOf(Int8, 1)},
		{"int8(0) ^ int8(-1)", OpElPow, ScalarOf(Int8, 0), ScalarOf(Int8, -1), ScalarOf(Int8, 127)},
		{"Inf * complex", OpElMul, Scalar(inf), Complex(1, 1), Complex(inf, inf)},
		{"complex * complex", OpElMul, Complex(1, 2), Complex(3, 4), Complex(-5, 10)},
		{"complex ^ -1", OpElPow, Complex(0, 2), Scalar(-1), Complex(0, -0.5)},
		{"complex ^ 0.5", OpElPow, Complex(0, 2), Scalar(0.5), Complex(1, 1)},
	}
	for _, c := range cases {
		got, err := Binary(c.op, c.a, c.b)
		wantVal(t, c.name, got, err, c.want)
	}
	// Remaining small API surface.
	wantVal(t, "ComplexMatrix", ComplexMatrix([]int{1, 2}, []complex128{1, 2i}), nil, cplx(1, 2i))
	wantVal(t, "New fits data", New([]int{1, 3}, []float64{1}), nil, Row(1, 0, 0))
	c := NewCell(1, 2)
	c.Set(0, Scalar(1))
	c.Set(1, nil)
	c.Set(9, Scalar(1))
	wantVal(t, "Cell.Set", c, nil, CellRow(Scalar(1), Empty()))
	if c.At(9) != nil || c.Peek(-1) != nil {
		t.Error("out-of-range cell access must be nil")
	}
	got, err := Index(Row(5, 6, 7), []Idx{IdxMask([]bool{true, false, true})})
	wantVal(t, "IdxMask", got, err, Row(5, 7))
	got, err = Index(m33(), Subs(2, 3))
	wantVal(t, "Subs", got, err, Scalar(6))
	got, err = DeleteInPlace(Row(1, 2, 3), idx(1))
	wantVal(t, "DeleteInPlace", got, err, Row(2, 3))
	f := NewFuncHandle("f", nil)
	if Share(f) != Value(f) || !IsShared(f) || Own(f) != Value(f) || Clone(f) != Value(f) {
		t.Error("function handles are immutable and always shared")
	}
	if Share(nil) != nil || IsShared(nil) {
		t.Error("Share(nil)")
	}
	s := NewStructArray([]int{1, 2}, "a")
	s.SetAt(1, "a", Scalar(2)).SetAt(5, "a", Scalar(3))
	if v, ok := s.GetAt(1, "a"); !ok || !same(v, Scalar(2)) || s.Elem(7) != nil {
		t.Error("SetAt/GetAt")
	}
	if DimsString([]int{2, 0, 3}) != "2x0x3" {
		t.Error("DimsString")
	}
}

func TestZeroIdxDoesNotPanic(t *testing.T) {
	got, err := Index(Row(1, 2), []Idx{{}})
	wantVal(t, "zero Idx", got, err, Zeros(Double, 1, 0))
	got, err = IndexAssign(Row(1, 2), []Idx{{}}, Scalar(1))
	wantVal(t, "zero Idx assign", got, err, Row(1, 2))
	got, err = Delete(Row(1, 2), []Idx{{}})
	wantVal(t, "zero Idx delete", got, err, Row(1, 2))
	if _, err = IndexAssign(Row(1, 2), nil, Scalar(1)); err == nil {
		t.Error("empty index list must fail")
	}
	if _, err = IndexAssign(Row(1, 2), idx(1), nil); err == nil {
		t.Error("nil rhs must fail")
	}
}
