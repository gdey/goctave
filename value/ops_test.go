package value

import (
	"math"
	"testing"
)

var (
	inf = math.Inf(1)
	nan = math.NaN()
)

func cplx(zs ...complex128) *Array { return New([]int{1, len(zs)}, zs) }

func TestClassNames(t *testing.T) {
	want := map[Class]string{Double: "double", Single: "single", Int8: "int8", Int16: "int16",
		Int32: "int32", Int64: "int64", UInt8: "uint8", UInt16: "uint16", UInt32: "uint32",
		UInt64: "uint64", Logical: "logical", Char: "char", CellClass: "cell",
		StructClass: "struct", FuncHandleClass: "function_handle"}
	for c, s := range want {
		if c.String() != s {
			t.Errorf("%d: got %q want %q", c, c.String(), s)
		}
		if got, ok := ClassByName(s); !ok || got != c {
			t.Errorf("ClassByName(%q) = %v, %v", s, got, ok)
		}
	}
	if NewCell(1).Class() != CellClass || NewStruct().Class() != StructClass || NewFuncHandle("sin", nil).Class() != FuncHandleClass {
		t.Error("container classes wrong")
	}
}

func TestTypeNames(t *testing.T) {
	cases := []struct {
		v    Value
		want string
	}{
		{Scalar(1), "scalar"}, {Row(1, 2), "matrix"}, {Empty(), "matrix"},
		{Complex(1, 2), "complex scalar"}, {cplx(1i, 2), "complex matrix"},
		{ScalarOf(Single, 1), "float scalar"}, {cv(Single, 1, 2), "float matrix"},
		{ScalarOf(Int32, 1), "int32 scalar"}, {cv(Int32, 1, 2), "int32 matrix"},
		{ScalarOf(UInt8, 1), "uint8 scalar"},
		{Bool(true), "bool"}, {ints(true, false), "bool matrix"},
		{Str("abc"), "string"}, {NewCell(1, 2), "cell"},
		{NewStruct(), "scalar struct"}, {NewStructArray([]int{1, 2}), "struct"},
		{NewFuncHandle("sin", nil), "function handle"},
	}
	for _, c := range cases {
		if got := TypeName(c.v); got != c.want {
			t.Errorf("TypeName(%s) = %q, want %q", show(c.v), got, c.want)
		}
	}
}

func TestArithClassCombos(t *testing.T) {
	type tc struct {
		name string
		a, b Value
		want Value
	}
	cases := []tc{
		{"double+double", Scalar(1), Scalar(2), Scalar(3)},
		{"single+double", ScalarOf(Single, 1), Scalar(2), ScalarOf(Single, 3)},
		{"double+single", Scalar(1), ScalarOf(Single, 2), ScalarOf(Single, 3)},
		{"int8+double", ScalarOf(Int8, 5), Scalar(2.4), ScalarOf(Int8, 7)},
		{"double+int8", Scalar(2.6), ScalarOf(Int8, 5), ScalarOf(Int8, 8)},
		{"int32+single", ScalarOf(Int32, 5), ScalarOf(Single, 2), ScalarOf(Int32, 7)},
		{"int16+logical", ScalarOf(Int16, 5), Bool(true), ScalarOf(Int16, 6)},
		{"uint8+char", ScalarOf(UInt8, 5), Str("a"), ScalarOf(UInt8, 102)},
		{"logical+logical", Bool(true), Bool(true), Scalar(2)},
		{"char+double", Str("a"), Scalar(1), Scalar(98)},
		{"char+char", Str("ab"), Str("ab"), Row(194, 196)},
		{"logical+single", Bool(true), ScalarOf(Single, 1), ScalarOf(Single, 2)},
		{"int64+int64", ScalarOf(Int64, 5), ScalarOf(Int64, 6), ScalarOf(Int64, 11)},
		{"uint64+double", ScalarOf(UInt64, 5), Scalar(6), ScalarOf(UInt64, 11)},
	}
	for _, c := range cases {
		got, err := Binary(OpAdd, c.a, c.b)
		wantVal(t, c.name, got, err, c.want)
	}
}

