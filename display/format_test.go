package display

import (
	"math"
	"testing"

	"github.com/gdey/goctave/value"
)

// The expectations in this file are copied from the Octave 11.3 goldens
// under testdata/conformance (display2/format_e_disp, format_g_disp,
// na_values_disp, nd_double_disp, nd_other_disp, struct_nested_levels_disp,
// perm_identity_disp, nan_inf_frac_disp, nan_inf_int_disp).

func TestFormatStyles(t *testing.T) {
	se := Options{Style: StyleE}
	le := Options{Long: true, Style: StyleE}
	sg := Options{Style: StyleG}
	lg := Options{Long: true, Style: StyleG}
	cases := []struct {
		name string
		v    value.Value
		o    Options
		want string
	}{
		{"a", num(math.Pi), se, "a = 3.1416e+00\n"},
		{"b", row(math.Pi, 1e5, 1e-5), se, "b =\n\n   3.1416e+00   1.0000e+05   1.0000e-05\n\n"},
		{"c", num(100000), se, "c = 1.0000e+05\n"},
		{"d", mat(2, 2, 1, 2, 3, 4), se, "d =\n\n   1.0000e+00   2.0000e+00\n   3.0000e+00   4.0000e+00\n\n"},
		{"f", num(0), se, "f =          0\n"},
		{"a", num(math.Pi), le, "a = 3.141592653589793e+00\n"},
		{"b", row(math.Pi, 1e5), le, "b =\n\n   3.141592653589793e+00   1.000000000000000e+05\n\n"},
		{"c", num(1.0 / 3), le, "c = 3.333333333333333e-01\n"},
		{"a", num(math.Pi), sg, "a = 3.1416\n"},
		{"b", row(math.Pi, 1e5, 1e-5), sg, "b =\n\n       3.1416        1e+05        1e-05\n\n"},
		{"c", num(100000.5), sg, "c = 1e+05\n"},
		{"d", mat(2, 2, 1.0/3, 2.0/3, 1, 4.0/3), sg, "d =\n\n      0.33333      0.66667\n            1       1.3333\n\n"},
		{"f", num(1e10), sg, "f = 1e+10\n"},
		{"g", row(1e10, 1), sg, "g =\n\n        1e+10            1\n\n"},
		{"a", num(math.Pi), lg, "a = 3.141592653589793\n"},
		{"b", row(math.Pi, 1e5, 1e-5), lg, "b =\n\n       3.141592653589793                  100000                   1e-05\n\n"},
		{"c", num(100000.5), lg, "c =         100000.5\n"},
		{"d", num(1.0 / 3), lg, "d = 0.3333333333333333\n"},
		// Integer layouts are not affected by format g.
		{"x", row(1, 2, 3), sg, "x =\n\n   1   2   3\n\n"},
		{"x", num(5), lg, "x = 5\n"},
	}
	for _, c := range cases {
		if got := String(c.name, c.v, c.o); got != c.want {
			t.Errorf("%s (%+v)\n got: %q\nwant: %q", c.name, c.o, got, c.want)
		}
	}
}

func na() float64 { return math.Float64frombits(0x7FF00000000007A2) }

func TestNAValues(t *testing.T) {
	cases := []struct {
		v    value.Value
		want string
	}{
		{num(na()), "x =  NA\n"},
		{row(1, na(), 3), "x =\n\n     1    NA     3\n\n"},
		{row(1.5, na()), "x =\n\n   1.5000       NA\n\n"},
		{row(na(), nan, inf), "x =\n\n       NA      NaN      Inf\n\n"},
		{cell(num(na())), "x =\n{\n  [1,1] =  NA\n}\n\n"},
		{value.Complex(na(), 1), "x =   NA +   1i\n"},
		{typed[float32](1, 1, math.Float32frombits(0x7FC207A2)), "x =  NA\n"},
	}
	for _, c := range cases {
		if got := String("x", c.v, Options{}); got != c.want {
			t.Errorf("got: %q\nwant: %q", got, c.want)
		}
	}
	for _, f := range []string{"%d", "%f", "%g"} {
		if got, err := Sprintf(f, a(num(na()))); err != nil || got != "NA" {
			t.Errorf("Sprintf(%q, NA) = %q, %v", f, got, err)
		}
	}
	if got, err := Num2Str(num(na()), nil); err != nil || got != "NA" {
		t.Errorf("Num2Str(NA) = %q, %v", got, err)
	}
}

func nd(dims []int, xs ...float64) *value.Array { return value.New(dims, xs) }

