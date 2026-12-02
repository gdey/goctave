package value

import (
	"math"
	"reflect"
	"testing"
)

func TestConvertToInt(t *testing.T) {
	cases := []struct {
		c    Class
		in   float64
		want float64
	}{
		{Int8, 1.5, 2}, {Int8, 2.5, 3}, {Int8, -1.5, -2}, {Int8, -2.5, -3}, {Int8, 1.49, 1},
		{Int8, 127.4, 127}, {Int8, 128, 127}, {Int8, 1e10, 127}, {Int8, -129, -128}, {Int8, -1e10, -128},
		{Int8, nan, 0}, {Int8, inf, 127}, {Int8, -inf, -128},
		{UInt8, -0.4, 0}, {UInt8, -5, 0}, {UInt8, 255.5, 255}, {UInt8, 254.5, 255}, {UInt8, 300, 255},
		{Int16, 32767.5, 32767}, {Int16, -32768.5, -32768}, {UInt16, 65535.4, 65535},
		{Int32, 2147483647.5, 2147483647}, {Int32, -3e9, -2147483648}, {UInt32, 5e9, 4294967295},
		{Int32, 0.5, 1}, {Int32, -0.5, -1},
	}
	for _, c := range cases {
		got, err := Convert(Scalar(c.in), c.c)
		wantVal(t, c.c.String(), got, err, ScalarOf(c.c, c.want))
		if f, _ := ScalarFloat(got); f != c.want {
			t.Errorf("%s(%v) = %v, want %v", c.c, c.in, f, c.want)
		}
	}
	// 64-bit saturation and exactness.
	got, _ := Convert(Scalar(1e30), Int64)
	if d, _ := Data[int64](got.(*Array)); d[0] != math.MaxInt64 {
		t.Errorf("int64(1e30) = %d", d[0])
	}
	got, _ = Convert(Scalar(-1e30), Int64)
	if d, _ := Data[int64](got.(*Array)); d[0] != math.MinInt64 {
		t.Errorf("int64(-1e30) = %d", d[0])
	}
	got, _ = Convert(Scalar(0x1p63), Int64)
	if d, _ := Data[int64](got.(*Array)); d[0] != math.MaxInt64 {
		t.Errorf("int64(2^63) = %d", d[0])
	}
	got, _ = Convert(Scalar(0x1p64), UInt64)
	if d, _ := Data[uint64](got.(*Array)); d[0] != math.MaxUint64 {
		t.Errorf("uint64(2^64) = %d", d[0])
	}
	got, _ = Convert(Scalar(0x1p63), UInt64)
	if d, _ := Data[uint64](got.(*Array)); d[0] != 1<<63 {
		t.Errorf("uint64(2^63) = %d", d[0])
	}
	// int -> int conversions never pass through float64.
	big := New([]int{1, 3}, []int64{math.MaxInt64, 1<<53 + 1, -5})
	got, _ = Convert(big, UInt64)
	if d, _ := Data[uint64](got.(*Array)); !reflect.DeepEqual(d, []uint64{math.MaxInt64, 1<<53 + 1, 0}) {
		t.Errorf("uint64(int64) = %v", d)
	}
	got, _ = Convert(New([]int{1, 2}, []uint64{math.MaxUint64, 1<<53 + 1}), Int64)
	if d, _ := Data[int64](got.(*Array)); !reflect.DeepEqual(d, []int64{math.MaxInt64, 1<<53 + 1}) {
		t.Errorf("int64(uint64) = %v", d)
	}
	got, _ = Convert(big, Int8)
	wantVal(t, "int8(int64)", got, nil, cv(Int8, 127, 127, -5))
	got, _ = Convert(cv(Int16, 300, -300, 5), UInt8)
	wantVal(t, "uint8(int16)", got, nil, cv(UInt8, 255, 0, 5))
	got, _ = Convert(cv(UInt8, 200), Int8)
	wantVal(t, "int8(uint8)", got, nil, cv(Int8, 127))
}