func TestBinaryErrors(t *testing.T) {
	cases := []struct {
		name string
		op   Op
		a, b Value
		want string
	}{
		{"int32+int8 matrices", OpAdd, cv(Int32, 1, 2), cv(Int8, 1, 2), "binary operator '+' not implemented for 'int32 matrix' by 'int8 matrix' operations"},
		{"int32*int8 scalars", OpMul, ScalarOf(Int32, 1), ScalarOf(Int8, 1), "binary operator '*' not implemented for 'int32 scalar' by 'int8 scalar' operations"},
		{"cell+double", OpAdd, NewCell(1, 1), Scalar(1), "binary operator '+' not implemented for 'cell' by 'scalar' operations"},
		{"double-struct", OpSub, Scalar(1), NewStruct(), "binary operator '-' not implemented for 'scalar' by 'scalar struct' operations"},
		{"fh.*matrix", OpElMul, NewFuncHandle("f", nil), Row(1, 2), "binary operator '.*' not implemented for 'function handle' by 'matrix' operations"},
		{"string==cell", OpEq, Str("a"), NewCell(1, 1), "binary operator '==' not implemented for 'scalar' by 'cell' operations"},
		{"bool&cell", OpElAnd, Bool(true), NewCell(1, 1), "binary operator '&' not implemented for 'scalar' by 'cell' operations"},
		{"int8+complex", OpAdd, ScalarOf(Int8, 1), Complex(0, 1), "binary operator '+' not implemented for 'int8 scalar' by 'complex scalar' operations"},
		{"nonconformant +", OpAdd, Row(1, 2), Row(1, 2, 3), "operator +: nonconformant arguments (op1 is 1x2, op2 is 1x3)"},
		{"nonconformant .*", OpElMul, mat([]float64{1, 2}, []float64{3, 4}), Row(1, 2, 3), "product: nonconformant arguments (op1 is 2x2, op2 is 1x3)"},
		{"nonconformant ==", OpEq, Row(1, 2), Row(1, 2, 3), "mx_el_eq: nonconformant arguments (op1 is 1x2, op2 is 1x3)"},
		{"nonconformant N-d", OpSub, Zeros(Double, 2, 3, 4), Zeros(Double, 2, 3, 5), "operator -: nonconformant arguments (op1 is 2x3x4, op2 is 2x3x5)"},
		{"matmul dims", OpMul, Zeros(Double, 2, 3), Zeros(Double, 2, 3), "operator *: nonconformant arguments (op1 is 2x3, op2 is 2x3)"},
		{"int matmul", OpMul, cv(Int32, 1, 2), cv(Int32, 1, 2), "binary operator '*' not implemented for 'int32 matrix' by 'int32 matrix' operations"},
	}
	for _, c := range cases {
		got, err := Binary(c.op, c.a, c.b)
		wantErr(t, c.name, got, err, c.want)
	}
	if _, err := Binary(OpAdd, Row(1, 2), Row(1, 2, 3)); err.(*Error).ID != IDNonconformant {
		t.Errorf("nonconformant ID = %q", err.(*Error).ID)
	}
}

