package value

import (
	"reflect"
	"testing"
)

func TestCellBasics(t *testing.T) {
	c := NewCell(2, 2)
	if !dimsEqual(c.Dims(), []int{2, 2}) || c.Numel() != 4 || c.IsEmpty() {
		t.Fatalf("NewCell dims %v", c.Dims())
	}
	for _, e := range c.Elems() {
		if !same(e, Empty()) {
			t.Errorf("unset element is %s", show(e))
		}
	}
	if NewCell(0, 0).Numel() != 0 || !dimsEqual(NewCell(3).Dims(), []int{3, 3}) {
		t.Error("NewCell dims")
	}
	c = CellRow(Scalar(1), Str("two"), CellRow(Scalar(3)))
	vals, err := CellIndex(c, idx(2))
	if err != nil || len(vals) != 1 || !same(vals[0], Str("two")) {
		t.Errorf("c{2} = %v %v", vals, err)
	}
	vals, err = CellIndex(c, idx(":"))
	if err != nil || len(vals) != 3 {
		t.Errorf("c{:} = %v %v", vals, err)
	}
	vals, err = CellIndex(c, idx([]int{3, 1}))
	if err != nil || len(vals) != 2 || !same(vals[1], Scalar(1)) {
		t.Errorf("c{[3 1]} = %v %v", vals, err)
	}
	vals, err = CellIndex(c, idx(Empty()))
	if err != nil || len(vals) != 0 {
		t.Errorf("c{[]} = %v %v", vals, err)
	}
	_, err = CellIndex(c, idx(4))
	wantErr(t, "c{4}", nil, err, "index (4): out of bound 3 (dimensions are 1x3)")
	_, err = CellIndex(Row(1, 2), idx(1))
	wantErr(t, "matrix{1}", nil, err, "'{' undefined for arguments of type 'matrix'")

	got, err := Index(c, idx([]int{1, 2}))
	wantVal(t, "c(1:2)", got, err, CellRow(Scalar(1), Str("two")))
	got, err = Index(c, idx(2))
	wantVal(t, "c(2) is a cell", got, err, CellRow(Str("two")))
	got, err = Index(CellFrom([]int{2, 2}, []Value{Scalar(1), Scalar(2), Scalar(3), Scalar(4)}), idx(2, ":"))
	wantVal(t, "c(2,:)", got, err, CellRow(Scalar(2), Scalar(4)))
}

