package value

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// ---- test helpers ----

func mat(rows ...[]float64) *Array { return FromRows(rows) }

func ints[T Elem](xs ...T) *Array { return New([]int{1, len(xs)}, xs) }

func cv(c Class, xs ...float64) *Array {
	v, err := Convert(Row(xs...), c)
	if err != nil {
		panic(err)
	}
	return v.(*Array)
}

func must(t *testing.T, v Value, err error) Value {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return v
}

// show renders a value for failure messages.
func show(v Value) string {
	switch x := v.(type) {
	case nil:
		return "<nil>"
	case *Array:
		c := ""
		if x.IsComplex() {
			c = " complex"
		}
		return fmt.Sprintf("%s%s %s %v", x.class, c, DimsString(x.dims), x.Raw())
	case *Cell:
		parts := make([]string, len(x.data))
		for i, e := range x.data {
			parts[i] = show(e)
		}
		return fmt.Sprintf("cell %s {%s}", DimsString(x.dims), strings.Join(parts, "; "))
	case *Struct:
		var sb strings.Builder
		fmt.Fprintf(&sb, "struct %s", DimsString(x.dims))
		for f, k := range x.keys {
			fmt.Fprintf(&sb, " %s=[", k)
			for _, e := range x.vals[f] {
				sb.WriteString(show(e) + ";")
			}
			sb.WriteString("]")
		}
		return sb.String()
	case *FuncHandle:
		return x.String()
	}
	return "?"
}

// same is strict equality for tests: same class, complexity, dims and
// element values (NaN equals NaN).
func same(a, b Value) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a.Class() != b.Class() || !dimsEqual(a.Dims(), b.Dims()) {
		return false
	}
	switch x := a.(type) {
	case *Array:
		y := b.(*Array)
		if x.IsComplex() != y.IsComplex() {
			return false
		}
		if x.class == Int64 || x.class == UInt64 {
			return fmt.Sprint(x.Raw()) == fmt.Sprint(y.Raw())
		}
		p, q := x.Complex128s(), y.Complex128s()
		for i := range p {
			if !feq(real(p[i]), real(q[i])) || !feq(imag(p[i]), imag(q[i])) {
				return false
			}
		}
		return true
	case *Cell:
		y := b.(*Cell)
		for i := range x.data {
			if !same(x.data[i], y.data[i]) {
				return false
			}
		}
		return true
	case *Struct:
		y := b.(*Struct)
		if strings.Join(x.keys, ",") != strings.Join(y.keys, ",") {
			return false
		}
		for f := range x.keys {
			for i := range x.vals[f] {
				if !same(x.vals[f][i], y.vals[f][i]) {
					return false
				}
			}
		}
		return true
	case *FuncHandle:
		return x == b.(*FuncHandle)
	}
	return false
}

func feq(a, b float64) bool {
	if a != a || b != b {
		return a != a && b != b
	}
	if a == b {
		return true
	}
	return math.Abs(a-b) <= 1e-12*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}

func wantVal(t *testing.T, name string, got Value, err error, want Value) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: unexpected error: %v", name, err)
		return
	}
	if !same(got, want) {
		t.Errorf("%s:\n  got  %s\n  want %s", name, show(got), show(want))
	}
}

func wantErr(t *testing.T, name string, got Value, err error, msg string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: expected error %q, got %s", name, msg, show(got))
		return
	}
	if err.Error() != msg {
		t.Errorf("%s:\n  got error  %q\n  want error %q", name, err.Error(), msg)
	}
	if _, ok := err.(*Error); !ok {
		t.Errorf("%s: error is %T, want *Error", name, err)
	}
}

func idx(vs ...any) []Idx {
	out := make([]Idx, len(vs))
	for i, v := range vs {
		switch x := v.(type) {
		case int:
			out[i] = IdxInt(x)
		case string:
			out[i] = Colon()
		case []int:
			out[i] = IdxInts(x...)
		case Idx:
			out[i] = x
		case Value:
			ix, err := IdxOf(x)
			if err != nil {
				panic(err)
			}
			out[i] = ix
		default:
			panic("bad idx")
		}
	}
	return out
}

func TestSmoke(t *testing.T) {
	v, err := Binary(OpAdd, Scalar(1), Row(1, 2, 3))
	wantVal(t, "1+[1 2 3]", v, err, Row(2, 3, 4))
}
