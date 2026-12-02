package display

import (
	"math"
	"strings"
	"testing"

	"github.com/gdey/goctave/value"
)

type ncase struct {
	src  string // Octave expression
	v    value.Value
	arg  value.Value
	want string
	unv  bool // UNVERIFIED against a real Octave
}

var num2strCases = []ncase{
	{src: "num2str(42)", v: num(42), want: "42"},
	{src: "num2str(pi)", v: num(math.Pi), want: "3.1416"},
	{src: "num2str(123.456)", v: num(123.456), want: "123.456"},
	{src: "num2str(1e10)", v: num(1e10), want: "10000000000"},
	{src: "num2str(0.1+0.2)", v: num(0.1 + 0.2), want: "0.3"},
	{src: "num2str([1 2 3])", v: row(1, 2, 3), want: "1  2  3"},
	{src: "num2str(-5)", v: num(-5), want: "-5"},
	{src: "num2str(0)", v: num(0), want: "0"},
	{src: "num2str(1.5)", v: num(1.5), want: "1.5"},
	{src: "num2str(0.5)", v: num(0.5), want: "0.5"},
	{src: "num2str(0.1)", v: num(0.1), want: "0.1"},
	{src: "num2str(-pi)", v: num(-math.Pi), want: "-3.1416"},
	{src: "num2str(100)", v: num(100), want: "100"},
	{src: "num2str(1e5)", v: num(1e5), want: "100000"},
	{src: "num2str(12345.6789)", v: num(12345.6789), want: "12345.6789"},
	{src: "num2str(123456.789)", v: num(123456.789), want: "123456.789"},
	{src: "num2str(99999.5)", v: num(99999.5), want: "99999.5"},
	{src: "num2str(1e-5)", v: num(1e-5), want: "1e-05"},
	{src: "num2str(pi, 8)", v: num(math.Pi), arg: num(8), want: "3.1415927"},
	{src: "num2str(pi, 4)", v: num(math.Pi), arg: num(4), want: "3.142"},
	{src: "num2str(pi, 10)", v: num(math.Pi), arg: num(10), want: "3.141592654"},
	{src: "num2str(1.23456789, 4)", v: num(1.23456789), arg: num(4), want: "1.235"},
	{src: "num2str(1234.5678, 2)", v: num(1234.5678), arg: num(2), want: "1.2e+03"},
	{src: "num2str('hello')", v: str("hello"), want: "hello"},
	{src: "num2str(true)", v: value.Bool(true), want: "1"},
	{src: "num2str(1+2i)", v: value.Complex(1, 2), want: "1+2i"},
	{src: "num2str(3-4i)", v: value.Complex(3, -4), want: "3-4i"},
	{src: "num2str(NaN)", v: num(nan), want: "NaN"},
	{src: "num2str(Inf)", v: num(inf), want: "Inf"},
	{src: "num2str(-Inf)", v: num(-inf), want: "-Inf"},
	{src: "num2str([1 2; 3 4])", v: mat(2, 2, 1, 2, 3, 4), want: "1  2\n3  4"},
	{src: "num2str(int8(5))", v: typed[int8](1, 1, 5), want: "5"},
	{src: "num2str(uint8(200))", v: typed[uint8](1, 1, 200), want: "200"},
	{src: "num2str(single(pi))", v: typed[float32](1, 1, float32(math.Pi)), want: "3.1416"},
	{src: "num2str([])", v: value.Empty(), want: ""},
	{src: "num2str(2^53)", v: num(9007199254740992), want: "9007199254740992"},
	{src: "num2str(42, '%d apples')", v: num(42), arg: str("%d apples"), want: "42 apples"},
	{src: "num2str(pi, '%.2f')", v: num(math.Pi), arg: str("%.2f"), want: "3.14"},
	{src: "num2str(['ab';'cd'])", v: value.CharMatrix([]string{"ab", "cd"}), want: "ab\ncd"},
	// Column widths of matrices (two spaces between integer columns sized
	// by the widest run of digits; "%{n+7}.{n}g" columns otherwise).
	{src: "num2str([10 200; 3 4])", v: mat(2, 2, 10, 200, 3, 4), want: "10  200\n 3    4"},
	{src: "num2str([-1 2])", v: row(-1, 2), want: "-1  2"},
	{src: "num2str([1.5 2.5])", v: row(1.5, 2.5), want: "1.5         2.5"},
	{src: "num2str([true false])", v: typed[bool](1, 2, true, false), want: "1  0"},
	{src: "num2str([1 NaN])", v: row(1, nan), want: "1  NaN"},
	{src: "num2str([pi exp(1)], 3)", v: row(math.Pi, math.E), arg: num(3), want: "3.14      2.72"},
	{src: "num2str([pi; exp(1)])", v: col(math.Pi, math.E), want: "3.1416\n2.7183"},
	// Small and large non-integers.
	{src: "num2str(1.23456789e-3)", v: num(1.23456789e-3), want: "0.0012346"},
	{src: "num2str(123456789.123)", v: num(123456789.123), want: "123456789.123"},
	{src: "num2str(1e15)", v: num(1e15), want: "1000000000000000"},
	{src: "num2str(1e-10)", v: num(1e-10), want: "1e-10"},
	// Complex non-integers and matrices.
	{src: "num2str(1.5-2.5i)", v: value.Complex(1.5, -2.5), want: "1.5-2.5i"},
	{src: "num2str([1+2i 3-4i])", v: crow(1+2i, 3-4i), want: "1+2i   3-4i"},
	// A format argument is applied per row and the result is trimmed of
	// surrounding blanks.
	{src: "num2str(pi, '%10.5f')", v: num(math.Pi), arg: str("%10.5f"), want: "3.14159"},
	{src: "num2str([1 2 3], '%d,')", v: row(1, 2, 3), arg: str("%d,"), want: "1,2,3,"},
	{src: "num2str([1 2; 3 4], '%d ')", v: mat(2, 2, 1, 2, 3, 4), arg: str("%d "), want: "1 2\n3 4"},
}