func TestCellAssign(t *testing.T) {
	cases := []struct {
		name string
		v    Value
		idx  []Idx
		rhs  Value
		want Value
	}{
		{"c{2}=v", CellRow(Scalar(1), Scalar(2)), idx(2), Str("x"), CellRow(Scalar(1), Str("x"))},
		{"c{4}=v grows with []", CellRow(Scalar(1)), idx(4), Scalar(4), CellRow(Scalar(1), Empty(), Empty(), Scalar(4))},
		{"nil{2}=v", nil, idx(2), Scalar(4), CellRow(Empty(), Scalar(4))},
		{"[]{1}=v", Empty(), idx(1), Scalar(4), CellRow(Scalar(4))},
		{"{}{2,2}=v", NewCell(0, 0), idx(2, 2), Scalar(4), CellFrom([]int{2, 2}, []Value{Empty(), Empty(), Empty(), Scalar(4)})},
		{"c{1}={} nests", CellRow(Scalar(1)), idx(1), NewCell(0, 0), CellRow(NewCell(0, 0))},
		{"column cell grows as column", CellFrom([]int{2, 1}, []Value{Scalar(1), Scalar(2)}), idx(3), Scalar(3), CellFrom([]int{3, 1}, []Value{Scalar(1), Scalar(2), Scalar(3)})},
	}
	for _, c := range cases {
		var before string
		if c.v != nil {
			before = show(c.v)
		}
		got, err := CellAssign(c.v, c.idx, c.rhs)
		wantVal(t, c.name, got, err, c.want)
		if c.v != nil && show(c.v) != before {
			t.Errorf("%s: argument modified", c.name)
		}
	}
	_, err := CellAssign(Row(1, 2), idx(1), Scalar(1))
	wantErr(t, "matrix{1}=", nil, err, "matrix cannot be indexed with {")

	// () assignment on cells
	c := CellRow(Scalar(1), Scalar(2), Scalar(3))
	got, err := IndexAssign(c, idx([]int{1, 2}), CellRow(Str("a"), Str("b")))
	wantVal(t, "c(1:2)={..}", got, err, CellRow(Str("a"), Str("b"), Scalar(3)))
	got, err = IndexAssign(c, idx(5), CellRow(Str("a")))
	wantVal(t, "c(5)={a} grows", got, err, CellRow(Scalar(1), Scalar(2), Scalar(3), Empty(), Str("a")))
	got, err = IndexAssign(c, idx([]int{1, 2}), CellRow(Str("z")))
	wantVal(t, "c(1:2)={z} expands", got, err, CellRow(Str("z"), Str("z"), Scalar(3)))
	// UNVERIFIED: c(2) = 5 stores 5 as the element.
	got, err = IndexAssign(c, idx(2), Scalar(5))
	wantVal(t, "c(2)=5", got, err, CellRow(Scalar(1), Scalar(5), Scalar(3)))
	got, err = IndexAssign(Empty(), idx(2), CellRow(Scalar(7)))
	wantVal(t, "[](2)={7} becomes cell", got, err, CellRow(Empty(), Scalar(7)))
	got, err = IndexAssign(c, idx([]int{1, 2}), CellRow(Str("a"), Str("b"), Str("c")))
	wantErr(t, "cell count mismatch", got, err, "=: nonconformant arguments (op1 is 2x1, op2 is 1x3)")
}

func TestCellNestedInPlace(t *testing.T) {
	// c{1}(end+1) = i in a loop, following the documented recipe, must not
	// copy the inner array each time and must not disturb other references.
	var c Value = CellRow(Zeros(Double, 1, 0), Str("keep"))
	snapshot := Share(c) // e.g. d = c
	const n = 20000
	reallocs := 0
	var last *float64
	for i := 1; i <= n; i++ {
		c = Own(c)
		elem := c.(*Cell).Peek(0)
		elem, err := IndexAssignInPlace(elem, []Idx{IdxInt(i)}, Scalar(float64(i)))
		if err != nil {
			t.Fatal(err)
		}
		if c, err = CellAssignInPlace(c, idx(1), elem); err != nil {
			t.Fatal(err)
		}
		d := elem.(*Array).data.(vec[float64])
		if p := &d[0]; p != last {
			reallocs++
			last = p
		}
	}
	if reallocs > 40 {
		t.Errorf("%d reallocations: nested append is not amortised", reallocs)
	}
	if c.(*Cell).At(0).Numel() != n {
		t.Errorf("inner numel = %d", c.(*Cell).At(0).Numel())
	}
	if !same(snapshot, CellRow(Zeros(Double, 1, 0), Str("keep"))) {
		t.Errorf("snapshot changed: %s", show(snapshot))
	}
	// Elements handed out by the getters are shared, so they are never
	// mutated through another holder.
	e := c.(*Cell).At(0)
	e2, _ := IndexAssignInPlace(e, idx(1), Scalar(-1))
	if e2 == e || c.(*Cell).At(0).(*Array).Float(0) != 1 {
		t.Error("element obtained with At was mutated in place")
	}
}

