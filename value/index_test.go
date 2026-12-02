package value

import (
	"math"
	"testing"
)

func m33() *Array {
	return mat([]float64{1, 2, 3}, []float64{4, 5, 6}, []float64{7, 8, 9})
}

func TestIndexRead(t *testing.T) {
	A := m33()
	row := Row(10, 20, 30, 40)
	col := Col(10, 20, 30, 40)
	nd := New([]int{2, 2, 2}, []float64{1, 2, 3, 4, 5, 6, 7, 8})
	cases := []struct {
		name string
		v    Value
		idx  []Idx
		want Value
	}{
		{"A(2,3)", A, idx(2, 3), Scalar(6)},
		{"A(5) linear", A, idx(5), Scalar(5)},
		{"A(:) column", A, idx(":"), Col(1, 4, 7, 2, 5, 8, 3, 6, 9)},
		{"row(:) column", row, idx(":"), col},
		{"A(2,:)", A, idx(2, ":"), Row(4, 5, 6)},
		{"A(:,2)", A, idx(":", 2), Col(2, 5, 8)},
		{"A([1 3],[1 3])", A, idx([]int{1, 3}, []int{1, 3}), mat([]float64{1, 3}, []float64{7, 9})},
		{"A([3 1],:) reorder", A, idx([]int{3, 1}, ":"), mat([]float64{7, 8, 9}, []float64{1, 2, 3})},
		{"A([1 1],1) repeat", A, idx([]int{1, 1}, 1), Col(1, 1)},
		{"A([1 2;3 4]) index shape", A, idx(mat([]float64{1, 2}, []float64{3, 4})), mat([]float64{1, 4}, []float64{7, 2})},
		{"A([1 2 3]) matrix src, row idx", A, idx([]int{1, 2, 3}), Row(1, 4, 7)},
		{"A([1;2;3]) matrix src, col idx", A, idx(Col(1, 2, 3)), Col(1, 4, 7)},
		{"row([1;2]) keeps row", row, idx(Col(1, 2)), Row(10, 20)},
		{"col([1 2]) keeps col", col, idx([]int{1, 2}), Col(10, 20)},
		{"scalar([1 1 1]) index shape", Scalar(5), idx([]int{1, 1, 1}), Row(5, 5, 5)},
		{"scalar([1;1])", Scalar(5), idx(Col(1, 1)), Col(5, 5)},
		{"row([]) 0x0", row, idx(Empty()), Empty()},
		{"row(1:0) 1x0", row, idx(IdxRange(1, 0)), Zeros(Double, 1, 0)},
		{"A([]) 0x0", A, idx(Empty()), Empty()},
		{"A(zeros(1,0))", A, idx(Zeros(Double, 1, 0)), Zeros(Double, 1, 0)},
		{"A(1,[])", A, idx(1, Empty()), Zeros(Double, 1, 0)},
		{"A(:,:)", A, idx(":", ":"), A},
		{"A(2,3,1) extra one", A, idx(2, 3, 1), Scalar(6)},
		{"A(:,:,1)", A, idx(":", ":", 1), A},
		{"nd(2,3) folds", nd, idx(2, 3), Scalar(6)},
		{"nd(:,:,2)", nd, idx(":", ":", 2), mat([]float64{5, 7}, []float64{6, 8})},
		{"nd(1,:) folds", nd, idx(1, ":"), Row(1, 3, 5, 7)},
		{"nd(2,1,:) keeps 3-d", nd, idx(2, 1, ":"), New([]int{1, 1, 2}, []float64{2, 6})},
		{"nd(7)", nd, idx(7), Scalar(7)},
		{"logical mask row", row, idx(ints(true, false, true, false)), Row(10, 30)},
		{"logical mask short", row, idx(ints(false, true)), Row(20)},
		{"logical matrix mask -> column", A, idx(New([]int{3, 3}, []bool{true, false, false, false, true, false, false, false, true})), Col(1, 5, 9)},
		{"logical row mask on matrix -> row", A, idx(ints(true, false, true)), Row(1, 7)},
		{"logical in subscripts", A, idx(ints(true, false, true), ":"), mat([]float64{1, 2, 3}, []float64{7, 8, 9})},
		{"all-false mask", row, idx(ints(false, false, false, false)), Zeros(Double, 1, 0)},
		{"string index", Str("hello"), idx([]int{1, 5}), Str("ho")},
		{"int array index keeps class", cv(Int8, 1, 2, 3), idx(2), ScalarOf(Int8, 2)},
		{"int-class subscripts", row, idx(cv(Int32, 4, 1)), Row(40, 10)},
		{"logical array keeps class", ints(true, false), idx(2), Bool(false)},
		{"complex element narrows", cplx(1+2i, 3), idx(2), Scalar(3)},
		{"complex element stays", cplx(1+2i, 3), idx(1), Complex(1, 2)},
		{"x() is x", A, nil, A},
	}
	for _, c := range cases {
		got, err := Index(c.v, c.idx)
		wantVal(t, c.name, got, err, c.want)
	}
}