func TestSaturation(t *testing.T) {
	i64 := func(x int64) *Array { return New([]int{1, 1}, []int64{x}) }
	u64 := func(x uint64) *Array { return New([]int{1, 1}, []uint64{x}) }
	cases := []struct {
		name string
		op   Op
		a, b Value
		want Value
	}{
		{"int8(127)+1", OpAdd, ScalarOf(Int8, 127), Scalar(1), ScalarOf(Int8, 127)},
		{"int8(-128)-1", OpSub, ScalarOf(Int8, -128), Scalar(1), ScalarOf(Int8, -128)},
		{"uint8(3)-5", OpSub, ScalarOf(UInt8, 3), Scalar(5), ScalarOf(UInt8, 0)},
		{"uint8(200)+uint8(100)", OpAdd, ScalarOf(UInt8, 200), ScalarOf(UInt8, 100), ScalarOf(UInt8, 255)},
		{"int32(7)/int32(2)", OpDiv, ScalarOf(Int32, 7), ScalarOf(Int32, 2), ScalarOf(Int32, 4)},
		{"int32(-7)/int32(2)", OpDiv, ScalarOf(Int32, -7), ScalarOf(Int32, 2), ScalarOf(Int32, -4)},
		{"int32(5)/int32(2)", OpElDiv, ScalarOf(Int32, 5), ScalarOf(Int32, 2), ScalarOf(Int32, 3)},
		{"int32(1)/int32(3)", OpElDiv, ScalarOf(Int32, 1), ScalarOf(Int32, 3), ScalarOf(Int32, 0)},
		{"int8(100)*2", OpMul, ScalarOf(Int8, 100), Scalar(2), ScalarOf(Int8, 127)},
		{"int8(100)*0.5", OpMul, ScalarOf(Int8, 100), Scalar(0.5), ScalarOf(Int8, 50)},
		{"int8(5)*0.5", OpMul, ScalarOf(Int8, 5), Scalar(0.5), ScalarOf(Int8, 3)},
		{"int8(-5)*0.5", OpMul, ScalarOf(Int8, -5), Scalar(0.5), ScalarOf(Int8, -3)},
		{"int32(5)/0", OpDiv, ScalarOf(Int32, 5), Scalar(0), ScalarOf(Int32, math.MaxInt32)},
		{"int32(-5)/0", OpDiv, ScalarOf(Int32, -5), Scalar(0), ScalarOf(Int32, math.MinInt32)},
		{"int32(0)/0", OpDiv, ScalarOf(Int32, 0), Scalar(0), ScalarOf(Int32, 0)},
		{"uint8(5)/uint8(0)", OpDiv, ScalarOf(UInt8, 5), ScalarOf(UInt8, 0), ScalarOf(UInt8, 255)},
		{"int8+NaN", OpAdd, ScalarOf(Int8, 5), Scalar(nan), ScalarOf(Int8, 0)},
		{"int8+Inf", OpAdd, ScalarOf(Int8, 5), Scalar(inf), ScalarOf(Int8, 127)},
		{"int16(200)*int16(200)", OpElMul, ScalarOf(Int16, 200), ScalarOf(Int16, 200), ScalarOf(Int16, 32767)},
		{"2 .\\ int8(7)", OpElLeftDiv, Scalar(2), ScalarOf(Int8, 7), ScalarOf(Int8, 4)},
		{"int8(2)^7", OpPow, ScalarOf(Int8, 2), Scalar(7), ScalarOf(Int8, 127)},
		{"int8(2)^6", OpPow, ScalarOf(Int8, 2), Scalar(6), ScalarOf(Int8, 64)},
		{"int8(-2)^7", OpPow, ScalarOf(Int8, -2), Scalar(7), ScalarOf(Int8, -128)},
		{"uint8(2)^0.5", OpPow, ScalarOf(UInt8, 2), Scalar(0.5), ScalarOf(UInt8, 1)},
		{"2^int8(3)", OpPow, Scalar(2), ScalarOf(Int8, 3), ScalarOf(Int8, 8)},
		// UNVERIFIED: integer power with negative exponents.
		{"int32(2)^-1", OpPow, ScalarOf(Int32, 2), Scalar(-1), ScalarOf(Int32, 1)},
		{"int32(2)^int32(-1)", OpPow, ScalarOf(Int32, 2), ScalarOf(Int32, -1), ScalarOf(Int32, 0)},
		{"int32(1)^int32(-5)", OpPow, ScalarOf(Int32, 1), ScalarOf(Int32, -5), ScalarOf(Int32, 1)},
		// 64-bit exactness
		{"int64 max+1", OpAdd, i64(math.MaxInt64), Scalar(1), i64(math.MaxInt64)},
		{"int64 max-1", OpSub, i64(math.MaxInt64), Scalar(1), i64(math.MaxInt64 - 1)},
		{"int64 (max-1)+1 int", OpAdd, i64(math.MaxInt64 - 1), i64(1), i64(math.MaxInt64)},
		{"int64 2^53+1 + 1", OpAdd, i64(1<<53 + 1), i64(1), i64(1<<53 + 2)},
		{"int64 2^53+1 + 1 double", OpAdd, i64(1<<53 + 1), Scalar(1), i64(1<<53 + 2)},
		{"double + int64", OpAdd, Scalar(2), i64(1<<62 + 1), i64(1<<62 + 3)},
		{"int64 min-1", OpSub, i64(math.MinInt64), i64(1), i64(math.MinInt64)},
		{"int64 min+1", OpAdd, i64(math.MinInt64), Scalar(1), i64(math.MinInt64 + 1)},
		{"int64 big*3", OpElMul, i64(3074457345618258603), i64(3), i64(9223372036854775807)},
		{"int64 (2^61+1)*2", OpMul, i64(1<<61 + 1), Scalar(2), i64(1<<62 + 2)},
		{"int64 max*max", OpElMul, i64(math.MaxInt64), i64(math.MaxInt64), i64(math.MaxInt64)},
		{"int64 max*-2", OpElMul, i64(math.MaxInt64), i64(-2), i64(math.MinInt64)},
		{"int64 min*-1", OpElMul, i64(math.MinInt64), i64(-1), i64(math.MaxInt64)},
		{"int64 min/-1", OpElDiv, i64(math.MinInt64), i64(-1), i64(math.MaxInt64)},
		{"int64 (2^62+1)/2", OpElDiv, i64(1<<62 + 1), i64(2), i64(1<<61 + 1)},
		{"int64 -(2^62+1)/2", OpElDiv, i64(-(1<<62 + 1)), i64(2), i64(-(1<<61 + 1))},
		{"int64 7/2 double", OpDiv, i64(7), Scalar(2), i64(4)},
		{"int64 (2^60+1)*0.5", OpMul, i64(1<<60 + 1), Scalar(0.5), i64(1<<59 + 1)},
		{"int64 (2^60+3)+0.5", OpAdd, i64(1<<60 + 3), Scalar(0.5), i64(1<<60 + 4)},
		{"int64 -(2^60+3)-0.5", OpSub, i64(-(1<<60 + 3)), Scalar(0.5), i64(-(1<<60 + 4))},
		{"int64 (2^60+3)+0.25", OpAdd, i64(1<<60 + 3), Scalar(0.25), i64(1<<60 + 3)},
		{"int64 5/0", OpDiv, i64(5), i64(0), i64(math.MaxInt64)},
		{"int64 -5/0 double", OpDiv, i64(-5), Scalar(0), i64(math.MinInt64)},
		{"1.5/int64(0)", OpDiv, Scalar(1.5), i64(0), i64(math.MaxInt64)},
		{"int64+NaN", OpAdd, i64(5), Scalar(nan), i64(0)},
		{"int64+Inf", OpAdd, i64(5), Scalar(inf), i64(math.MaxInt64)},
		{"int64+1e30", OpAdd, i64(5), Scalar(1e30), i64(math.MaxInt64)},
		{"int64 3^39", OpPow, i64(3), i64(39), i64(4052555153018976267)},
		{"int64 3^40", OpPow, i64(3), Scalar(40), i64(math.MaxInt64)},
		{"int64 (-3)^39", OpPow, i64(-3), i64(39), i64(-4052555153018976267)},
		{"int64 (-3)^41", OpPow, i64(-3), i64(41), i64(math.MinInt64)},
		{"uint64 max+1", OpAdd, u64(math.MaxUint64), u64(1), u64(math.MaxUint64)},
		{"uint64 max-1", OpSub, u64(math.MaxUint64), Scalar(1), u64(math.MaxUint64 - 1)},
		{"uint64 3-5", OpSub, u64(3), u64(5), u64(0)},
		{"uint64 5+(-3)", OpAdd, u64(5), Scalar(-3), u64(2)},
		{"uint64 5*(-1)", OpMul, u64(5), Scalar(-1), u64(0)},
		{"uint64 (2^63+1)/2", OpElDiv, u64(1<<63 + 1), u64(2), u64(1<<62 + 1)},
		{"uint64 2^64", OpPow, u64(2), u64(64), u64(math.MaxUint64)},
		{"uint64 2^63", OpPow, u64(2), u64(63), u64(1 << 63)},
		{"2 .\\ int64(2^62+2)", OpElLeftDiv, Scalar(2), i64(1<<62 + 2), i64(1<<61 + 1)},
	}
	for _, c := range cases {
		got, err := Binary(c.op, c.a, c.b)
		wantVal(t, c.name, got, err, c.want)
	}
}