func TestStructBasics(t *testing.T) {
	s := NewStruct().Set("b", Scalar(1)).Set("a", Str("x"))
	if !reflect.DeepEqual(s.Fields(), []string{"b", "a"}) || !reflect.DeepEqual(FieldNames(s), []string{"b", "a"}) {
		t.Errorf("field order %v", s.Fields())
	}
	if !IsField(s, "a") || IsField(s, "zz") || IsField(Scalar(1), "a") || s.NumFields() != 2 {
		t.Error("IsField")
	}
	if !dimsEqual(s.Dims(), []int{1, 1}) || s.Numel() != 1 {
		t.Error("scalar struct dims")
	}
	v, ok := s.Get("a")
	if !ok || !same(v, Str("x")) {
		t.Errorf("Get = %s", show(v))
	}
	if _, ok := s.Get("nope"); ok {
		t.Error("Get of missing field")
	}
	vals, err := GetField(s, "b")
	if err != nil || len(vals) != 1 || !same(vals[0], Scalar(1)) {
		t.Errorf("GetField = %v %v", vals, err)
	}
	_, err = GetField(s, "nope")
	wantErr(t, "missing field", nil, err, "invalid use of undefined value")
	_, err = GetField(Scalar(1), "a")
	wantErr(t, "scalar.a", nil, err, "scalar cannot be indexed with .")
	_, err = GetField(Row(1, 2), "a")
	wantErr(t, "matrix.a", nil, err, "matrix cannot be indexed with .")

	// SetField: pure, preserves order, creates.
	got, err := SetField(s, "c", Scalar(3))
	if err != nil || !reflect.DeepEqual(FieldNames(got), []string{"b", "a", "c"}) || s.Has("c") {
		t.Errorf("SetField new: %s %v (orig has c: %v)", show(got), err, s.Has("c"))
	}
	got, err = SetField(s, "b", Scalar(9))
	want := NewStruct().Set("b", Scalar(9)).Set("a", Str("x"))
	wantVal(t, "SetField existing", got, err, want)
	got, err = SetField(nil, "x", Scalar(1))
	wantVal(t, "SetField on undefined", got, err, NewStruct().Set("x", Scalar(1)))
	got, err = SetField(Empty(), "x", Scalar(1))
	wantVal(t, "SetField on []", got, err, NewStruct().Set("x", Scalar(1)))
	got, err = SetField(Scalar(5), "x", Scalar(1))
	wantErr(t, "SetField on scalar", got, err, "scalar cannot be indexed with .")

	got, err = RmField(s, "b")
	wantVal(t, "RmField", got, err, NewStruct().Set("a", Str("x")))
	got, err = RmField(s, "zz")
	wantErr(t, "RmField missing", got, err, "rmfield: structure does not contain remove field zz")
	if !s.Has("b") {
		t.Error("RmField modified its argument")
	}
}