func TestNdPages(t *testing.T) {
	cases := []struct {
		v    value.Value
		want string
	}{
		// A page that is a scalar is printed on the line of its heading.
		{nd([]int{1, 1, 4}, 1, 2, 3, 4), "x =\n\nans(:,:,1) = 1\nans(:,:,2) = 2\nans(:,:,3) = 3\nans(:,:,4) = 4\n\n"},
		{nd([]int{1, 1, 1, 2}, 1, 2), "x =\n\nans(:,:,1,1) = 1\nans(:,:,1,2) = 2\n\n"},
		// Every page of a floating-point array has its own layout ...
		{nd([]int{1, 2, 2}, 1, -2, 3.5, nan), "x =\n\nans(:,:,1) =\n\n   1  -2\n\nans(:,:,2) =\n\n   3.5000      NaN\n\n"},
		{nd([]int{2, 2, 2}, 1, 2, 3, 4, 6, 8, 10, 12), "x =\n\nans(:,:,1) =\n\n   1   3\n   2   4\n\nans(:,:,2) =\n\n    6   10\n    8   12\n\n"},
		// ... while the pages of an integer class share one width.
		{value.New([]int{1, 2, 2}, []uint16{100, 2, 3, 4000}), "x =\n\nans(:,:,1) =\n\n   100     2\n\nans(:,:,2) =\n\n     3  4000\n\n"},
	}
	for _, c := range cases {
		if got := String("x", c.v, Options{}); got != c.want {
			t.Errorf("got: %q\nwant: %q", got, c.want)
		}
	}
}

func TestStructLevels(t *testing.T) {
	deep := strct("in", strct("deep", strct("v", num(5))))
	want := "y =\n\n  scalar structure containing the fields:\n\n    in =\n\n      scalar structure containing the fields:\n\n" +
		"        deep =\n\n          scalar structure containing the fields:\n\n            v: 1x1 scalar\n\n\n\n"
	if got := String("y", deep, Options{}); got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
	w := strct("a", strct("b", strct("c", strct("d", num(1)), "t", row(1, 2, 3), "m", mat(2, 2, 1, 2, 3, 4))))
	want = "w =\n\n  scalar structure containing the fields:\n\n    a =\n\n      scalar structure containing the fields:\n\n" +
		"        b =\n\n          scalar structure containing the fields:\n\n" +
		"            c: 1x1 scalar struct\n            t: 1x3 matrix\n            m: 2x2 matrix\n\n\n\n"
	if got := String("w", w, Options{}); got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
	// A cell does not count as a level.
	z := strct("sub", strct("list", cell(num(2), cell(num(3)))))
	want = "z =\n\n  scalar structure containing the fields:\n\n    sub =\n\n      scalar structure containing the fields:\n\n" +
		"        list =\n        {\n          [1,1] = 2\n          [1,2] =\n          {\n            [1,1] = 3\n          }\n\n        }\n\n\n\n"
	if got := String("z", z, Options{}); got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
}

func TestSpecialMatrixHeadings(t *testing.T) {
	p := mat(3, 3, 0, 1, 0, 1, 0, 0, 0, 0, 1)
	want := "A =\n\nPermutation Matrix\n\n   0   1   0\n   1   0   0\n   0   0   1\n\n"
	if got := String("A", p, Options{IsPermutation: true}); got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
	// A non-square or single-row matrix can be diagonal too.
	l := value.MarkDiagMatrix(row(1, 0))
	want = "L =\n\nDiagonal Matrix\n\n   1   0\n\n"
	if got := String("L", l, Options{}); got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
	// disp prints the heading without a trailing blank line; the heading
	// is not indented inside a cell.
	want = "Diagonal Matrix\n\n   2   0\n   0   2\n"
	if got := DispString(eye(2, 2), Options{}); got != want {
		t.Errorf("got: %q\nwant: %q", got, want)
	}
}

func TestNonFiniteMatrix(t *testing.T) {
	cases := []struct {
		v    value.Value
		want string
	}{
		{row(nan, 0.001), "      NaN   0.0010\n"},
		{row(inf, 1e-5), "      Inf   0.0000\n"},
		{row(100000.5, nan), "  100000.5000      NaN\n"},
		{row(inf, 100.5, -0.25), "      Inf  100.5000  -0.2500\n"},
		{row(1e10, nan), "  1e+10   NaN\n"},
		{mat(2, 2, 100.00001, nan, -inf, 4), "  100.0000      NaN\n     -Inf   4.0000\n"},
	}
	for _, c := range cases {
		if got := DispString(c.v, Options{}); got != c.want {
			t.Errorf("got: %q\nwant: %q", got, c.want)
		}
	}
}

func TestInt2StrArray(t *testing.T) {
	cases := []struct {
		v    value.Value
		want string
	}{
		{num(1e20), "100000000000000000000"},
		{num(-0.4), "-0"},
		{row(1.2, 2.7, 3.5), "1  3  4"},
		{col(10, 200), " 10\n200"},
		{value.Complex(3, 4), "3"},
		{value.Empty(), ""},
	}
	for _, c := range cases {
		got, err := Int2StrArray(c.v)
		if err != nil || got != c.want {
			t.Errorf("Int2StrArray = %q, %v; want %q", got, err, c.want)
		}
	}
	if _, err := Int2StrArray(cell(num(1))); err == nil {
		t.Error("Int2StrArray accepted a cell")
	}
}
