package display

import (
	"math"
	"testing"

	"github.com/gdey/goctave/value"
)

// dcase is one Display or Disp expectation. src is the Octave statement
// that prints want (empty when the case cannot be expressed in a script,
// e.g. a non-default terminal width).
type dcase struct {
	src  string
	v    value.Value
	want string
	long bool
	cols int
	rng  bool // Options.IsRange
	diag bool // Options.IsDiagonal
	unv  bool // UNVERIFIED against a real Octave
}

func runDisplayTable(t *testing.T, prefix string, cases []dcase) {
	t.Helper()
	for i, c := range cases {
		id := prefix + itoa3(i+1)
		o := Options{Long: c.long, Columns: c.cols, IsRange: c.rng, IsDiagonal: c.diag}
		got := String("x", c.v, o)
		if got != c.want {
			t.Errorf("%s: %s (long=%v)\n got: %q\nwant: %q", id, c.src, c.long, got, c.want)
		}
		if c.src != "" {
			code := c.src
			if c.long {
				code = "format long\n" + code + "\nformat short"
			}
			addOracle(id, code, c.want, c.unv)
		}
	}
}

func itoa3(n int) string {
	return string([]byte{byte('0' + n/100%10), byte('0' + n/10%10), byte('0' + n%10)})
}

var scalarCases = []dcase{
	{src: "x = 5", v: num(5), want: "x = 5\n"},
	{src: "x = pi", v: num(math.Pi), want: "x = 3.1416\n"},
	{src: "x = -0.5", v: num(-0.5), want: "x = -0.5000\n"},
	{src: "x = 1e-5", v: num(1e-5), want: "x = 1.0000e-05\n"},
	{src: "x = 1e5", v: num(1e5), want: "x = 100000\n"},
	{src: "x = 123456.789", v: num(123456.789), want: "x = 1.2346e+05\n"},
	{src: "x = pi*1e5", v: num(math.Pi * 1e5), want: "x = 3.1416e+05\n"},
	{src: "x = 0.1", v: num(0.1), want: "x = 0.1000\n"},
	{src: "x = 0.5", v: num(0.5), want: "x = 0.5000\n"},
	{src: "x = 1.5", v: num(1.5), want: "x = 1.5000\n"},
	{src: "x = 10.5", v: num(10.5), want: "x = 10.500\n"},
	{src: "x = 100.5", v: num(100.5), want: "x = 100.50\n"},
	{src: "x = 1234.5", v: num(1234.5), want: "x = 1234.5\n"},
	{src: "x = 12345.678", v: num(12345.678), want: "x = 1.2346e+04\n"},
	{src: "x = -123.456", v: num(-123.456), want: "x = -123.46\n"},
	{src: "x = 1/3", v: num(1.0 / 3), want: "x = 0.3333\n"},
	{src: "x = 0.001", v: num(0.001), want: "x = 1.0000e-03\n"},
	{src: "x = 2.5e-3", v: num(2.5e-3), want: "x = 2.5000e-03\n"},
	{src: "x = 1e-20", v: num(1e-20), want: "x = 1.0000e-20\n"},
	{src: "x = Inf", v: num(inf), want: "x = Inf\n"},
	{src: "x = -Inf", v: num(-inf), want: "x = -Inf\n"},
	{src: "x = NaN", v: num(nan), want: "x = NaN\n"},
	{src: "x = 0", v: num(0), want: "x = 0\n"},
	{src: "x = -7", v: num(-7), want: "x = -7\n"},
	{src: "x = 99999", v: num(99999), want: "x = 99999\n"},
	{src: "x = 1e5+0.5", v: num(1e5 + 0.5), want: "x = 1.0000e+05\n"},
	{src: "x = 1e100", v: num(1e100), want: "x = 1.0000e+100\n"},
	{src: "x = -1.5e-7", v: num(-1.5e-7), want: "x = -1.5000e-07\n"},
	{src: "x = true", v: value.Bool(true), want: "x = 1\n"},
	{src: "x = false", v: value.Bool(false), want: "x = 0\n"},
	// Small non-integers keep 5 significant digits in fixed notation down
	// to 0.01 (0.050000) before switching to e-notation.
	{src: "x = 0.05", v: num(0.05), want: "x = 0.050000\n"},
	{src: "x = 0.012345", v: num(0.012345), want: "x = 0.012345\n"},
	// Integer-valued doubles with more than prec+1 = 6 digits are printed
	// in e-notation in format short (100000 is not, see above).
	{src: "x = 1e10", v: num(1e10), want: "x = 1.0000e+10\n"},
	{src: "x = 1e15", v: num(1e15), want: "x = 1.0000e+15\n"},
	{src: "x = 2^53", v: num(9007199254740992), want: "x = 9.0072e+15\n"},
	{src: "x = 1e19", v: num(1e19), want: "x = 1.0000e+19\n"},
	{src: "x = 123456789", v: num(123456789), want: "x = 1.2346e+08\n"},
	// Negative zero prints as 0.
	{src: "x = -0", v: num(math.Copysign(0, -1)), want: "x = 0\n"},
	// Rounding up to the next power of ten keeps the decimals.
	{src: "x = 9.99999", v: num(9.99999), want: "x = 10.0000\n"},
	{src: "x = 0.99999", v: num(0.99999), want: "x = 1.0000\n"},

	// format long
	{src: "x = pi", v: num(math.Pi), long: true, want: "x = 3.141592653589793\n"},
	{src: "x = exp(1)", v: num(math.E), long: true, want: "x = 2.718281828459045\n"},
	{src: "x = sqrt(2)", v: num(math.Sqrt2), long: true, want: "x = 1.414213562373095\n"},
	{src: "x = 5", v: num(5), long: true, want: "x = 5\n"},
	{src: "x = 1e10", v: num(1e10), long: true, want: "x = 10000000000\n"},
	{src: "x = 0.1", v: num(0.1), long: true, want: "x = 0.100000000000000\n"},
	{src: "x = -0.5", v: num(-0.5), long: true, want: "x = -0.500000000000000\n"},
	// 1/3 shows 15 decimals (16 significant digits counting the leading
	// zero), not 16.
	{src: "x = 1/3", v: num(1.0 / 3), long: true, want: "x = 0.333333333333333\n"},
	{src: "x = 1e-5", v: num(1e-5), long: true, want: "x = 1.000000000000000e-05\n"},
	// 16 significant digits for numbers >= 10 in format long.
	{src: "x = 100.5", v: num(100.5), long: true, want: "x = 100.5000000000000\n"},
	{src: "x = pi*1e5", v: num(math.Pi * 1e5), long: true, want: "x = 314159.2653589793\n"},
	{src: "x = 123456.789", v: num(123456.789), long: true, want: "x = 123456.7890000000\n"},
	{src: "x = 0.05", v: num(0.05), long: true, want: "x = 5.000000000000000e-02\n"},
	{src: "x = single(pi)", v: typed[float32](1, 1, float32(math.Pi)), long: true, want: "x = 3.1415927\n"},
	{src: "x = single(pi)", v: typed[float32](1, 1, float32(math.Pi)), want: "x = 3.1416\n"},
	{src: "x = single(0.1)", v: typed[float32](1, 1, 0.1), long: true, want: "x = 0.1000000\n"},
	{src: "x = single(100.5)", v: typed[float32](1, 1, 100.5), long: true, want: "x = 100.50000\n"},
	{src: "x = single(5)", v: typed[float32](1, 1, 5), want: "x = 5\n"},

	// integer classes and logical
	{src: "x = int8(5)", v: typed[int8](1, 1, 5), want: "x = 5\n"},
	{src: "x = int32(-42)", v: typed[int32](1, 1, -42), want: "x = -42\n"},
	{src: "x = uint8(255)", v: typed[uint8](1, 1, 255), want: "x = 255\n"},
	{src: "x = intmax('int64')", v: typed[int64](1, 1, math.MaxInt64), want: "x = 9223372036854775807\n"},
	{src: "x = intmax('uint64')", v: typed[uint64](1, 1, math.MaxUint64), want: "x = 18446744073709551615\n"},
	{src: "x = intmin('int64')", v: typed[int64](1, 1, math.MinInt64), want: "x = -9223372036854775808\n"},
	{src: "x = int8(5)", v: typed[int8](1, 1, 5), long: true, want: "x = 5\n"},

	// complex scalars
	{src: "x = 3 + 4i", v: value.Complex(3, 4), want: "x =  3 + 4i\n"},
	{src: "x = 0.5 - 1.25i", v: value.Complex(0.5, -1.25), want: "x =  0.5000 - 1.2500i\n"},
	{src: "x = 1.5 + 2i", v: value.Complex(1.5, 2), want: "x =  1.5000 + 2.0000i\n"},
	{src: "x = -1 - 1i", v: value.Complex(-1, -1), want: "x = -1 - 1i\n"},
	{src: "x = 1i", v: value.Complex(0, 1), want: "x =  0 + 1i\n"},
	{src: "x = sqrt(-2)", v: value.Complex(0, math.Sqrt2), want: "x =       0 + 1.4142i\n"},
	{src: "x = exp(i*pi)", v: value.Complex(-1, 1.2246467991473532e-16), want: "x = -1.0000e+00 + 1.2246e-16i\n"},
	{src: "x = 1.5 + 2.5i", v: value.Complex(1.5, 2.5), long: true, want: "x =  1.500000000000000 + 2.500000000000000i\n"},
	// Complex scalars with non-finite or mixed-magnitude parts.
	{src: "x = complex(NaN, 1)", v: value.Complex(nan, 1), want: "x =  NaN +   1i\n"},
	{src: "x = complex(1, Inf)", v: value.Complex(1, inf), want: "x =    1 + Infi\n"},
	{src: "x = complex(1, -Inf)", v: value.Complex(1, -inf), want: "x =    1 - Infi\n"},
	{src: "x = 100.5 + 0.25i", v: value.Complex(100.5, 0.25), want: "x =  100.5000 +   0.2500i\n"},
	{src: "x = 12.5 - 3.25i", v: value.Complex(12.5, -3.25), want: "x =  12.5000 -  3.2500i\n"},
	{src: "x = 1e10 + 1i", v: value.Complex(1e10, 1), want: "x =  1.0000e+10 + 1.0000e+00i\n"},
	{src: "x = 0.001 + 1i", v: value.Complex(0.001, 1), want: "x =  1.0000e-03 + 1.0000e+00i\n"},

	// strings
	{src: "x = 'hello'", v: str("hello"), want: "x = hello\n"},
	{src: "x = 'abc'", v: str("abc"), want: "x = abc\n"},
	{src: `x = "a b"`, v: value.StrDQ("a b"), want: "x = a b\n"},
	{src: "x = ''", v: str(""), want: "x = \n"},
	{src: "x = ['abc';'def']", v: value.CharMatrix([]string{"abc", "def"}), want: "x =\n\nabc\ndef\n\n"},
	{src: "x = char(zeros(0,3))", v: value.NewChar([]int{0, 3}, nil), want: "x = \n"},
	{src: "x = char(zeros(1,0))", v: value.NewChar([]int{1, 0}, nil), want: "x = \n"},

	// function handles
	{src: "x = @sin", v: value.NewFuncHandle("sin", nil), want: "x = @sin\n"},
	{src: "x = @(x) x .^ 2 + 1", v: value.NewAnonFunc("@(x) x .^ 2 + 1", nil), want: "x =\n\n@(x) x .^ 2 + 1\n\n"},
	{src: "x = @() 42", v: value.NewAnonFunc("@() 42", nil), want: "x =\n\n@() 42\n\n"},
}

func TestDisplayScalars(t *testing.T) {
	runDisplayTable(t, "S", scalarCases)
	ranTables["S"] = true
}