func TestStructArrays(t *testing.T) {
	// s(3).a = 5 on undefined: 1x3 struct array, other elements have [].
	got, err := SetFieldIndexed(nil, idx(3), "a", Scalar(5))
	if err != nil {
		t.Fatal(err)
	}
	s := got.(*Struct)
	if !dimsEqual(s.Dims(), []int{1, 3}) {
		t.Fatalf("dims %v", s.Dims())
	}
	vals, _ := GetField(s, "a")
	if len(vals) != 3 || !same(vals[0], Empty()) || !same(vals[2], Scalar(5)) {
		t.Errorf("s.a = %v", vals)
	}
	// Adding a field through one element adds it to all.
	got, err = SetFieldIndexed(s, idx(1), "b", Str("x"))
	if err != nil {
		t.Fatal(err)
	}
	s2 := got.(*Struct)
	if !reflect.DeepEqual(s2.Fields(), []string{"a", "b"}) || s.Has("b") {
		t.Errorf("fields %v", s2.Fields())
	}
	vals, _ = GetField(s2, "b")
	if len(vals) != 3 || !same(vals[0], Str("x")) || !same(vals[1], Empty()) {
		t.Errorf("s.b = %v", vals)
	}
	// s(2) is a 1x1 struct.
	got, err = Index(s2, idx(3))
	wantVal(t, "s(3)", got, err, NewStruct().Set("a", Scalar(5)).Set("b", Empty()))
	if e := s2.Elem(0); !same(e, NewStruct().Set("a", Empty()).Set("b", Str("x"))) {
		t.Errorf("Elem(0) = %s", show(e))
	}
	// s(2,2).a = 1 grows in 2-d.
	got, err = SetFieldIndexed(s2, idx(2, 2), "a", Scalar(1))
	if err != nil || !dimsEqual(got.Dims(), []int{2, 3}) {
		t.Errorf("2-d growth: %v %v", got, err)
	}
	// s(4) = t appends an element with the same fields.
	elem := NewStruct().Set("b", Str("y")).Set("a", Scalar(7)) // different order is fine
	got, err = IndexAssign(s2, idx(4), elem)
	if err != nil || !dimsEqual(got.Dims(), []int{1, 4}) {
		t.Fatalf("s(4)=t: %v", err)
	}
	vals, _ = GetField(got, "a")
	if !same(vals[3], Scalar(7)) {
		t.Errorf("s(4).a = %s", show(vals[3]))
	}
	// UNVERIFIED: wording of the field mismatch error.
	_, err = IndexAssign(s2, idx(4), NewStruct().Set("zz", Scalar(1)))
	wantErr(t, "field mismatch", nil, err, "incompatible fields in struct assignment")
	// [](2) = t adopts the fields.
	got, err = IndexAssign(Empty(), idx(2), elem)
	if err != nil || !dimsEqual(got.Dims(), []int{1, 2}) || !reflect.DeepEqual(FieldNames(got), []string{"b", "a"}) {
		t.Errorf("[](2)=t: %s %v", show(got), err)
	}
	// Deleting an element.
	got, err = Delete(s2, idx(1))
	if err != nil || !dimsEqual(got.Dims(), []int{1, 2}) {
		t.Errorf("s(1)=[]: %v", err)
	}
	// s.f = v on a struct array is an error.
	if _, err = SetField(s2, "a", Scalar(1)); err == nil {
		t.Error("SetField on struct array must fail")
	}
	// Struct array transposes.
	got, err = Transpose(s2)
	if err != nil || !dimsEqual(got.Dims(), []int{3, 1}) {
		t.Errorf("transpose: %v", err)
	}
	e := NewStructArray([]int{0, 0}, "a", "b")
	if e.Numel() != 0 || !e.IsEmpty() || e.NumFields() != 2 {
		t.Error("empty struct array")
	}
}

func TestStructNestedInPlace(t *testing.T) {
	// s.x(end+1) = i with the documented recipe.
	var s Value = NewStruct().Set("x", Zeros(Double, 1, 0))
	snapshot := Share(s)
	const n = 20000
	reallocs := 0
	var last *float64
	for i := 1; i <= n; i++ {
		s = Own(s)
		elem := s.(*Struct).Peek(0, "x")
		elem, err := IndexAssignInPlace(elem, []Idx{IdxInt(i)}, Scalar(float64(i)))
		if err != nil {
			t.Fatal(err)
		}
		if s, err = SetFieldInPlace(s, "x", elem); err != nil {
			t.Fatal(err)
		}
		d := elem.(*Array).data.(vec[float64])
		if p := &d[0]; p != last {
			reallocs++
			last = p
		}
	}
	if reallocs > 40 {
		t.Errorf("%d reallocations: nested append is not amortised", reallocs)
	}
	x, _ := s.(*Struct).Get("x")
	if x.Numel() != n {
		t.Errorf("numel %d", x.Numel())
	}
	if !same(snapshot, NewStruct().Set("x", Zeros(Double, 1, 0))) {
		t.Errorf("snapshot changed: %s", show(snapshot))
	}
	// SetFieldIndexedInPlace grows a struct array without disturbing a
	// shared copy.
	var arr Value
	for i := 1; i <= 100; i++ {
		var err error
		if arr, err = SetFieldIndexedInPlace(arr, idx(i), "k", Scalar(float64(i))); err != nil {
			t.Fatal(err)
		}
	}
	keep := Share(arr)
	arr2, _ := SetFieldIndexedInPlace(arr, idx(1), "k", Scalar(-1))
	v, _ := keep.(*Struct).GetAt(0, "k")
	v2, _ := arr2.(*Struct).GetAt(0, "k")
	if !same(v, Scalar(1)) || !same(v2, Scalar(-1)) || arr2.Numel() != 100 {
		t.Errorf("COW failed: %s %s", show(v), show(v2))
	}
}