func TestUnary(t *testing.T) {
	cases := []struct {
		name string
		op   Op
		a    Value
		want Value
	}{
		{"-int8(-128)", OpUMinus, ScalarOf(Int8, -128), ScalarOf(Int8, 127)},
		{"-int8(5)", OpUMinus, ScalarOf(Int8, 5), ScalarOf(Int8, -5)},
		{"-uint8(5)", OpUMinus, ScalarOf(UInt8, 5), ScalarOf(UInt8, 0)},
		{"-int64 min", OpUMinus, New([]int{1, 1}, []int64{math.MinInt64}), New([]int{1, 1}, []int64{math.MaxInt64})},
		{"-double", OpUMinus, Row(1, -2), Row(-1, 2)},
		{"-true", OpUMinus, Bool(true), Scalar(-1)},
		{"-'a'", OpUMinus, Str("a"), Scalar(-97)},
		{"-single", OpUMinus, ScalarOf(Single, 2), ScalarOf(Single, -2)},
		{"-complex", OpUMinus, Complex(1, 2), Complex(-1, -2)},
		{"+true", OpUPlus, Bool(true), Scalar(1)},
		{"+'a'", OpUPlus, Str("a"), Scalar(97)},
		{"+int8", OpUPlus, ScalarOf(Int8, 3), ScalarOf(Int8, 3)},
		{"![1 0 2]", OpNot, Row(1, 0, 2), ints(false, true, false)},
		{"!true", OpNot, Bool(true), Bool(false)},
		{"!'a'", OpNot, Str("a"), Bool(false)},
		{"![]", OpNot, Empty(), Zeros(Logical, 0, 0)},
		{"x++", OpIncr, ScalarOf(Int8, 127), ScalarOf(Int8, 127)},
		{"x--", OpDecr, Scalar(3), Scalar(2)},
		{"transpose", OpTranspose, mat([]float64{1, 2, 3}, []float64{4, 5, 6}), mat([]float64{1, 4}, []float64{2, 5}, []float64{3, 6})},
		{"ctranspose complex", OpHermitian, cplx(1+2i, 3-1i), New([]int{2, 1}, []complex128{1 - 2i, 3 + 1i})},
		{"transpose complex", OpTranspose, cplx(1+2i, 3-1i), New([]int{2, 1}, []complex128{1 + 2i, 3 - 1i})},
		{"transpose string", OpHermitian, Str("ab"), NewChar([]int{2, 1}, []byte("ab"))},
		{"transpose cell", OpTranspose, CellRow(Scalar(1), Scalar(2)), CellFrom([]int{2, 1}, []Value{Scalar(1), Scalar(2)})},
	}
	for _, c := range cases {
		got, err := Unary(c.op, c.a)
		wantVal(t, c.name, got, err, c.want)
	}
	got, err := Unary(OpTranspose, Zeros(Double, 2, 2, 2))
	wantErr(t, "N-d transpose", got, err, "transpose not defined for N-D objects")
	got, err = Unary(OpUMinus, NewCell(1, 1))
	wantErr(t, "-cell", got, err, "unary operator '-' not implemented for 'cell' operands")
	got, err = Unary(OpNot, NewStruct())
	wantErr(t, "!struct", got, err, "unary operator '!' not implemented for 'scalar struct' operands")
}