func TestConvertOther(t *testing.T) {
	cases := []struct {
		name string
		v    Value
		c    Class
		want Value
	}{
		{"double(int8)", cv(Int8, 1, 2), Double, Row(1, 2)},
		{"double(true)", Bool(true), Double, Scalar(1)},
		{"double('ab')", Str("ab"), Double, Row(97, 98)},
		{"single(double)", Scalar(0.1), Single, New([]int{1, 1}, []float32{0.1})},
		{"single(complex)", Complex(1, 2), Single, New([]int{1, 1}, []complex64{1 + 2i})},
		{"double(complex single)", New([]int{1, 1}, []complex64{1 + 2i}), Double, Complex(1, 2)},
		{"logical([2 0 -1])", Row(2, 0, -1), Logical, ints(true, false, true)},
		{"logical(int8)", cv(Int8, 0, 3), Logical, ints(false, true)},
		{"char([72 105])", Row(72, 105), Char, Str("Hi")},
		{"char(int8)", cv(Int8, 72), Char, Str("H")},
		{"int8('a')", Str("a"), Int8, ScalarOf(Int8, 97)},
		{"int8(true)", Bool(true), Int8, ScalarOf(Int8, 1)},
		{"uint8(single)", ScalarOf(Single, 2.5), UInt8, ScalarOf(UInt8, 3)},
		{"empty keeps shape", Zeros(Double, 0, 3), Int8, Zeros(Int8, 0, 3)},
	}
	for _, c := range cases {
		got, err := Convert(c.v, c.c)
		wantVal(t, c.name, got, err, c.want)
	}
	x := Row(1, 2)
	if got, _ := Convert(x, Double); got != Value(x) {
		t.Error("identity conversion must return the argument")
	}
	if got, _ := ToDouble(cv(Int8, 1)); got.Class() != Double {
		t.Error("ToDouble")
	}
	if got, _ := ToSingle(Scalar(1)); got.Class() != Single {
		t.Error("ToSingle")
	}
	if got, _ := ToChar(Scalar(65)); !same(got, Str("A")) {
		t.Error("ToChar")
	}
	got, err := ToLogical(Row(1, nan))
	wantErr(t, "logical(NaN)", got, err, "invalid conversion from NaN to logical")
	got, err = Convert(NewCell(1, 1), Double)
	wantErr(t, "double(cell)", got, err, "wrong type argument 'cell array'")
	if _, err = Convert(Complex(1, 2), Int8); err == nil {
		t.Error("int8(complex) must fail")
	}
	if _, err = Convert(Scalar(1), CellClass); err == nil {
		t.Error("conversion to cell must fail")
	}
	lo, hi := IntRange(Int8)
	if lo != -128 || hi != 127 {
		t.Errorf("IntRange = %v %v", lo, hi)
	}
}