func TestFuncHandle(t *testing.T) {
	f := NewFuncHandle("sin", 42)
	if f.String() != "@sin" || f.Name != "sin" || f.Impl != 42 || !IsScalar(f) || f.IsEmpty() || f.Numel() != 1 {
		t.Errorf("handle %+v", f)
	}
	g := NewAnonFunc("@(x) x + 1", nil)
	if g.String() != "@(x) x + 1" || g.Name != "" {
		t.Errorf("anon %+v", g)
	}
	if !Equal(f, f) || Equal(f, g) || !Equal(NewFuncHandle("sin", 42), f) {
		t.Error("handle equality")
	}
	if Equal(NewAnonFunc("@() 1", []int{1}), NewAnonFunc("@() 1", []int{1})) {
		t.Error("uncomparable payloads must compare unequal, not panic")
	}
	if _, err := IsTrue(f); err == nil {
		t.Error("IsTrue(handle) must fail")
	}
}

func TestEqual(t *testing.T) {
	s1 := NewStruct().Set("a", Scalar(1)).Set("b", Str("x"))
	s2 := NewStruct().Set("b", Str("x")).Set("a", Scalar(1))
	cases := []struct {
		name string
		a, b Value
		want bool
	}{
		{"same", Row(1, 2), Row(1, 2), true},
		{"diff value", Row(1, 2), Row(1, 3), false},
		{"diff shape", Row(1, 2), Col(1, 2), false},
		{"class-insensitive", Row(1, 2), cv(Int8, 1, 2), true},
		{"logical vs double", Bool(true), Scalar(1), true},
		{"char vs double", Str("a"), Scalar(97), true},
		{"strings", Str("abc"), Str("abc"), true},
		{"strings differ", Str("abc"), Str("abd"), false},
		{"strings length", Str("abc"), Str("ab"), false},
		{"NaN", Scalar(nan), Scalar(nan), false},
		{"complex", Complex(1, 2), Complex(1, 2), true},
		{"complex differ", Complex(1, 2), Complex(1, 3), false},
		{"empties", Empty(), Zeros(Double, 0, 0), true},
		{"empties shape", Empty(), Zeros(Double, 1, 0), false},
		{"cells", CellRow(Scalar(1), Str("a")), CellRow(Scalar(1), Str("a")), true},
		{"cells nested", CellRow(CellRow(Scalar(1))), CellRow(CellRow(Scalar(2))), false},
		{"cell vs array", CellRow(Scalar(1)), Scalar(1), false},
		{"structs any order", s1, s2, true},
		{"structs differ", s1, NewStruct().Set("a", Scalar(1)).Set("b", Str("y")), false},
		{"structs fields", s1, NewStruct().Set("a", Scalar(1)), false},
		{"struct vs cell", s1, CellRow(Scalar(1)), false},
		{"int64 exact", New([]int{1, 1}, []int64{1<<53 + 1}), New([]int{1, 1}, []int64{1 << 53}), false},
	}
	for _, c := range cases {
		if got := Equal(c.a, c.b); got != c.want {
			t.Errorf("%s: Equal = %v, want %v", c.name, got, c.want)
		}
		if got := Equal(c.b, c.a); got != c.want {
			t.Errorf("%s (swapped): Equal = %v, want %v", c.name, got, c.want)
		}
	}
}