func TestBroadcasting(t *testing.T) {
	col := Col(10, 20)
	row := Row(1, 2, 3)
	got, err := Binary(OpAdd, col, row)
	wantVal(t, "col+row", got, err, mat([]float64{11, 12, 13}, []float64{21, 22, 23}))
	got, err = Binary(OpSub, row, col)
	wantVal(t, "row-col", got, err, mat([]float64{-9, -8, -7}, []float64{-19, -18, -17}))
	m := mat([]float64{1, 2, 3}, []float64{4, 5, 6})
	got, err = Binary(OpElMul, m, row)
	wantVal(t, "mat.*row", got, err, mat([]float64{1, 4, 9}, []float64{4, 10, 18}))
	got, err = Binary(OpElDiv, m, col)
	wantVal(t, "mat./col", got, err, mat([]float64{0.1, 0.2, 0.3}, []float64{0.2, 0.25, 0.3}))
	// N-d: 2x1x2 with 1x3 -> 2x3x2
	a := New([]int{2, 1, 2}, []float64{1, 2, 3, 4})
	got, err = Binary(OpAdd, a, Row(10, 20, 30))
	wantVal(t, "N-d", got, err, New([]int{2, 3, 2}, []float64{11, 12, 21, 22, 31, 32, 13, 14, 23, 24, 33, 34}))
	// empties
	got, err = Binary(OpAdd, Zeros(Double, 0, 3), Scalar(1))
	wantVal(t, "0x3+1", got, err, Zeros(Double, 0, 3))
	got, err = Binary(OpAdd, Zeros(Double, 0, 3), Row(1, 2, 3))
	wantVal(t, "0x3+1x3", got, err, Zeros(Double, 0, 3))
	got, err = Binary(OpAdd, Zeros(Double, 1, 0), Col(1, 2))
	wantVal(t, "1x0+2x1", got, err, Zeros(Double, 2, 0))
	got, err = Binary(OpAdd, Empty(), Row(1, 2))
	wantErr(t, "[]+1x2", got, err, "operator +: nonconformant arguments (op1 is 0x0, op2 is 1x2)")
	// comparison and logical broadcast
	got, err = Binary(OpGt, col, Row(5, 15, 25))
	wantVal(t, "col>row", got, err, New([]int{2, 3}, []bool{true, true, false, true, false, false}))
	got, err = Binary(OpElAnd, Col(1, 0), Row(1, 0))
	wantVal(t, "col&row", got, err, New([]int{2, 2}, []bool{true, false, false, false}))

	var n int
	rd, ok := Broadcast([]int{2, 1}, []int{1, 3}, func(out, ia, ib int) {
		if ia != out%2 || ib != out/2 {
			t.Errorf("Broadcast visit(%d,%d,%d)", out, ia, ib)
		}
		n++
	})
	if !ok || !dimsEqual(rd, []int{2, 3}) || n != 6 {
		t.Errorf("Broadcast = %v %v, %d visits", rd, ok, n)
	}
	if _, ok := Broadcast([]int{2, 2}, []int{1, 3}, nil); ok {
		t.Error("Broadcast should fail")
	}
}