func TestIndexErrors(t *testing.T) {
	A := m33()
	row := Row(1, 2, 3, 4)
	cases := []struct {
		name string
		v    Value
		idx  []Idx
		want string
	}{
		{"A(5,1)", A, idx(5, 1), "index (5,_): out of bound 3 (dimensions are 3x3)"},
		{"A(1,4)", A, idx(1, 4), "index (_,4): out of bound 3 (dimensions are 3x3)"},
		{"A(10)", A, idx(10), "index (10): out of bound 9 (dimensions are 3x3)"},
		{"A(0,1)", A, idx(0, 1), "index (0,_): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"A(1,0)", A, idx(1, 0), "index (_,0): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"row(0)", row, idx(0), "index (0): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"row([5 9 6]) reports the largest", row, idx([]int{5, 9, 6}), "index (9): out of bound 4 (dimensions are 1x4)"},
		{"A(1,1,2)", A, idx(1, 1, 2), "index (_,_,2): out of bound 1 (dimensions are 3x3)"},
		{"mask too long", row, idx(ints(false, false, false, false, true)), "index (5): out of bound 4 (dimensions are 1x4)"},
		{"fh(1)", NewFuncHandle("f", nil), idx(1), "'()' undefined for arguments of type 'function handle'"},
	}
	for _, c := range cases {
		got, err := Index(c.v, c.idx)
		wantErr(t, c.name, got, err, c.want)
	}
	_, err := Index(A, idx(5, 1))
	if e := err.(*Error); e.ID != IDOutOfBounds {
		t.Errorf("ID = %q", e.ID)
	}
	if got := WithVarName(err, "x").Error(); got != "x(5,_): out of bound 3 (dimensions are 3x3)" {
		t.Errorf("WithVarName = %q", got)
	}
	// Invalid subscript values are reported by IdxOf, with the value as
	// Octave prints it; IdxErrAt places it and WithVarName names the
	// variable.
	for _, c := range []struct {
		bad  Value
		want string
	}{
		{Scalar(1.5), "index (1.5): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{Scalar(2.0000001), "index (2+1e-07): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{Scalar(0), "index (0): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{Row(1, -2), "index (-2): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{Scalar(nan), "index (nan): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{Scalar(math.Inf(-1)), "index (-inf): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{Complex(1, 2), "index (1+2i): subscripts must be real (forgot to initialize i or j?)"},
		{NewCell(1, 1), "index (<cell>): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{NewStruct(), "index (<scalar struct>): subscripts must be either integers 1 to (2^63)-1 or logicals"},
	} {
		_, err := IdxOf(c.bad)
		if err == nil || err.Error() != c.want {
			t.Errorf("IdxOf(%s): %v, want %q", show(c.bad), err, c.want)
			continue
		}
		if e := err.(*Error); e.ID != IDBadIndex {
			t.Errorf("IdxOf(%s): ID = %q", show(c.bad), e.ID)
		}
	}
	_, err = IdxOf(Scalar(1.5))
	if got := WithVarName(IdxErrAt(err, 1, 2), "x").Error(); got != "x(_,1.5): subscripts must be either integers 1 to (2^63)-1 or logicals" {
		t.Errorf("IdxErrAt = %q", got)
	}
	ix, _ := IdxOf(Row(3, 7, 2))
	if ix.Max() != 7 || ix.Len(100) != 3 || ix.IsColon() || !Colon().IsColon() || Colon().Len(9) != 9 {
		t.Error("Idx accessors wrong")
	}
}

func TestIndexAssign(t *testing.T) {
	A := m33()
	cases := []struct {
		name string
		v    Value
		idx  []Idx
		rhs  Value
		want Value
	}{
		{"x(2)=9", Row(1, 2, 3), idx(2), Scalar(9), Row(1, 9, 3)},
		{"A(2,3)=0", A, idx(2, 3), Scalar(0), mat([]float64{1, 2, 3}, []float64{4, 5, 0}, []float64{7, 8, 9})},
		{"A(:,1)=0 scalar expansion", A, idx(":", 1), Scalar(0), mat([]float64{0, 2, 3}, []float64{0, 5, 6}, []float64{0, 8, 9})},
		{"A(2,:)=row", A, idx(2, ":"), Row(-1, -2, -3), mat([]float64{1, 2, 3}, []float64{-1, -2, -3}, []float64{7, 8, 9})},
		{"A(2,:)=col (singletons ignored)", A, idx(2, ":"), Col(-1, -2, -3), mat([]float64{1, 2, 3}, []float64{-1, -2, -3}, []float64{7, 8, 9})},
		{"A(:)=0", A, idx(":"), Scalar(0), Zeros(Double, 3, 3)},
		{"A(:)=1:9 keeps shape", A, idx(":"), Row(1, 2, 3, 4, 5, 6, 7, 8, 9), mat([]float64{1, 4, 7}, []float64{2, 5, 8}, []float64{3, 6, 9})},
		{"A([1 9])=[5 6]", A, idx([]int{1, 9}), Row(5, 6), mat([]float64{5, 2, 3}, []float64{4, 5, 6}, []float64{7, 8, 6})},
		{"dup index last wins", Row(1, 2), idx([]int{1, 1}), Row(5, 6), Row(6, 2)},
		// growth
		{"row grows", Row(1, 2), idx(5), Scalar(9), Row(1, 2, 0, 0, 9)},
		{"col grows", Col(1, 2), idx(4), Scalar(9), Col(1, 2, 0, 9)},
		{"[] grows to row", Empty(), idx(3), Scalar(7), Row(0, 0, 7)},
		{"nil grows to row", nil, idx(2), Scalar(7), Row(0, 7)},
		{"scalar grows to row", Scalar(1), idx(3), Scalar(7), Row(1, 0, 7)},
		{"1x0 grows to row", Zeros(Double, 1, 0), idx(2), Scalar(7), Row(0, 7)},
		{"0x1 grows to row", Zeros(Double, 0, 1), idx(2), Scalar(7), Row(0, 7)},
		{"A(4,4)=1 grows matrix", mat([]float64{1, 2}, []float64{3, 4}), idx(3, 3), Scalar(9), mat([]float64{1, 2, 0}, []float64{3, 4, 0}, []float64{0, 0, 9})},
		{"A(:,3)=col adds column", mat([]float64{1, 2}, []float64{3, 4}), idx(":", 3), Col(5, 6), mat([]float64{1, 2, 5}, []float64{3, 4, 6})},
		{"A(3,:)=row adds row", mat([]float64{1, 2}, []float64{3, 4}), idx(3, ":"), Row(5, 6), mat([]float64{1, 2}, []float64{3, 4}, []float64{5, 6})},
		{"[](2,3)=5", Empty(), idx(2, 3), Scalar(5), mat([]float64{0, 0, 0}, []float64{0, 0, 5})},
		{"[](:,1)=col", Empty(), idx(":", 1), Col(1, 2, 3), Col(1, 2, 3)},
		{"[](2,:)=row", Empty(), idx(2, ":"), Row(1, 2), mat([]float64{0, 0}, []float64{1, 2})},
		{"[](:,:)=A", Empty(), idx(":", ":"), A, A},
		{"x(1,1,2)=5 grows to 3-d", Scalar(1), idx(1, 1, 2), Scalar(5), New([]int{1, 1, 2}, []float64{1, 5})},
		{"x([])=5 no-op", Row(1, 2), idx(Empty()), Scalar(5), Row(1, 2)},
		{"logical mask assign", Row(1, 2, 3, 4), idx(ints(true, false, true, false)), Scalar(0), Row(0, 2, 0, 4)},
		{"logical mask vector rhs", Row(1, 2, 3, 4), idx(ints(false, true, false, true)), Row(8, 9), Row(1, 8, 3, 9)},
		{"nd folded assign", New([]int{2, 2, 2}, []float64{1, 2, 3, 4, 5, 6, 7, 8}), idx(1, 3), Scalar(0), New([]int{2, 2, 2}, []float64{1, 2, 3, 4, 0, 6, 7, 8})},
		// class rules
		{"int8 <- double keeps int8, saturates", cv(Int8, 1, 2, 3), idx(2), Scalar(300.7), cv(Int8, 1, 127, 3)},
		{"double <- int8 stays double", Row(1.4, 2, 300), idx(2), ScalarOf(Int8, 5), Row(1.4, 5, 300)},
		{"int8 <- int16 keeps int8", cv(Int8, 1, 2), idx(1), ScalarOf(Int16, 500), cv(Int8, 127, 2)},
		{"double <- single stays double", Row(1, 2), idx(1), ScalarOf(Single, 5), Row(5, 2)},
		{"double <- logical stays double", Row(1, 2), idx(1), Bool(true), Row(1, 2)},
		{"logical <- logical", ints(true, true), idx(1), Bool(false), ints(false, true)},
		{"logical <- double stays logical", ints(true, false), idx(2), Scalar(5), ints(true, true)},
		{"double <- char stays double", Row(1, 2), idx(1), Str("a"), Row(97, 2)},
		{"char <- double stays char", Str("abc"), idx(2), Scalar(65.6), Str("aBc")},
		{"char <- int8 becomes double", Str("abc"), idx(2), ScalarOf(Int8, 66), Row(97, 66, 99)},
		{"char <- char", Str("abc"), idx(2), Str("X"), Str("aXc")},
		{"char grows with \\0", Str("ab"), idx(4), Str("d"), NewChar([]int{1, 4}, []byte{'a', 'b', 0, 'd'})},
		{"[] adopts int8", Empty(), idx(2), ScalarOf(Int8, 5), cv(Int8, 0, 5)},
		{"[] adopts char", Empty(), idx([]int{1, 2, 3}), Str("abc"), Str("abc")},
		{"[] adopts logical", Empty(), idx(2), Bool(true), ints(false, true)},
		{"double <- complex widens", Row(1, 2), idx(1), Complex(0, 1), cplx(1i, 2)},
		{"complex <- real narrows when possible", cplx(1i, 2), idx(1), Scalar(5), Row(5, 2)},
		{"complex <- real stays complex", cplx(1i, 2i), idx(1), Scalar(5), cplx(5, 2i)},
		{"single <- complex", cv(Single, 1, 2), idx(1), Complex(0, 1), New([]int{1, 2}, []complex64{1i, 2})},
	}
	for _, c := range cases {
		var before string
		if c.v != nil {
			before = show(c.v)
		}
		got, err := IndexAssign(c.v, c.idx, c.rhs)
		wantVal(t, c.name, got, err, c.want)
		if c.v != nil && show(c.v) != before {
			t.Errorf("%s: IndexAssign modified its argument", c.name)
		}
		// The in-place variant must give the same answer on a private copy.
		var cp Value
		if c.v != nil {
			cp = Clone(c.v)
		}
		got, err = IndexAssignInPlace(cp, c.idx, c.rhs)
		wantVal(t, c.name+" (in place)", got, err, c.want)
	}
}

func TestIndexAssignErrors(t *testing.T) {
	A := m33()
	cases := []struct {
		name string
		v    Value
		idx  []Idx
		rhs  Value
		want string
	}{
		{"count mismatch", Row(1, 2, 3, 4), idx([]int{1, 2, 3}), Row(1, 2), "=: nonconformant arguments (op1 is 3x1, op2 is 1x2)"},
		{"A(1,:)=2 elems", A, idx(1, ":"), Row(1, 2), "=: nonconformant arguments (op1 is 1x3, op2 is 1x2)"},
		{"A(1:2,1:2)=row", A, idx([]int{1, 2}, []int{1, 2}), Row(1, 2, 3, 4), "=: nonconformant arguments (op1 is 2x2, op2 is 1x4)"},
		{"x(2)=1x0", Row(1, 2), idx(2), Zeros(Double, 1, 0), "=: nonconformant arguments (op1 is 1x1, op2 is 1x0)"},
		{"A(:)=wrong", A, idx(":"), Row(1, 2), "=: nonconformant arguments (op1 is 9x1, op2 is 1x2)"},
		{"matrix linear growth", A, idx(12), Scalar(1), "Invalid resizing operation or ambiguous assignment to an out-of-bounds array element"},
		{"folded growth", Zeros(Double, 2, 2, 2), idx(3, 5), Scalar(1), "Invalid resizing operation or ambiguous assignment to an out-of-bounds array element"},
		{"x(0)=1", Row(1, 2), idx(0), Scalar(1), "index (0): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"A(0,1)=1", A, idx(0, 1), Scalar(1), "index (0,_): subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"matrix <- cell", Row(1, 2), idx(1), NewCell(1, 1), "operator =: no conversion for assignment of 'cell' to indexed 'matrix'"},
		{"int8 <- complex", cv(Int8, 1, 2), idx(1), Complex(0, 1), "operator =: no conversion for assignment of 'complex scalar' to indexed 'int8 matrix'"},
	}
	for _, c := range cases {
		before := show(c.v)
		got, err := IndexAssign(c.v, c.idx, c.rhs)
		wantErr(t, c.name, got, err, c.want)
		cp := Clone(c.v)
		got, err = IndexAssignInPlace(cp, c.idx, c.rhs)
		wantErr(t, c.name+" (in place)", got, err, c.want)
		if show(cp) != before {
			t.Errorf("%s: failed in-place assignment modified its argument", c.name)
		}
	}
}

func TestDelete(t *testing.T) {
	A := m33()
	cases := []struct {
		name string
		v    Value
		idx  []Idx
		want Value
	}{
		{"row(2)=[]", Row(1, 2, 3), idx(2), Row(1, 3)},
		{"col(2)=[]", Col(1, 2, 3), idx(2), Col(1, 3)},
		{"row([1 3])=[]", Row(1, 2, 3), idx([]int{1, 3}), Row(2)},
		{"row(1:3)=[]", Row(1, 2, 3), idx([]int{1, 2, 3}), Zeros(Double, 1, 0)},
		{"matrix linear delete flattens to row", A, idx(2), Row(1, 7, 2, 5, 8, 3, 6, 9)},
		{"mask delete", Row(1, 2, 3, 4), idx(ints(true, false, true, false)), Row(2, 4)},
		{"matrix non-contiguous delete gives a column", A, idx([]int{1, 5}), Col(4, 7, 2, 8, 3, 6, 9)},
		{"x([])=[] unchanged", A, idx(Empty()), A},
		{"A(2,:)=[]", A, idx(2, ":"), mat([]float64{1, 2, 3}, []float64{7, 8, 9})},
		{"A(:,[1 3])=[]", A, idx(":", []int{1, 3}), Col(2, 5, 8)},
		{"A(:,1:3)=[]", A, idx(":", []int{1, 2, 3}), Zeros(Double, 3, 0)},
		{"A(:,:)=[]", A, idx(":", ":"), Zeros(Double, 0, 3)},
		{"string delete", Str("hello"), idx([]int{1, 2}), Str("llo")},
		{"cell delete", CellRow(Scalar(1), Scalar(2), Scalar(3)), idx(2), CellRow(Scalar(1), Scalar(3))},
		{"nd(:,:,1)=[]", New([]int{2, 2, 2}, []float64{1, 2, 3, 4, 5, 6, 7, 8}), idx(":", ":", 1), mat([]float64{5, 7}, []float64{6, 8})},
		// UNVERIFIED: x(:) = [] gives 0x0.
		{"x(:)=[]", Row(1, 2, 3), idx(":"), Empty()},
	}
	for _, c := range cases {
		before := show(c.v)
		got, err := Delete(c.v, c.idx)
		wantVal(t, c.name, got, err, c.want)
		if show(c.v) != before {
			t.Errorf("%s: Delete modified its argument", c.name)
		}
	}
	got, err := Delete(A, idx(1, 2))
	wantErr(t, "two non-colon", got, err, "a null assignment can only have one non-colon index")
	got, err = Delete(Row(1, 2, 3, 4), idx(5))
	wantErr(t, "oob", got, err, "A(I) = []: index out of bounds: value 5 out of bound 4")
	got, err = Delete(A, idx(":", 5))
	wantErr(t, "oob 2-d", got, err, "A(..,I,..) = []: index out of bounds: value 5 out of bound 3")
}

func TestAppendInPlaceIsAmortised(t *testing.T) {
	// Appending one element at a time must reuse storage: the number of
	// reallocations of the backing array is logarithmic in n.
	const n = 100000
	var x Value = Zeros(Double, 1, 0)
	reallocs := 0
	var lastPtr *float64
	for i := 1; i <= n; i++ {
		var err error
		x, err = IndexAssignInPlace(x, []Idx{IdxInt(i)}, Scalar(float64(i)))
		if err != nil {
			t.Fatal(err)
		}
		d := x.(*Array).data.(vec[float64])
		if p := &d[0]; p != lastPtr {
			reallocs++
			lastPtr = p
		}
	}
	if reallocs > 40 {
		t.Errorf("%d reallocations for %d appends; growth is not amortised", reallocs, n)
	}
	xs := x.(*Array).Float64s()
	if len(xs) != n || xs[0] != 1 || xs[n-1] != n || !dimsEqual(x.Dims(), []int{1, n}) {
		t.Errorf("wrong result: len %d dims %v", len(xs), x.Dims())
	}
	// A column grows the same way, and so does a matrix by columns.
	var c Value = Col(1, 1)
	var m Value = Zeros(Double, 3, 0)
	for i := 1; i <= 1000; i++ {
		if i > 2 {
			c, _ = IndexAssignInPlace(c, []Idx{IdxInt(i)}, Scalar(1))
		}
		m, _ = IndexAssignInPlace(m, []Idx{Colon(), IdxInt(i)}, Col(1, 2, 3))
	}
	if !dimsEqual(c.Dims(), []int{1000, 1}) || !dimsEqual(m.Dims(), []int{3, 1000}) {
		t.Errorf("dims %v %v", c.Dims(), m.Dims())
	}
}

func TestSharedValuesAreNotMutated(t *testing.T) {
	x := Row(1, 2, 3)
	y := Share(x) // second reference
	z, err := IndexAssignInPlace(x, idx(1), Scalar(99))
	if err != nil {
		t.Fatal(err)
	}
	if !same(y, Row(1, 2, 3)) || !same(z, Row(99, 2, 3)) {
		t.Errorf("shared value mutated: y=%s z=%s", show(y), show(z))
	}
	if IsShared(z) {
		t.Error("result of in-place assignment must be unshared")
	}
	// Now z is exclusively owned: the next assignment reuses it.
	w, _ := IndexAssignInPlace(z, idx(2), Scalar(98))
	if w != z {
		t.Error("unshared value should be updated in place")
	}
	// Own copies only when shared.
	if Own(w) != w {
		t.Error("Own of unshared value must be the value itself")
	}
	Share(w)
	if o := Own(w); o == w || !same(o, w) || IsShared(o) {
		t.Error("Own of shared value must be an unshared copy")
	}
}

func BenchmarkAppendInPlace(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000} {
		b.Run(DimsString([]int{n}), func(b *testing.B) {
			for it := 0; it < b.N; it++ {
				var x Value = Zeros(Double, 1, 0)
				v := Scalar(1)
				for i := 1; i <= n; i++ {
					x, _ = IndexAssignInPlace(x, []Idx{IdxInt(i)}, v)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/append")
		})
	}
}