func TestConstructorsAndAccessors(t *testing.T) {
	m := Matrix(2, 3, []float64{1, 2, 3, 4, 5, 6})
	wantVal(t, "Matrix", m, nil, mat([]float64{1, 3, 5}, []float64{2, 4, 6}))
	if Rows(m) != 2 || Cols(m) != 3 || NDims(m) != 2 || m.Numel() != 6 {
		t.Error("Rows/Cols")
	}
	wantVal(t, "Matrix pads", Matrix(2, 2, []float64{1}), nil, mat([]float64{1, 0}, []float64{0, 0}))
	wantVal(t, "FromRows ragged", FromRows([][]float64{{1}, {2, 3}}), nil, mat([]float64{1, 0}, []float64{2, 3}))
	wantVal(t, "FromRows empty", FromRows(nil), nil, Empty())
	if d := Zeros(Double, 3).Dims(); !dimsEqual(d, []int{3, 3}) {
		t.Errorf("Zeros(3) dims %v", d)
	}
	if d := Zeros(Double).Dims(); !dimsEqual(d, []int{1, 1}) {
		t.Errorf("Zeros() dims %v", d)
	}
	if d := Zeros(Double, 2, 3, 1, 1).Dims(); !dimsEqual(d, []int{2, 3}) {
		t.Errorf("trailing singletons kept: %v", d)
	}
	if d := Zeros(Double, 2, 1, 3).Dims(); !dimsEqual(d, []int{2, 1, 3}) {
		t.Errorf("dims %v", d)
	}
	if d := Zeros(Int8, -1, 3).Dims(); !dimsEqual(d, []int{0, 3}) {
		t.Errorf("negative dim: %v", d)
	}
	wantVal(t, "Ones int8", Ones(Int8, 1, 2), nil, cv(Int8, 1, 1))
	wantVal(t, "Ones logical", Ones(Logical, 1, 2), nil, ints(true, true))
	wantVal(t, "Filled", Filled(UInt8, 300, 1, 2), nil, cv(UInt8, 255, 255))
	wantVal(t, "Zeros char", Zeros(Char, 1, 2), nil, NewChar([]int{1, 2}, []byte{0, 0}))
	if e := Empty(); !e.IsEmpty() || !dimsEqual(e.Dims(), []int{0, 0}) || e.Class() != Double {
		t.Error("Empty")
	}
	if s := Str(""); !dimsEqual(s.Dims(), []int{0, 0}) || s.Class() != Char {
		t.Error(`Str("")`)
	}
	if s := Str("abc"); !dimsEqual(s.Dims(), []int{1, 3}) || s.IsDQ() || !StrDQ("abc").IsDQ() || !IsString(s) {
		t.Error("Str")
	}
	cm := CharMatrix([]string{"ab", "c"})
	rows, err := CharRows(cm)
	if err != nil || !reflect.DeepEqual(rows, []string{"ab", "c "}) {
		t.Errorf("CharRows = %q %v", rows, err)
	}
	if New([]int{1, 2}, []uint8{1, 2}).Class() != UInt8 || New([]int{1, 1}, []complex64{1}).Class() != Single ||
		New([]int{1, 1}, []bool{true}).Class() != Logical || New([]int{1, 1}, []int16{1}).Class() != Int16 {
		t.Error("New class inference")
	}
	if _, ok := Data[float64](cv(Int8, 1)); ok {
		t.Error("Data type mismatch must report !ok")
	}
	if d, ok := Data[int8](cv(Int8, 1, 2)); !ok || len(d) != 2 {
		t.Error("Data[int8]")
	}
	if _, ok := m.Raw().([]float64); !ok {
		t.Error("Raw")
	}

	xs, err := AsFloat64s(cv(Int8, 1, 2))
	if err != nil || !reflect.DeepEqual(xs, []float64{1, 2}) {
		t.Errorf("AsFloat64s = %v %v", xs, err)
	}
	if _, err = AsFloat64s(NewCell(1, 1)); err == nil {
		t.Error("AsFloat64s(cell) must fail")
	}
	zs, _ := AsComplex128s(Row(1, 2))
	if !reflect.DeepEqual(zs, []complex128{1, 2}) {
		t.Errorf("AsComplex128s = %v", zs)
	}
	is, err := AsInts(Row(1, -2, 3))
	if err != nil || !reflect.DeepEqual(is, []int{1, -2, 3}) {
		t.Errorf("AsInts = %v %v", is, err)
	}
	if _, err = AsInts(Row(1.5)); err == nil {
		t.Error("AsInts(1.5) must fail")
	}
	if f, err := ScalarFloat(ScalarOf(Int8, 3)); err != nil || f != 3 {
		t.Error("ScalarFloat")
	}
	if _, err = ScalarFloat(Row(1, 2)); err == nil {
		t.Error("ScalarFloat(matrix) must fail")
	}
	if i, err := ScalarInt(Scalar(42)); err != nil || i != 42 {
		t.Error("ScalarInt")
	}
	for _, bad := range []Value{Scalar(1.5), Scalar(inf), Scalar(nan), Row(1, 2), Complex(1, 1), NewCell(1, 1)} {
		if _, err := ScalarInt(bad); err == nil {
			t.Errorf("ScalarInt(%s) must fail", show(bad))
		}
	}
	if z, err := ScalarComplex(Complex(1, 2)); err != nil || z != 1+2i {
		t.Error("ScalarComplex")
	}
	if s, err := StringValue(Str("hello")); err != nil || s != "hello" {
		t.Error("StringValue")
	}
	if s, err := StringValue(Str("")); err != nil || s != "" {
		t.Error("StringValue empty")
	}
	if _, err := StringValue(cm); err == nil {
		t.Error("StringValue(multi-row) must fail")
	}
	if _, err := StringValue(Scalar(1)); err == nil {
		t.Error("StringValue(double) must fail")
	}
	strs, err := CellStrings(CellOfStrings([]string{"a", "bc"}))
	if err != nil || !reflect.DeepEqual(strs, []string{"a", "bc"}) {
		t.Errorf("CellStrings = %q %v", strs, err)
	}
	if strs, err = CellStrings(Str("x")); err != nil || !reflect.DeepEqual(strs, []string{"x"}) {
		t.Error("CellStrings(string)")
	}
	if _, err = CellStrings(CellRow(Scalar(1))); err == nil {
		t.Error("CellStrings(non-cellstr) must fail")
	}
}