func TestFloatArith(t *testing.T) {
	cases := []struct {
		name string
		op   Op
		a, b Value
		want Value
	}{
		{"1/0", OpDiv, Scalar(1), Scalar(0), Scalar(inf)},
		{"-1/0", OpDiv, Scalar(-1), Scalar(0), Scalar(-inf)},
		{"0/0", OpDiv, Scalar(0), Scalar(0), Scalar(nan)},
		{"2\\6", OpLeftDiv, Scalar(2), Scalar(6), Scalar(3)},
		{"2.\\[2 4]", OpElLeftDiv, Scalar(2), Row(2, 4), Row(1, 2)},
		{"2\\[2 4]", OpLeftDiv, Scalar(2), Row(2, 4), Row(1, 2)},
		{"[2 4]/2", OpDiv, Row(2, 4), Scalar(2), Row(1, 2)},
		{"0^0", OpPow, Scalar(0), Scalar(0), Scalar(1)},
		{"2^-1", OpPow, Scalar(2), Scalar(-1), Scalar(0.5)},
		{"2^10", OpPow, Scalar(2), Scalar(10), Scalar(1024)},
		{"(-8)^(1/3)", OpPow, Scalar(-8), Scalar(1.0 / 3), Complex(1, math.Sqrt(3))},
		{"(-2)^2", OpPow, Scalar(-2), Scalar(2), Scalar(4)},
		{"(-2)^-1", OpPow, Scalar(-2), Scalar(-1), Scalar(-0.5)},
		{"[4 -4].^0.5", OpElPow, Row(4, -4), Scalar(0.5), cplx(2, complex(0, 2))},
		{"2.^[1 2 3]", OpElPow, Scalar(2), Row(1, 2, 3), Row(2, 4, 8)},
		{"single pow", OpPow, ScalarOf(Single, 2), Scalar(3), ScalarOf(Single, 8)},
		{"single neg frac", OpPow, ScalarOf(Single, -4), Scalar(0.5), New([]int{1, 1}, []complex64{complex(0, 2)})},
		{"true^2", OpPow, Bool(true), Scalar(2), Scalar(1)},
		{"single precision", OpAdd, ScalarOf(Single, 0.1), Scalar(0.2), New([]int{1, 1}, []float32{float32(float64(float32(0.1)) + 0.2)})},
		{"scalar*matrix", OpMul, Scalar(2), mat([]float64{1, 2}, []float64{3, 4}), mat([]float64{2, 4}, []float64{6, 8})},
		{"matrix*scalar int", OpMul, Row(1.4, 2.6), ScalarOf(Int8, 2), cv(Int8, 3, 5)},
	}
	for _, c := range cases {
		got, err := Binary(c.op, c.a, c.b)
		wantVal(t, c.name, got, err, c.want)
	}
}

func TestComplexArith(t *testing.T) {
	cases := []struct {
		name string
		op   Op
		a, b Value
		want Value
	}{
		{"(1+2i)*(1-2i) narrows", OpMul, Complex(1, 2), Complex(1, -2), Scalar(5)},
		{"(1+2i)+(1-2i) narrows", OpAdd, Complex(1, 2), Complex(1, -2), Scalar(2)},
		// Complex powers use the polar form: i^2 is not exactly -1.
		{"i^2", OpPow, Complex(0, 1), Scalar(2), Complex(-1, 1.2246467991473515e-16)},
		{"(1+2i)^2", OpPow, Complex(1, 2), Scalar(2), Complex(-3, 4)},
		{"i-i partial", OpSub, cplx(1i, 2), cplx(1i, 1i), cplx(0, 2-1i)},
		{"complex+real", OpAdd, Complex(1, 2), Scalar(1), Complex(2, 2)},
		{"complex/real", OpDiv, Complex(2, 4), Scalar(2), Complex(1, 2)},
		{"complex/0", OpDiv, Complex(1, 2), Scalar(0), Complex(inf, inf)},
		{"complex/complex", OpDiv, Complex(1, 2), Complex(3, 4), Complex(0.44, 0.08)},
		{"complex single", OpAdd, Complex(1, 2), ScalarOf(Single, 1), New([]int{1, 1}, []complex64{2 + 2i})},
		{"complex(1,0)+0 narrows", OpAdd, Complex(1, 0), Scalar(0), Scalar(1)},
		{"2^i", OpPow, Scalar(2), Complex(0, 1), Complex(math.Cos(math.Ln2), math.Sin(math.Ln2))},
	}
	for _, c := range cases {
		got, err := Binary(c.op, c.a, c.b)
		wantVal(t, c.name, got, err, c.want)
	}
	if !IsComplex(Complex(1, 0)) {
		t.Error("Complex(1,0) must stay complex")
	}
	if n := Narrow(Complex(1, 0)); IsComplex(n) || !same(n, Scalar(1)) {
		t.Errorf("Narrow = %s", show(n))
	}
	if n := Narrow(Complex(1, 1)); !IsComplex(n) {
		t.Error("Narrow must keep nonzero imaginary parts")
	}
}

