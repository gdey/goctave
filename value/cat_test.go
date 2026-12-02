package value

import (
	"math"
	"testing"
)

func TestCat(t *testing.T) {
	A := mat([]float64{1, 2}, []float64{3, 4})
	type tc struct {
		name string
		dim  int
		vals []Value
		want Value
	}
	cases := []tc{
		{"[1 2 3]", 2, []Value{Scalar(1), Scalar(2), Scalar(3)}, Row(1, 2, 3)},
		{"[1;2]", 1, []Value{Scalar(1), Scalar(2)}, Col(1, 2)},
		{"[A A]", 2, []Value{A, A}, mat([]float64{1, 2, 1, 2}, []float64{3, 4, 3, 4})},
		{"[A;A]", 1, []Value{A, A}, mat([]float64{1, 2}, []float64{3, 4}, []float64{1, 2}, []float64{3, 4})},
		{"[A [5;6]]", 2, []Value{A, Col(5, 6)}, mat([]float64{1, 2, 5}, []float64{3, 4, 6})},
		{"[A;[5 6]]", 1, []Value{A, Row(5, 6)}, mat([]float64{1, 2}, []float64{3, 4}, []float64{5, 6})},
		{"cat(3,A,A)", 3, []Value{A, A}, New([]int{2, 2, 2}, []float64{1, 3, 2, 4, 1, 3, 2, 4})},
		{"cat(3,1,2)", 3, []Value{Scalar(1), Scalar(2)}, New([]int{1, 1, 2}, []float64{1, 2})},
		{"cat(1, 3-d)", 1, []Value{New([]int{1, 1, 2}, []float64{1, 2}), New([]int{1, 1, 2}, []float64{3, 4})}, New([]int{2, 1, 2}, []float64{1, 3, 2, 4})},
		// empties
		{"[]", 2, nil, Empty()},
		{"[[] 1 []]", 2, []Value{Empty(), Scalar(1), Empty()}, Scalar(1)},
		{"[[];[1 2]]", 1, []Value{Empty(), Row(1, 2)}, Row(1, 2)},
		{"[[] []]", 2, []Value{Empty(), Empty()}, Empty()},
		{"[zeros(1,0) 5]", 2, []Value{Zeros(Double, 1, 0), Scalar(5)}, Scalar(5)},
		{"[zeros(1,0);zeros(1,0)]", 1, []Value{Zeros(Double, 1, 0), Zeros(Double, 1, 0)}, Zeros(Double, 2, 0)},
		{"[zeros(0,3);zeros(0,3)]", 1, []Value{Zeros(Double, 0, 3), Zeros(Double, 0, 3)}, Zeros(Double, 0, 3)},
		// class promotion
		{"char wins", 2, []Value{Str("ab"), Scalar(99)}, Str("abc")},
		{"number then char", 2, []Value{Scalar(72), Str("i")}, Str("Hi")},
		{"char + int8 -> char", 2, []Value{Str("a"), ScalarOf(Int8, 98)}, Str("ab")},
		{"char + logical -> char", 2, []Value{Str("a"), Bool(true)}, NewChar([]int{1, 2}, []byte{'a', 1})},
		{"strings", 2, []Value{Str("foo"), Str("bar")}, Str("foobar")},
		{"string rows", 1, []Value{Str("abc"), Str("def")}, CharMatrix([]string{"abc", "def"})},
		{"['' 'a']", 2, []Value{Str(""), Str("a")}, Str("a")},
		{"int8 + double", 2, []Value{ScalarOf(Int8, 1), Scalar(2.6), Scalar(300)}, cv(Int8, 1, 3, 127)},
		{"double + int8", 2, []Value{Scalar(2.5), ScalarOf(Int8, 1)}, cv(Int8, 3, 1)},
		{"leftmost int wins", 2, []Value{ScalarOf(Int8, 1), ScalarOf(Int16, 300)}, cv(Int8, 1, 127)},
		{"leftmost int wins 2", 2, []Value{ScalarOf(Int16, 300), ScalarOf(Int8, 1)}, cv(Int16, 300, 1)},
		{"double, int16, int8", 2, []Value{Scalar(1), ScalarOf(Int16, 2), ScalarOf(Int8, 3)}, cv(Int16, 1, 2, 3)},
		{"int + single -> int", 2, []Value{ScalarOf(Single, 1.5), ScalarOf(UInt8, 3)}, cv(UInt8, 2, 3)},
		{"single + double", 2, []Value{Scalar(1), ScalarOf(Single, 2)}, cv(Single, 1, 2)},
		{"all logical", 2, []Value{Bool(true), Bool(false)}, ints(true, false)},
		{"logical + double", 2, []Value{Bool(true), Scalar(2)}, Row(1, 2)},
		{"logical + single", 2, []Value{Bool(true), ScalarOf(Single, 2)}, cv(Single, 1, 2)},
		{"complex + real", 2, []Value{Complex(1, 2), Scalar(3)}, cplx(1+2i, 3)},
		{"complex + single", 2, []Value{Complex(1, 2), ScalarOf(Single, 3)}, New([]int{1, 2}, []complex64{1 + 2i, 3})},
		{"int64 exact", 2, []Value{New([]int{1, 1}, []int64{math.MaxInt64}), Scalar(1)}, New([]int{1, 2}, []int64{math.MaxInt64, 1})},
		// UNVERIFIED: [true, []] is double because [] takes part in the class.
		{"[true []]", 2, []Value{Bool(true), Empty()}, Scalar(1)},
		// cells
		{"[c1 c2]", 2, []Value{CellRow(Scalar(1)), CellRow(Str("a"), Scalar(2))}, CellRow(Scalar(1), Str("a"), Scalar(2))},
		{"[c 1] wraps", 2, []Value{CellRow(Scalar(1)), Scalar(2)}, CellRow(Scalar(1), Scalar(2))},
		{"[1 c] wraps", 2, []Value{Str("x"), CellRow(Scalar(1))}, CellRow(Str("x"), Scalar(1))},
		{"[c []] skips", 2, []Value{CellRow(Scalar(1)), Empty()}, CellRow(Scalar(1))},
		{"[c {}]", 2, []Value{CellRow(Scalar(1)), NewCell(0, 0)}, CellRow(Scalar(1))},
		{"[c;c]", 1, []Value{CellRow(Scalar(1), Scalar(2)), CellRow(Scalar(3), Scalar(4))}, CellFrom([]int{2, 2}, []Value{Scalar(1), Scalar(3), Scalar(2), Scalar(4)})},
		{"[c fh] wraps handle", 2, []Value{CellRow(Scalar(1)), Str("f")}, CellRow(Scalar(1), Str("f"))},
	}
	for _, c := range cases {
		got, err := Cat(c.dim, c.vals...)
		wantVal(t, c.name, got, err, c.want)
	}
	got, err := HorzCat(Scalar(1), Scalar(2))
	wantVal(t, "HorzCat", got, err, Row(1, 2))
	got, err = VertCat(Scalar(1), Scalar(2))
	wantVal(t, "VertCat", got, err, Col(1, 2))
	got, _ = HorzCat(StrDQ("a"), Str("b"))
	if !got.(*Array).IsDQ() || Str("b").IsDQ() {
		t.Error("dq flag")
	}
}