func TestPredicates(t *testing.T) {
	cases := []struct {
		v                                  Value
		scalar, vector, matrix, square, re bool
	}{
		{Scalar(1), true, true, true, true, true},
		{Row(1, 2), false, true, true, false, true},
		{Col(1, 2), false, true, true, false, true},
		{m33(), false, false, true, true, true},
		{Empty(), false, false, true, true, true},
		{Zeros(Double, 1, 0), false, false, true, false, true},
		{Zeros(Double, 2, 2, 2), false, false, false, false, true},
		{Complex(1, 2), true, true, true, true, false},
		{NewCell(1, 1), true, true, true, true, false},
	}
	for _, c := range cases {
		if IsScalar(c.v) != c.scalar || IsVector(c.v) != c.vector || IsMatrix(c.v) != c.matrix || IsSquare(c.v) != c.square || IsReal(c.v) != c.re {
			t.Errorf("%s: scalar=%v vector=%v matrix=%v square=%v real=%v", show(c.v),
				IsScalar(c.v), IsVector(c.v), IsMatrix(c.v), IsSquare(c.v), IsReal(c.v))
		}
	}
	if !IsNumeric(cv(Int8, 1)) || !IsNumeric(Complex(1, 1)) || IsNumeric(Bool(true)) || IsNumeric(Str("a")) || IsNumeric(NewCell(1)) {
		t.Error("IsNumeric")
	}
	if !IsRow(Row(1, 2)) || IsRow(Col(1, 2)) || !IsColumn(Col(1, 2)) {
		t.Error("IsRow/IsColumn")
	}
}

func TestIsTrue(t *testing.T) {
	cases := []struct {
		v    Value
		want bool
	}{
		{Scalar(1), true}, {Scalar(0), false}, {Scalar(-2), true},
		{Row(1, 2, 3), true}, {Row(1, 0, 3), false},
		{Empty(), false}, {Zeros(Double, 1, 0), false}, {Str(""), false},
		{Bool(true), true}, {ints(true, false), false},
		{Str("abc"), true}, {NewChar([]int{1, 2}, []byte{'a', 0}), false},
		{cv(Int8, 1, 2), true}, {cv(UInt8, 1, 0), false},
		{Complex(0, 1), true}, {cplx(0, 1), false},
		{ScalarOf(Single, 0.5), true},
	}
	for _, c := range cases {
		got, err := IsTrue(c.v)
		if err != nil || got != c.want {
			t.Errorf("IsTrue(%s) = %v, %v; want %v", show(c.v), got, err, c.want)
		}
	}
	for _, bad := range []Value{NewCell(1, 1), NewStruct(), NewFuncHandle("f", nil)} {
		if _, err := IsTrue(bad); err == nil {
			t.Errorf("IsTrue(%s) must fail", show(bad))
		}
	}
	// UNVERIFIED: NaN in a condition is an error.
	if _, err := IsTrue(Scalar(nan)); err == nil {
		t.Error("IsTrue(NaN) must fail")
	}
}