func TestCompare(t *testing.T) {
	i64 := func(x int64) *Array { return New([]int{1, 1}, []int64{x}) }
	u64 := func(x uint64) *Array { return New([]int{1, 1}, []uint64{x}) }
	cases := []struct {
		name string
		op   Op
		a, b Value
		want bool
	}{
		{"1<2", OpLt, Scalar(1), Scalar(2), true},
		{"2<=2", OpLe, Scalar(2), Scalar(2), true},
		{"3>=4", OpGe, Scalar(3), Scalar(4), false},
		{"3>2", OpGt, Scalar(3), Scalar(2), true},
		{"1==1", OpEq, Scalar(1), Scalar(1), true},
		{"1!=1", OpNe, Scalar(1), Scalar(1), false},
		{"NaN==NaN", OpEq, Scalar(nan), Scalar(nan), false},
		{"NaN!=NaN", OpNe, Scalar(nan), Scalar(nan), true},
		{"NaN<1", OpLt, Scalar(nan), Scalar(1), false},
		{"int8==int16", OpEq, ScalarOf(Int8, 1), ScalarOf(Int16, 1), true},
		{"int8<uint8", OpLt, ScalarOf(Int8, -1), ScalarOf(UInt8, 0), true},
		{"'a'==97", OpEq, Str("a"), Scalar(97), true},
		{"true==1", OpEq, Bool(true), Scalar(1), true},
		{"single==double", OpEq, ScalarOf(Single, 0.5), Scalar(0.5), true},
		{"int64 exact ne", OpEq, i64(1<<53 + 1), i64(1 << 53), false},
		{"int64 vs double exact", OpEq, i64(1<<53 + 1), Scalar(1 << 53), false},
		{"int64 vs double gt", OpGt, i64(1<<53 + 1), Scalar(1 << 53), true},
		{"int64 max < 2^63", OpLt, i64(math.MaxInt64), Scalar(0x1p63), true},
		{"int64 vs frac", OpLt, i64(3), Scalar(3.5), true},
		{"int64 vs neg frac", OpGt, i64(-3), Scalar(-3.5), true},
		{"int64 vs NaN ne", OpNe, i64(3), Scalar(nan), true},
		{"uint64 max > int64 max", OpGt, u64(math.MaxUint64), i64(math.MaxInt64), true},
		{"uint64 max < 2^64", OpLt, u64(math.MaxUint64), Scalar(0x1p64), true},
		{"uint64 vs -1", OpGt, u64(0), i64(-1), true},
		{"uint64 2^63 == 2^63", OpEq, u64(1 << 63), Scalar(0x1p63), true},
		{"complex eq", OpEq, Complex(1, 2), Complex(1, 2), true},
		{"complex ne imag", OpNe, Complex(1, 2), Complex(1, 3), true},
		{"complex eq real", OpEq, Complex(1, 0), Scalar(1), true},
		// UNVERIFIED: ordering of complex values uses real parts only.
		{"complex lt (by magnitude)", OpLt, Complex(1, 5), Complex(2, 0), false},
	}
	for _, c := range cases {
		got, err := Binary(c.op, c.a, c.b)
		wantVal(t, c.name, got, err, Bool(c.want))
	}
	got, err := Binary(OpEq, Str("abc"), Str("abd"))
	wantVal(t, "string ==", got, err, ints(true, true, false))
	got, err = Binary(OpEq, Str("abc"), Str("abcd"))
	wantErr(t, "string == mismatch", got, err, "mx_el_eq: nonconformant arguments (op1 is 1x3, op2 is 1x4)")
}

func TestLogicalOps(t *testing.T) {
	got, err := Binary(OpElAnd, Row(1, 0, 2), Row(1, 1, 0))
	wantVal(t, "&", got, err, ints(true, false, false))
	got, err = Binary(OpElOr, Row(1, 0, 0), Row(0, 0, 5))
	wantVal(t, "|", got, err, ints(true, false, true))
	got, err = Binary(OpElAnd, Str("a"), ScalarOf(Int8, 3))
	wantVal(t, "char&int", got, err, Bool(true))
	// UNVERIFIED: NaN in & and | is an error.
	got, err = Binary(OpElAnd, Scalar(nan), Scalar(1))
	wantErr(t, "NaN&1", got, err, "invalid conversion from NaN to logical")
	got, err = Binary(OpAndAnd, Scalar(1), Row(1, 1))
	wantVal(t, "&&", got, err, Bool(true))
	got, err = Binary(OpOrOr, Scalar(0), Row(1, 0))
	wantVal(t, "||", got, err, Bool(false))
	got, err = Binary(OpOrOr, Empty(), Scalar(1))
	wantVal(t, "[]||1 (an empty operand is false)", got, err, Bool(true))
	got, err = Binary(OpAndAnd, NewCell(1, 1), Scalar(1))
	wantErr(t, "{}&&1", got, err, "invalid conversion from cell array to logical value")
}