func TestNum2Str(t *testing.T) {
	for i, c := range num2strCases {
		id := "N" + itoa3(i+1)
		got, err := Num2Str(c.v, c.arg)
		if err != nil {
			t.Errorf("%s: %s: unexpected error %v", id, c.src, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: %s\n got: %q\nwant: %q", id, c.src, got, c.want)
		}
		addOracle(id, "disp("+c.src+")", c.want+"\n", c.unv)
	}
	for _, bad := range []value.Value{cell(num(1)), strct("a", num(1))} {
		if _, err := Num2Str(bad, nil); err == nil {
			t.Errorf("Num2Str(%s): want error", bad.Class())
		}
	}
	for _, arg := range []value.Value{num(-1), num(1.5), row(1, 2), cell(num(1))} {
		if _, err := Num2Str(num(1), arg); err == nil {
			t.Errorf("Num2Str(1, bad arg %v): want error", arg.Dims())
		}
	}
	ranTables["N"] = true
}

type mcase struct {
	src  string
	v    value.Value
	prec int
	want string
	unv  bool // UNVERIFIED against a real Octave
}

var mat2strCases = []mcase{
	{src: "mat2str([1 2;3 4])", v: mat(2, 2, 1, 2, 3, 4), want: "[1 2;3 4]"},
	{src: "mat2str(5)", v: num(5), want: "5"},
	{src: "mat2str(pi)", v: num(math.Pi), want: "3.14159265358979"},
	{src: "mat2str([1.5 2.5])", v: row(1.5, 2.5), want: "[1.5 2.5]"},
	{src: "mat2str([1;2;3])", v: col(1, 2, 3), want: "[1;2;3]"},
	{src: "mat2str(true)", v: value.Bool(true), want: "true"},
	{src: "mat2str([true false])", v: typed[bool](1, 2, true, false), want: "[true false]"},
	{src: "mat2str(logical(eye(2)))", v: typed[bool](2, 2, true, false, false, true), want: "[true false;false true]"},
	{src: "mat2str(1+2i)", v: value.Complex(1, 2), want: "1+2i"},
	{src: "mat2str([1+2i 3-4i])", v: crow(1+2i, 3-4i), want: "[1+2i 3-4i]"},
	{src: "mat2str(1.5-2.5i)", v: value.Complex(1.5, -2.5), want: "1.5-2.5i"},
	{src: "mat2str([])", v: value.Empty(), want: "[]"},
	{src: "mat2str(zeros(0,3))", v: value.Zeros(value.Double, 0, 3), want: "[]"},
	{src: "mat2str(pi, 4)", v: num(math.Pi), prec: 4, want: "3.142"},
	{src: "mat2str([pi exp(1)], 3)", v: row(math.Pi, math.E), prec: 3, want: "[3.14 2.72]"},
	{src: "mat2str(-0.5)", v: num(-0.5), want: "-0.5"},
	{src: "mat2str(0.1)", v: num(0.1), want: "0.1"},
	{src: "mat2str(1/3)", v: num(1.0 / 3), want: "0.333333333333333"},
	{src: "mat2str(Inf)", v: num(inf), want: "Inf"},
	{src: "mat2str([NaN -Inf])", v: row(nan, -inf), want: "[NaN -Inf]"},
	{src: "mat2str(1e10)", v: num(1e10), want: "10000000000"},
	{src: "mat2str(1e-5)", v: num(1e-5), want: "1e-05"},
	{src: "mat2str(1e20)", v: num(1e20), want: "1e+20"},
	{src: "mat2str(123456789012)", v: num(123456789012), want: "123456789012"},
	{src: "mat2str([0.1 0.2; 0.3 0.4])", v: mat(2, 2, 0.1, 0.2, 0.3, 0.4), want: "[0.1 0.2;0.3 0.4]"},
	{src: "mat2str(int8([1 2]))", v: typed[int8](1, 2, 1, 2), want: "[1 2]"},
	{src: "mat2str(int16(5))", v: typed[int16](1, 1, 5), want: "5"},
	{src: "mat2str(uint8([1;2]))", v: typed[uint8](2, 1, 1, 2), want: "[1;2]"},
	{src: "mat2str(single(pi))", v: typed[float32](1, 1, float32(math.Pi)), want: "3.14159274101257"},
	{src: "mat2str(complex(1, NaN))", v: value.Complex(1, nan), want: "complex(1,NaN)"},
	{src: "mat2str(complex(1, -Inf))", v: value.Complex(1, -inf), want: "complex(1,-Inf)"},
}

func TestMat2Str(t *testing.T) {
	for i, c := range mat2strCases {
		id := "T" + itoa3(i+1)
		got, err := Mat2Str(c.v, c.prec)
		if err != nil {
			t.Errorf("%s: %s: unexpected error %v", id, c.src, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: %s\n got: %q\nwant: %q", id, c.src, got, c.want)
		}
		addOracle(id, "disp("+c.src+")", c.want+"\n", c.unv)
	}
	// Octave 11.3 answers mat2str('abc') with its usage message ("Invalid
	// call to mat2str"): char arrays are not accepted. Verified by the
	// first oracle run, which this very call aborted.
	// UNVERIFIED: that char matrices and '' are rejected the same way.
	for _, bad := range []value.Value{str("abc"), value.CharMatrix([]string{"ab", "cd"}), str("")} {
		_, err := Mat2Str(bad, 0)
		if err == nil || !strings.Contains(err.Error(), "Invalid call to mat2str") {
			t.Errorf("Mat2Str(char %v): got error %v, want the usage error", bad.Dims(), err)
		}
	}
	for _, bad := range []value.Value{cell(num(1)), strct("a", num(1)), value.Zeros(value.Double, 2, 2, 2)} {
		if _, err := Mat2Str(bad, 0); err == nil {
			t.Errorf("Mat2Str(%s %v): want error", bad.Class(), bad.Dims())
		}
	}
	ranTables["T"] = true
}