func TestCatErrors(t *testing.T) {
	// The function forms (cat, horzcat, vertcat) do not name the
	// dimensions; the matrix-expression forms do.
	cases := []struct {
		name    string
		dim     int
		vals    []Value
		want    string
		bracket string
	}{
		{"horz", 2, []Value{Row(1, 2), Col(3, 4)}, "cat: dimension mismatch", "horizontal dimensions mismatch (1x2 vs 2x1)"},
		{"vert", 1, []Value{Row(1, 2), Row(1, 2, 3)}, "cat: dimension mismatch", "vertical dimensions mismatch (1x2 vs 1x3)"},
		{"accumulated", 2, []Value{Scalar(1), Scalar(2), Col(3, 4)}, "cat: dimension mismatch", "horizontal dimensions mismatch (1x2 vs 2x1)"},
		{"accumulated vert", 1, []Value{Row(1, 2), Row(3, 4), Scalar(5)}, "cat: dimension mismatch", "vertical dimensions mismatch (2x2 vs 1x1)"},
		{"misfit empty", 1, []Value{Zeros(Double, 0, 2), Row(1, 2, 3)}, "cat: dimension mismatch", "vertical dimensions mismatch (0x2 vs 1x3)"},
		{"fh", 2, []Value{NewFuncHandle("f", nil), Row(1, 2)}, "octave_base_value::resize (): wrong type argument 'function handle'", ""},
		{"struct+matrix", 2, []Value{NewStruct(), Row(1, 2)}, "concatenation operator not implemented for 'struct' by 'matrix' operations", ""},
		{"int+complex", 2, []Value{ScalarOf(Int8, 1), Complex(1, 1)}, "concatenation operator not implemented for 'int8 scalar' by 'complex scalar' operations", ""},
		{"char+complex", 2, []Value{Str("a"), Complex(1, 2)}, "octave_base_value::char_array_value(): wrong type argument 'complex scalar'", ""},
		{"cells", 2, []Value{NewCell(1, 2), NewCell(2, 1)}, "cat: dimension mismatch", "horizontal dimensions mismatch (1x2 vs 2x1)"},
	}
	for _, c := range cases {
		got, err := Cat(c.dim, c.vals...)
		wantErr(t, c.name, got, err, c.want)
		if c.bracket == "" {
			c.bracket = c.want
		}
		if c.dim == 2 {
			got, err = MatHorzCat(c.vals...)
		} else {
			got, err = MatVertCat(c.vals...)
		}
		wantErr(t, c.name+" (matrix expression)", got, err, c.bracket)
	}
	// 1x0 and 0x1 operands are skipped in a matrix expression only.
	got, err := MatHorzCat(Zeros(Double, 1, 0), Col(1, 2))
	wantVal(t, "[zeros(1,0) [1;2]]", got, err, Col(1, 2))
	got, err = Cat(1, Zeros(Double, 1, 0), Row(1, 2))
	wantErr(t, "cat(1, zeros(1,0), [1 2])", got, err, "cat: dimension mismatch")
	// Numbers concatenated with characters are truncated to 32 bits and
	// keep their low byte.
	got, err = MatHorzCat(Str("a"), Row(66.7, 300, -1, math.NaN()))
	wantVal(t, "['a' 66.7 300 -1 NaN]", got, err, NewChar([]int{1, 5}, []byte{'a', 66, 44, 255, 0}))
	// A complex concatenation with zero imaginary parts is real.
	got, err = MatHorzCat(New([]int{1, 1}, []complex128{complex(3, 0)}), Scalar(1))
	wantVal(t, "[complex(3,0) 1]", got, err, Row(3, 1))
}

