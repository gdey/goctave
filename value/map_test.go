package value

import (
	"errors"
	"testing"
)

func mapKeys(m *Map) []string {
	out := make([]string, m.Count())
	for i := range out {
		k := m.Key(i)
		if s, err := StringValue(k); err == nil && k.Class() == Char {
			out[i] = s
		} else {
			out[i] = k.Class().String()
		}
	}
	return out
}

func TestMapBasics(t *testing.T) {
	m, err := NewMap("", "")
	if err != nil {
		t.Fatal(err)
	}
	if m.KeyType() != "char" || m.ValueType() != "any" || m.Count() != 0 || m.NumericKeys() {
		t.Fatalf("defaults: %s %s %d", m.KeyType(), m.ValueType(), m.Count())
	}
	if m.Class() != MapClass || m.Class().String() != "containers.Map" {
		t.Errorf("class = %v", m.Class())
	}
	if d := m.Dims(); len(d) != 2 || d[0] != 1 || d[1] != 1 || m.Numel() != 1 || m.IsEmpty() {
		t.Errorf("a map must be a 1x1 object")
	}
	for _, k := range []string{"b", "a", "c", "B", ""} {
		if err := m.Set(Str(k), Str("v"+k)); err != nil {
			t.Fatal(err)
		}
	}
	got := mapKeys(m)
	want := []string{"", "B", "a", "b", "c"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("keys = %q, want %q", got, want)
		}
	}
	v, err := m.Get(Str("a"))
	if err != nil || !Equal(v, Str("va")) {
		t.Errorf("Get(a) = %v, %v", v, err)
	}
	if err := m.Set(Str("a"), Scalar(7)); err != nil || m.Count() != 5 {
		t.Errorf("update changed the count: %d, %v", m.Count(), err)
	}
	if v, _ := m.Get(Str("a")); !Equal(v, Scalar(7)) {
		t.Errorf("update not stored")
	}
	if !m.Has(Str("B")) || m.Has(Str("zz")) || m.Has(Scalar(1)) || m.Has(NewCell(1, 1)) {
		t.Errorf("Has is wrong")
	}
	if err := m.Remove(Str("B")); err != nil || m.Has(Str("B")) || m.Count() != 4 {
		t.Errorf("Remove failed: %v", err)
	}
	vals := m.Values()
	if d := vals.Dims(); d[0] != 1 || d[1] != 4 || !Equal(vals.At(1), Scalar(7)) {
		t.Errorf("Values = %v", vals)
	}
	if d := m.Keys().Dims(); d[0] != 1 || d[1] != 4 {
		t.Errorf("Keys dims = %v", d)
	}
}

func TestMapErrors(t *testing.T) {
	m, _ := NewMap("char", "double")
	check := func(name string, err error, id, msg string) {
		t.Helper()
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%s: error = %v, want *Error", name, err)
			return
		}
		if e.ID != id || e.Msg != msg {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", name, e.ID, e.Msg, id, msg)
		}
	}
	_, err := m.Get(Str("zz"))
	check("missing", err, IDOutOfBounds, "containers.Map: specified key <zz> does not exist")
	if err := m.Remove(Str("zz")); err != nil {
		t.Errorf("removing a missing key must not fail: %v", err)
	}
	_, err = m.ValuesFor(CellRow(Str("zz")))
	check("values missing", err, IDOutOfBounds, "containers.Map: key <zz> does not exist")
	_, err = m.Get(Scalar(1))
	check("key kind", err, IDMapKeyType, MapErrKeyType)
	check("set key kind", m.Set(Scalar(1), Scalar(1)), IDMapKeyType, MapErrKeyType)
	check("matrix char key", m.Set(NewChar([]int{2, 1}, []byte("ab")), Scalar(1)), IDMapKeyType, MapErrKeyType)
	check("value type", m.Set(Str("a"), Str("x")), IDMapKeyType, MapErrValueType)
	check("value not scalar", m.Set(Str("a"), New([]int{1, 2}, []float64{1, 2})), IDMapKeyType, MapErrValueType)
	if m.Count() != 0 {
		t.Errorf("failed Set stored something")
	}
	_, err = NewMap("bogus", "any")
	check("bad key type", err, "", MapErrBadKeyType)
	_, err = NewMap("logical", "any")
	check("logical key type", err, "", MapErrBadKeyType)
	_, err = NewMap("char", "cell")
	check("bad value type", err, "", MapErrBadValueType)
	_, err = NewMapFrom(CellRow(Str("a"), Str("b")), CellRow(Scalar(1)), true)
	check("count mismatch", err, "", MapErrCountMismatch)
	_, err = NewMapFrom(CellRow(Str("a"), Scalar(1)), CellRow(Scalar(1), Scalar(2)), true)
	check("mixed keys", err, "", MapErrBadKeys)
	_, err = m.ValuesFor(Str("a"))
	check("values keys", err, "", MapErrKeysNotCell)
	if _, err := Index(m, []Idx{IdxInt(1)}); err == nil {
		t.Errorf("positional Index on a map must fail")
	}
}