func TestRange(t *testing.T) {
	cases := []struct {
		name              string
		base, step, limit float64
		want              []float64
	}{
		{"1:5", 1, 1, 5, []float64{1, 2, 3, 4, 5}},
		{"1:0 empty", 1, 1, 0, []float64{}},
		{"0:0.1:0.3", 0, 0.1, 0.3, []float64{0, 0.1, 0.2, 0.3}},
		{"10:-3:1", 10, -3, 1, []float64{10, 7, 4, 1}},
		{"1:2.5 non-integer limit", 1, 1, 2.5, []float64{1, 2}},
		{"0:0.25:1", 0, 0.25, 1, []float64{0, 0.25, 0.5, 0.75, 1}},
		{"5:-1:5", 5, -1, 5, []float64{5}},
		{"1:-1:5 wrong direction", 1, -1, 5, []float64{}},
		{"zero step", 1, 0, 5, []float64{}},
		{"-1:-0.5:-2.2", -1, -0.5, -2.2, []float64{-1, -1.5, -2}},
		{"1.5:3", 1.5, 1, 3, []float64{1.5, 2.5}},
		{"-0:0 starts at -0", math.Copysign(0, -1), 1, 0, []float64{math.Copysign(0, -1)}},
		{"infinite step", 1, math.Inf(1), 5, []float64{1}},
		{"infinite step, wrong direction", 1, math.Inf(-1), 5, []float64{}},
	}
	for _, c := range cases {
		got, err := Range(c.base, c.step, c.limit)
		wantVal(t, c.name, got, err, New([]int{1, len(c.want)}, c.want))
	}
	// A NaN operand gives the single element NaN.
	for _, c := range [][3]float64{{1, 1, nan}, {nan, 1, 5}, {1, nan, 5}, {math.Inf(1), 1, math.Inf(1)}} {
		got, err := Range(c[0], c[1], c[2])
		if err != nil || got.Numel() != 1 || !math.IsNaN(got.Float(0)) {
			t.Errorf("Range(%v): got %v, %v; want [NaN]", c, got, err)
		}
	}
	// An infinite number of elements cannot be stored.
	for _, c := range [][3]float64{{1, 1, math.Inf(1)}, {math.Inf(-1), 1, 0}} {
		got, err := Range(c[0], c[1], c[2])
		wantErr(t, "infinite range", got, err, "range with infinite number of elements cannot be stored")
	}
	// Elements are base + i*step with a fused multiply-add.
	if r, _ := Range(-1, 0.1, 1); r.Float(10) != 5.551115123125783e-17 {
		t.Errorf("(-1:0.1:1)(11) = %v", r.Float(10))
	}
	r, _ := Range(0, 0.1, 1)
	if r.Numel() != 11 || r.Float(10) != 1 {
		t.Errorf("0:0.1:1 has %d elements, last %v", r.Numel(), r.Float(10))
	}
	r, _ = Range(0, 0.1, 0.3)
	if r.Float(3) != 0.3 {
		t.Errorf("last element overshoots: %v", r.Float(3))
	}
	if r, _ = Range(0, 0.01, 1); r.Numel() != 101 {
		t.Errorf("0:0.01:1 has %d elements", r.Numel())
	}
	if _, err := Range(1, 1, inf); err == nil {
		t.Error("1:Inf must fail")
	}
	if RangeLen(1, 1, 10) != 10 {
		t.Error("RangeLen")
	}
}