func TestMatMul(t *testing.T) {
	a := mat([]float64{1, 2, 3}, []float64{4, 5, 6})
	b := mat([]float64{7, 8}, []float64{9, 10}, []float64{11, 12})
	got, err := Binary(OpMul, a, b)
	wantVal(t, "2x3*3x2", got, err, mat([]float64{58, 64}, []float64{139, 154}))
	got, err = Binary(OpMul, Row(1, 2, 3), Col(4, 5, 6))
	wantVal(t, "row*col", got, err, Scalar(32))
	got, err = Binary(OpMul, Col(1, 2), Row(3, 4))
	wantVal(t, "col*row", got, err, mat([]float64{3, 4}, []float64{6, 8}))
	got, err = Binary(OpMul, Zeros(Double, 3, 0), Zeros(Double, 0, 2))
	wantVal(t, "3x0*0x2", got, err, Zeros(Double, 3, 2))
	ca := New([]int{2, 2}, []complex128{1i, 0, 0, 1i})
	got, err = Binary(OpMul, ca, ca)
	wantVal(t, "complex narrows", got, err, mat([]float64{-1, 0}, []float64{0, -1}))
	got, err = Binary(OpMul, cv(Single, 1, 2), Col(3, 4))
	wantVal(t, "single*double", got, err, ScalarOf(Single, 11))
	got, err = Binary(OpMul, ints(true, true), Col(3, 4))
	wantVal(t, "logical*double", got, err, Scalar(7))
	got, err = Binary(OpMul, Row(inf, 1), Col(0, 1))
	wantVal(t, "Inf*0 stays NaN", got, err, Scalar(nan))
	got, err = Binary(OpMul, Zeros(Double, 2, 2, 2), Zeros(Double, 2, 2))
	wantErr(t, "N-d", got, err, "operator *: nonconformant arguments (op1 is 2x4, op2 is 2x2)")
}

func TestMatPowAndHooks(t *testing.T) {
	a := mat([]float64{1, 1}, []float64{1, 0})
	got, err := Binary(OpPow, a, Scalar(10))
	wantVal(t, "fib", got, err, mat([]float64{89, 55}, []float64{55, 34}))
	got, err = Binary(OpPow, a, Scalar(0))
	wantVal(t, "A^0", got, err, mat([]float64{1, 0}, []float64{0, 1}))
	got, err = Binary(OpPow, a, Scalar(1))
	wantVal(t, "A^1", got, err, a)
	got, err = Binary(OpPow, Zeros(Double, 2, 3), Scalar(2))
	wantErr(t, "nonsquare", got, err, "for x^y, only square matrix arguments are permitted and one argument must be scalar.  Use .^ for elementwise power.")

	saved := Hooks
	defer func() { Hooks = saved }()
	Hooks.LeftDivide, Hooks.RightDivide, Hooks.MatrixPower = nil, nil, nil
	if _, err = Binary(OpPow, a, Scalar(-1)); err == nil || err.Error() != "operator ^: matrix power is not wired (value.Hooks.MatrixPower is nil)" {
		t.Errorf("A^-1 unwired: %v", err)
	}
	if _, err = Binary(OpDiv, a, a); err == nil || err.Error() != "operator /: matrix division is not wired (value.Hooks.RightDivide is nil)" {
		t.Errorf("A/A unwired: %v", err)
	}
	if _, err = Binary(OpLeftDiv, a, a); err == nil || err.Error() != "operator \\: matrix division is not wired (value.Hooks.LeftDivide is nil)" {
		t.Errorf("A\\A unwired: %v", err)
	}
	mark := func(s string) func(x, y Value) (Value, error) {
		return func(x, y Value) (Value, error) { return Str(s), nil }
	}
	Hooks.LeftDivide, Hooks.RightDivide, Hooks.MatrixPower = mark("L"), mark("R"), mark("P")
	got, err = Binary(OpDiv, Scalar(1), a)
	wantVal(t, "1/A hook", got, err, Str("R"))
	got, err = Binary(OpLeftDiv, a, Col(1, 2))
	wantVal(t, "A\\b hook", got, err, Str("L"))
	got, err = Binary(OpPow, Scalar(2), a)
	wantVal(t, "2^A hook", got, err, Str("P"))
	got, err = Binary(OpPow, a, Scalar(0.5))
	wantVal(t, "A^0.5 hook", got, err, Str("P"))
}

func TestOpStrings(t *testing.T) {
	want := map[Op]string{OpAdd: "+", OpSub: "-", OpMul: "*", OpDiv: "/", OpLeftDiv: "\\", OpPow: "^",
		OpElMul: ".*", OpElDiv: "./", OpElLeftDiv: ".\\", OpElPow: ".^", OpLt: "<", OpLe: "<=",
		OpEq: "==", OpGe: ">=", OpGt: ">", OpNe: "!=", OpElAnd: "&", OpElOr: "|", OpAndAnd: "&&",
		OpOrOr: "||", OpNot: "!", OpUMinus: "-", OpUPlus: "+", OpTranspose: ".'", OpHermitian: "'",
		OpIncr: "++", OpDecr: "--"}
	for op, s := range want {
		if op.String() != s {
			t.Errorf("%d: %q want %q", op, op.String(), s)
		}
	}
	if _, err := Binary(OpNot, Scalar(1), Scalar(1)); err == nil {
		t.Error("Binary with unary op must fail")
	}
	if _, err := Unary(OpAdd, Scalar(1)); err == nil {
		t.Error("Unary with binary op must fail")
	}
	if _, err := Binary(OpAdd, nil, Scalar(1)); err == nil {
		t.Error("nil operand must fail")
	}
}