func TestMapTypedValuesAndNumericKeys(t *testing.T) {
	m, _ := NewMap("char", "double")
	if err := m.Set(Str("a"), ScalarOf(Int8, 5)); err != nil {
		t.Fatal(err)
	}
	if v, _ := m.Get(Str("a")); v.Class() != Double {
		t.Errorf("value class = %v, want double", v.Class())
	}
	n, _ := NewMap("int32", "any")
	for _, k := range []float64{3, -1, 2} {
		if err := n.Set(Scalar(k), Scalar(k*10)); err != nil {
			t.Fatal(err)
		}
	}
	if !n.NumericKeys() || n.Count() != 3 {
		t.Fatalf("numeric map: %d", n.Count())
	}
	for i, want := range []float64{-1, 2, 3} {
		k := n.Key(i).(*Array)
		if k.Class() != Int32 || k.Float(0) != want {
			t.Errorf("key %d = %v %v, want int32 %v", i, k.Class(), k.Float(0), want)
		}
	}
	// Any numeric class finds a numeric key; strings never do.
	if !n.Has(ScalarOf(Int8, 2)) || !n.Has(ScalarOf(Single, 3)) || n.Has(Str("2")) || n.Has(Bool(true)) {
		t.Errorf("numeric Has is wrong")
	}
	if got := n.HasKeys(CellRow(Scalar(2), Scalar(9), Str("x"))); !Equal(got, New([]int{1, 3}, []bool{true, false, false})) {
		t.Errorf("HasKeys = %v", got)
	}
	// A key that is not present is skipped (Octave 11 raises no error);
	// UNVERIFIED for numeric keys, the goldens only show a char key.
	if err := n.RemoveKeys(CellRow(Scalar(2), Scalar(9))); err != nil || n.Count() != 2 {
		t.Errorf("RemoveKeys with a missing key: %v, count %d", err, n.Count())
	}
	if err := n.RemoveKeys(CellRow(Str("x"))); err == nil || n.Count() != 2 {
		t.Errorf("RemoveKeys with a key of the wrong kind must fail (count %d)", n.Count())
	}
	if err := n.RemoveKeys(CellRow(Scalar(2), Scalar(3))); err != nil || n.Count() != 1 {
		t.Errorf("RemoveKeys: %v, count %d", err, n.Count())
	}
}