func TestCatStructs(t *testing.T) {
	a := NewStruct().Set("x", Scalar(1)).Set("y", Str("a"))
	b := NewStruct().Set("y", Str("b")).Set("x", Scalar(2))
	got, err := HorzCat(a, b, Empty())
	if err != nil {
		t.Fatal(err)
	}
	s := got.(*Struct)
	if !dimsEqual(s.Dims(), []int{1, 2}) {
		t.Fatalf("dims %v", s.Dims())
	}
	xs, _ := GetField(s, "x")
	ys, _ := GetField(s, "y")
	if !same(xs[0], Scalar(1)) || !same(xs[1], Scalar(2)) || !same(ys[1], Str("b")) {
		t.Errorf("fields %v %v", xs, ys)
	}
	if _, err = HorzCat(a, NewStruct().Set("z", Scalar(1))); err == nil {
		t.Error("field mismatch must fail")
	}
	got, err = VertCat(a, b)
	if err != nil || !dimsEqual(got.Dims(), []int{2, 1}) {
		t.Errorf("vertcat structs: %v", err)
	}
}

// Octave pads strings of different lengths with blanks when they are
// concatenated vertically (verified against Octave 11.3.0:
// ['abc'; 'de'] is not an error).
func TestVertCatCharPadding(t *testing.T) {
	got, err := VertCat(Str("abc"), Str("de"))
	if err != nil {
		t.Fatal(err)
	}
	a := got.(*Array)
	if a.Class() != Char || a.Dims()[0] != 2 || a.Dims()[1] != 3 {
		t.Fatalf("got %v %v", a.Class(), a.Dims())
	}
	raw, _ := Data[uint8](a)
	if string(raw) != "adbec " {
		t.Fatalf("data = %q", raw)
	}
	if _, err := VertCat(Str("abc"), Row(1, 2)); err == nil {
		t.Fatal("char over numeric of another width must stay an error")
	}
}

func TestRangeMark(t *testing.T) {
	r, err := Range(0, 0.25, 1)
	if err != nil {
		t.Fatal(err)
	}
	if b, inc, lim, ok := r.RangeParams(); !r.IsRange() || !ok || b != 0 || inc != 0.25 || lim != 1 {
		t.Fatalf("range params = %v %v %v %v", b, inc, lim, ok)
	}
	if Row(1, 2, 3).IsRange() {
		t.Fatal("ordinary row marked as range")
	}
	neg, _ := Unary(OpUMinus, r)
	sum, _ := Binary(OpAdd, r, Scalar(1))
	sub, _ := Index(r, []Idx{IdxInt(2)})
	for name, v := range map[string]Value{"negation": neg, "sum": sum, "index": sub, "drop": r.DropRange()} {
		if v.(*Array).IsRange() {
			t.Errorf("%s keeps the range mark", name)
		}
	}
	if !r.IsRange() {
		t.Fatal("operations on a range must not clear its own mark")
	}
	// In-place assignment turns an unshared range into an ordinary array.
	r2, _ := Range(1, 1, 5)
	out, err := IndexAssignInPlace(r2, []Idx{IdxInt(2)}, Scalar(9))
	if err != nil {
		t.Fatal(err)
	}
	if out.(*Array).IsRange() {
		t.Fatal("assigned range still marked")
	}
	// A shared range is copied by the assignment and keeps its own mark.
	r3, _ := Range(1, 1, 5)
	Share(r3)
	out, _ = IndexAssignInPlace(r3, []Idx{IdxInt(2)}, Scalar(9))
	if out.(*Array).IsRange() || !r3.IsRange() || r3.Float(1) != 2 {
		t.Fatal("shared range: wrong mark or aliasing")
	}
}