func TestNewMapFrom(t *testing.T) {
	tests := []struct {
		name       string
		keys, vals Value
		uniform    bool
		kt, vt     string
		count      int
	}{
		{"single pair", Str("k"), Scalar(5), true, "char", "double", 1},
		{"single pair matrix value", Str("k"), New([]int{1, 2}, []float64{1, 2}), true, "char", "any", 1},
		{"cells", CellRow(Str("x"), Str("y")), CellRow(Scalar(1), Scalar(2)), true, "char", "double", 2},
		{"cells not uniform", CellRow(Str("x"), Str("y")), CellRow(Scalar(1), Scalar(2)), false, "char", "any", 2},
		{"cell keys array values", CellRow(Str("x"), Str("y")), New([]int{1, 2}, []float64{1, 2}), true, "char", "double", 2},
		{"string values", CellRow(Str("x"), Str("y")), CellRow(Str("a"), Str("bc")), true, "char", "char", 2},
		{"mixed values", CellRow(Str("x"), Str("y")), CellRow(Str("a"), Scalar(1)), true, "char", "any", 2},
		{"numeric key array", New([]int{1, 3}, []float64{3, 1, 2}), CellRow(Str("c"), Str("a"), Str("b")), true, "double", "char", 3},
		{"int keys", New([]int{1, 2}, []int32{3, 1}), New([]int{1, 2}, []float64{1, 2}), true, "int32", "double", 2},
		{"duplicate keys keep the last", CellRow(Str("x"), Str("x")), CellRow(Scalar(1), Scalar(2)), true, "char", "double", 1},
		{"empty cells", NewCell(0, 0), NewCell(0, 0), true, "char", "any", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, err := NewMapFrom(tc.keys, tc.vals, tc.uniform)
			if err != nil {
				t.Fatal(err)
			}
			if m.KeyType() != tc.kt || m.ValueType() != tc.vt || m.Count() != tc.count {
				t.Errorf("got %s/%s/%d, want %s/%s/%d", m.KeyType(), m.ValueType(), m.Count(), tc.kt, tc.vt, tc.count)
			}
		})
	}
}

// A map is a reference: the ownership protocol must never copy it.
func TestMapReferenceSemantics(t *testing.T) {
	m, _ := NewMap("", "")
	if Share(m) != Value(m) || Own(m) != Value(m) || Clone(m) != Value(m) || !IsShared(m) {
		t.Fatalf("Share/Own/Clone must return the same map")
	}
	c := CellRow(m)
	c2 := Clone(c).(*Cell)
	if err := c2.At(0).(*Map).Set(Str("a"), Scalar(1)); err != nil {
		t.Fatal(err)
	}
	if m.Count() != 1 {
		t.Errorf("mutation through a cloned cell is not visible")
	}
	// Stored values are shared, so in-place updates of what Get returns
	// cannot reach into the map.
	arr := New([]int{1, 2}, []float64{1, 2})
	_ = m.Set(Str("v"), arr)
	got, _ := m.Get(Str("v"))
	upd, err := IndexAssignInPlace(got, []Idx{IdxInt(1)}, Scalar(99))
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := m.Get(Str("v")); !Equal(again, New([]int{1, 2}, []float64{1, 2})) || Equal(upd, again) {
		t.Errorf("stored value was mutated in place")
	}
}

func TestMapEqualAndMerge(t *testing.T) {
	a, _ := NewMapFrom(CellRow(Str("x"), Str("y")), CellRow(Scalar(1), Scalar(2)), true)
	b, _ := NewMapFrom(CellRow(Str("y"), Str("x")), CellRow(Scalar(2), Scalar(1)), true)
	c, _ := NewMapFrom(CellRow(Str("y"), Str("z")), CellRow(Str("s"), Scalar(30)), true)
	if !Equal(a, a) || !Equal(a, b) || Equal(a, c) || Equal(a, Scalar(1)) || Equal(Scalar(1), a) {
		t.Errorf("Equal on maps is wrong")
	}
	v, err := VertCat(a, c)
	if err != nil {
		t.Fatal(err)
	}
	m := v.(*Map)
	if m == a || m.Count() != 3 || m.ValueType() != "any" || a.Count() != 2 {
		t.Errorf("merge: count %d type %s", m.Count(), m.ValueType())
	}
	if y, _ := m.Get(Str("y")); !Equal(y, Str("s")) {
		t.Errorf("later operand must win, got %v", y)
	}
	if _, err := HorzCat(a, c); err == nil {
		t.Errorf("horzcat of maps must fail")
	}
	if one, err := HorzCat(a); err != nil || one != Value(a) {
		t.Errorf("[m] must be m itself")
	}
	n, _ := NewMap("double", "any")
	if _, err := VertCat(a, n); err == nil {
		t.Errorf("merging char-keyed and numeric-keyed maps must fail")
	}
	if _, err := VertCat(a, Scalar(1)); err == nil {
		t.Errorf("[m; 1] must fail")
	}
	if got := TypeName(a); got != "object" {
		t.Errorf("TypeName = %q", got)
	}
}
