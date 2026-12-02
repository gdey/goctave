package display

import (
	"math"
	"testing"

	"github.com/gdey/goctave/value"
)

var matrixCases = []dcase{
	{src: "x = [1 2 3]", v: row(1, 2, 3), want: "x =\n\n   1   2   3\n\n"},
	{src: "x = [1.5 2.5]", v: row(1.5, 2.5), want: "x =\n\n   1.5000   2.5000\n\n"},
	{src: "x = [1 1000000]", v: row(1, 1000000), want: "x =\n\n   1.0000e+00   1.0000e+06\n\n"},
	{src: "x = [NaN 1 Inf]", v: row(nan, 1, inf), want: "x =\n\n      NaN   1.0000      Inf\n\n"},
	{src: "x = [1;2;3]", v: col(1, 2, 3), want: "x =\n\n   1\n   2\n   3\n\n"},
	{src: "x = 1:5", v: seq(1, 5), rng: true, want: "x =\n\n   1   2   3   4   5\n\n"},
	{src: "x = [1 2;3 4]", v: mat(2, 2, 1, 2, 3, 4), want: "x =\n\n   1   2\n   3   4\n\n"},
	{src: "x = magic(4)", v: mat(4, 4, 16, 2, 3, 13, 5, 11, 10, 8, 9, 7, 6, 12, 4, 14, 15, 1), want: `x =

   16    2    3   13
    5   11   10    8
    9    7    6   12
    4   14   15    1

`},
	{src: "x = [-1 2]", v: row(-1, 2), want: "x =\n\n  -1   2\n\n"},
	{src: "x = [-1.5 2.5]", v: row(-1.5, 2.5), want: "x =\n\n  -1.5000   2.5000\n\n"},
	{src: "x = [10 200;3000 4]", v: mat(2, 2, 10, 200, 3000, 4), want: "x =\n\n     10    200\n   3000      4\n\n"},
	{src: "x = [0.1 0.22 0.333]", v: row(0.1, 0.22, 0.333), want: "x =\n\n   0.1000   0.2200   0.3330\n\n"},
	{src: "x = [1.5 10.5 100.5]", v: row(1.5, 10.5, 100.5), want: "x =\n\n     1.5000    10.5000   100.5000\n\n"},
	{src: "x = [99999 100000]", v: row(99999, 100000), want: "x =\n\n    99999   100000\n\n"},
	{src: "x = [1.5; -2.25]", v: col(1.5, -2.25), want: "x =\n\n   1.5000\n  -2.2500\n\n"},
	{src: "x = [0 0.5]", v: row(0, 0.5), want: "x =\n\n        0   0.5000\n\n"},
	{src: "x = [1.5 NaN]", v: row(1.5, nan), want: "x =\n\n   1.5000      NaN\n\n"},
	{src: "x = [Inf -Inf]", v: row(inf, -inf), want: "x =\n\n      Inf     -Inf\n\n"},
	{src: "x = [NaN NaN]", v: row(nan, nan), want: "x =\n\n   NaN   NaN\n\n"},
	{src: "x = [1e5 1e-5]", v: row(1e5, 1e-5), want: "x =\n\n   1.0000e+05   1.0000e-05\n\n"},
	{src: "x = [0.001 1000]", v: row(0.001, 1000), want: "x =\n\n   1.0000e-03   1.0000e+03\n\n"},
	{src: "x = eye(2)", v: mat(2, 2, 1, 0, 0, 1), diag: true, want: "x =\n\nDiagonal Matrix\n\n   1   0\n   0   1\n\n"},
	{src: "x = [0.5 0.25; 0.125 1]", v: mat(2, 2, 0.5, 0.25, 0.125, 1), want: "x =\n\n   0.5000   0.2500\n   0.1250   1.0000\n\n"},
	{src: "x = [1 -1; -1 1]", v: mat(2, 2, 1, -1, -1, 1), want: "x =\n\n   1  -1\n  -1   1\n\n"},
	{src: "x = [100 -200 300]", v: row(100, -200, 300), want: "x =\n\n   100  -200   300\n\n"},
	{src: "x = [pi; exp(1)]", v: col(math.Pi, math.E), want: "x =\n\n   3.1416\n   2.7183\n\n"},
	{src: "x = [1000.5 2000.5]", v: row(1000.5, 2000.5), want: "x =\n\n   1000.5   2000.5\n\n"},
	{src: "x = [10.5 20.25]", v: row(10.5, 20.25), want: "x =\n\n   10.500   20.250\n\n"},
	// Column layout when the smallest element forces extra decimals:
	// fixed notation while 1+ld+1+rd < 10, e-notation from there.
	{src: "x = [1e-3 1]", v: row(1e-3, 1), want: "x =\n\n   1.0000e-03   1.0000e+00\n\n"},
	{src: "x = [0.01 1]", v: row(0.01, 1), want: "x =\n\n   0.010000   1.000000\n\n"},
	{src: "x = [0.05 0.5]", v: row(0.05, 0.5), want: "x =\n\n   0.050000   0.500000\n\n"},
	{src: "x = [1000.5 2]", v: row(1000.5, 2), want: "x =\n\n   1.0005e+03   2.0000e+00\n\n"},
	{src: "x = [100.5 2]", v: row(100.5, 2), want: "x =\n\n   100.5000     2.0000\n\n"},
	{src: "x = [12345.5 1.5]", v: row(12345.5, 1.5), want: "x =\n\n   1.2346e+04   1.5000e+00\n\n"},
	{src: "x = [0.001 0.002]", v: row(0.001, 0.002), want: "x =\n\n   1.0000e-03   2.0000e-03\n\n"},
	// Zeros inside e-notation columns print as a bare 0.
	{src: "x = [0 1e-5]", v: row(0, 1e-5), want: "x =\n\n            0   1.0000e-05\n\n"},
	// Three-digit exponents widen every column.
	{src: "x = [1e100 1.5]", v: row(1e100, 1.5), want: "x =\n\n   1.0000e+100    1.5000e+00\n\n"},
	// Integer-valued matrices with more than 6 digits use e-notation.
	{src: "x = [1e10 1]", v: row(1e10, 1), want: "x =\n\n   1.0000e+10   1.0000e+00\n\n"},
	{src: "x = [1e19 1]", v: row(1e19, 1), want: "x =\n\n   1.0000e+19   1.0000e+00\n\n"},
	// Negative zero prints as 0; a leading NaN hides the digits of the
	// integers that follow ([NaN -1000] has a field of 4).
	{src: "x = [0 -0]", v: row(0, math.Copysign(0, -1)), want: "x =\n\n   0   0\n\n"},
	{src: "x = [NaN 1.5 -Inf]", v: row(nan, 1.5, -inf), want: "x =\n\n      NaN   1.5000     -Inf\n\n"},
	{src: "x = [NaN -1000]", v: row(nan, -1000), want: "x =\n\n   NaN  -1000\n\n"},
	// An exact zero minimum counts as a number with one leading digit:
	// it asks for prec-1 decimals.
	{src: "x = [0 100.5]", v: row(0, 100.5), want: "x =\n\n          0   100.5000\n\n"},
	{src: "x = [0 0.001 1]", v: row(0, 0.001, 1), want: "x =\n\n        0   0.0010   1.0000\n\n"},
	{src: "x = [0 0.01]", v: row(0, 0.01), want: "x =\n\n          0   0.010000\n\n"},

	// Ranges (Options.IsRange). Integer ranges look like the equivalent
	// matrix; a range with a fractional element has columns one character
	// wider (conformance goldens display/range_display and
	// display/range_fractional, Octave 11.3).
	{src: "x = 0:2:8", v: rangeOf(0, 2, 8), rng: true, want: "x =\n\n   0   2   4   6   8\n\n"},
	{src: "x = 5:-1:1", v: rangeOf(5, -1, 1), rng: true, want: "x =\n\n   5   4   3   2   1\n\n"},
	{src: "x = 0:0.25:1", v: rangeOf(0, 0.25, 1), rng: true, want: "x =\n\n         0    0.2500    0.5000    0.7500    1.0000\n\n"},
	{src: "x = [0 0.25 0.5 0.75 1]", v: rangeOf(0, 0.25, 1), want: "x =\n\n        0   0.2500   0.5000   0.7500   1.0000\n\n"},

	// empties
	{src: "x = []", v: value.Empty(), want: "x = [](0x0)\n"},
	{src: "x = zeros(2,0)", v: value.Zeros(value.Double, 2, 0), want: "x = [](2x0)\n"},
	{src: "x = zeros(0,3)", v: value.Zeros(value.Double, 0, 3), want: "x = [](0x3)\n"},
	{src: "x = 1:0", v: value.Zeros(value.Double, 1, 0), want: "x = [](1x0)\n"},
	{src: "x = zeros(0,3,2)", v: value.Zeros(value.Double, 0, 3, 2), want: "x = [](0x3x2)\n"},
	{src: "x = int8(zeros(0,3))", v: value.Zeros(value.Int8, 0, 3), want: "x = [](0x3)\n"},
	{src: "x = true(0,0)", v: value.Zeros(value.Logical, 0, 0), want: "x = [](0x0)\n"},

	// column splitting
	{src: "x = 1:20", v: seq(1, 20), rng: true, want: `x =

 Columns 1 through 16:

    1    2    3    4    5    6    7    8    9   10   11   12   13   14   15   16

 Columns 17 through 20:

   17   18   19   20

`}, // an integer range is laid out like the equivalent matrix
	{src: "x = [1:20] + 0", v: seq(1, 20), want: `x =

 Columns 1 through 16:

    1    2    3    4    5    6    7    8    9   10   11   12   13   14   15   16

 Columns 17 through 20:

   17   18   19   20

`},
	{src: "x = [0.1:0.1:1; 1.1:0.1:2]", v: mat(2, 10, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1, 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 2), want: `x =

 Columns 1 through 8:

   0.1000   0.2000   0.3000   0.4000   0.5000   0.6000   0.7000   0.8000
   1.1000   1.2000   1.3000   1.4000   1.5000   1.6000   1.7000   1.8000

 Columns 9 and 10:

   0.9000   1.0000
   1.9000   2.0000

`},
	{src: "x = [100:113] + 0", v: seq(100, 113), want: `x =

 Columns 1 through 13:

   100   101   102   103   104   105   106   107   108   109   110   111   112

 Column 14:

   113

`},
	{src: "x = (1:13) + 0.5", v: row(1.5, 2.5, 3.5, 4.5, 5.5, 6.5, 7.5, 8.5, 9.5, 10.5, 11.5, 12.5, 13.5), want: `x =

 Columns 1 through 8:

    1.5000    2.5000    3.5000    4.5000    5.5000    6.5000    7.5000    8.5000

 Columns 9 through 13:

    9.5000   10.5000   11.5000   12.5000   13.5000

`},
	{src: "x = ones(1,20)", v: value.Ones(value.Double, 1, 20), want: "x =\n\n   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1\n\n"}, // a row of exactly 80 characters is not split
	{src: "x = ones(1,21)", v: value.Ones(value.Double, 1, 21), want: `x =

 Columns 1 through 20:

   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1   1

 Column 21:

   1

`},
	{v: seq(1, 10), cols: 20, want: `x =

 Columns 1 through 4:

    1    2    3    4

 Columns 5 through 8:

    5    6    7    8

 Columns 9 and 10:

    9   10

`},
	{v: row(1.5, 2.5), cols: 5, want: "x =\n\n Column 1:\n\n   1.5000\n\n Column 2:\n\n   2.5000\n\n"},
	{src: "x = int8(1:30)", v: typed[int8](1, 30, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30), want: `x =

 Columns 1 through 20:

   1   2   3   4   5   6   7   8   9  10  11  12  13  14  15  16  17  18  19  20

 Columns 21 through 30:

  21  22  23  24  25  26  27  28  29  30

`}, // integer-class matrices split like double matrices

	// N-d arrays
	{src: "x = zeros(2,2,2)", v: value.Zeros(value.Double, 2, 2, 2), want: `x =

ans(:,:,1) =

   0   0
   0   0

ans(:,:,2) =

   0   0
   0   0

`}, // blank lines around N-d pages
	{src: "x = reshape(1:8, 2, 2, 2) / 2", v: value.New([]int{2, 2, 2}, []float64{0.5, 1, 1.5, 2, 2.5, 3, 3.5, 4}), want: `x =

ans(:,:,1) =

   0.5000   1.5000
   1.0000   2.0000

ans(:,:,2) =

   2.5000   3.5000
   3.0000   4.0000

`},
	{src: "x = ones(1,2,1,2)", v: value.Ones(value.Double, 1, 2, 1, 2), want: `x =

ans(:,:,1,1) =

   1   1

ans(:,:,1,2) =

   1   1

`},

	// format long
	{src: "x = [1 2 3]", v: row(1, 2, 3), long: true, want: "x =\n\n   1   2   3\n\n"},
	{src: "x = [1.5 2.5]", v: row(1.5, 2.5), long: true, want: "x =\n\n   1.500000000000000   2.500000000000000\n\n"},
	{src: "x = [pi; exp(1)]", v: col(math.Pi, math.E), long: true, want: "x =\n\n   3.141592653589793\n   2.718281828459045\n\n"},
	{src: "x = [1e-5 1]", v: row(1e-5, 1), long: true, want: "x =\n\n   1.000000000000000e-05   1.000000000000000e+00\n\n"},
	{src: "x = pi*ones(1,5)", v: row(math.Pi, math.Pi, math.Pi, math.Pi, math.Pi), long: true, want: `x =

 Columns 1 through 4:

   3.141592653589793   3.141592653589793   3.141592653589793   3.141592653589793

 Column 5:

   3.141592653589793

`}, // 4 columns of width 20 fill the line exactly
	{src: "x = single([1.5 2.5])", v: typed[float32](1, 2, 1.5, 2.5), long: true, want: "x =\n\n   1.5000000   2.5000000\n\n"},
	{src: "x = single([1.5 2.5])", v: typed[float32](1, 2, 1.5, 2.5), want: "x =\n\n   1.5000   2.5000\n\n"},
	{src: "x = [10.5 2.25]", v: row(10.5, 2.25), long: true, want: "x =\n\n   1.050000000000000e+01   2.250000000000000e+00\n\n"}, // more than 16 digits: e-notation

	// complex matrices
	{src: "x = [1+2i, 3-4i]", v: crow(1+2i, 3-4i), want: "x =\n\n   1 + 2i   3 - 4i\n\n"},
	{src: "x = [1+2i, 3.5-1i]", v: crow(1+2i, 3.5-1i), want: "x =\n\n   1.0000 + 2.0000i   3.5000 - 1.0000i\n\n"},
	{src: "x = [1+2i; 3-4i]", v: value.ComplexMatrix([]int{2, 1}, []complex128{1 + 2i, 3 - 4i}), want: "x =\n\n   1 + 2i\n   3 - 4i\n\n"},
	{src: "x = [-1.5+0.5i, 2.25-0.75i]", v: crow(-1.5+0.5i, 2.25-0.75i), want: "x =\n\n  -1.5000 + 0.5000i   2.2500 - 0.7500i\n\n"},
	// Padding of real and imaginary parts of unequal width, and zero parts
	// printed as a bare 0.
	{src: "x = [10+2i, 3-40i]", v: crow(10+2i, 3-40i), want: "x =\n\n   10 +  2i    3 - 40i\n\n"},
	{src: "x = [1.5, 2i]", v: crow(1.5, 2i), want: "x =\n\n   1.5000 +      0i        0 + 2.0000i\n\n"},
	{src: "x = [-1-1i, 1+1i]", v: crow(-1-1i, 1+1i), want: "x =\n\n  -1 - 1i   1 + 1i\n\n"},
	{src: "x = [1+2i, 3.5-1i]", v: crow(1+2i, 3.5-1i), long: true, want: "x =\n\n Column 1:\n\n   1.000000000000000 + 2.000000000000000i\n\n Column 2:\n\n   3.500000000000000 - 1.000000000000000i\n\n"},
	{src: "x = [0.001+1i, 2]", v: crow(0.001+1i, 2), want: "x =\n\n   0.0010 + 1.0000i   2.0000 +      0i\n\n"},
	{src: "x = [0.001+1i, 2+2i]", v: crow(0.001+1i, 2+2i), want: "x =\n\n   0.0010 + 1.0000i   2.0000 + 2.0000i\n\n"},

	// integer classes and logical
	{src: "x = int8([1 2 3])", v: typed[int8](1, 3, 1, 2, 3), want: "x =\n\n  1  2  3\n\n"},
	{src: "x = int32([-1 20 300])", v: typed[int32](1, 3, -1, 20, 300), want: "x =\n\n    -1    20   300\n\n"},
	{src: "x = int32([10; -200])", v: typed[int32](2, 1, 10, -200), want: "x =\n\n    10\n  -200\n\n"},
	{src: "x = uint8([255 0])", v: typed[uint8](1, 2, 255, 0), want: "x =\n\n  255    0\n\n"},
	{src: "x = int16([1 2; 3 4])", v: typed[int16](2, 2, 1, 3, 2, 4), want: "x =\n\n  1  2\n  3  4\n\n"},
	{src: "x = uint16([100 2; 3 40])", v: typed[uint16](2, 2, 100, 3, 2, 40), want: "x =\n\n  100    2\n    3   40\n\n"},
	{src: "x = int8([-1 -2])", v: typed[int8](1, 2, -1, -2), want: "x =\n\n  -1  -2\n\n"},
	{src: "x = [true false true]", v: typed[bool](1, 3, true, false, true), want: "x =\n\n  1  0  1\n\n"},
	{src: "x = logical(eye(2))", v: typed[bool](2, 2, true, false, false, true), want: "x =\n\n  1  0\n  0  1\n\n"},
	{src: "x = [true; false]", v: typed[bool](2, 1, true, false), want: "x =\n\n  1\n  0\n\n"},
	{src: "x = int8([1 2 3])", v: typed[int8](1, 3, 1, 2, 3), long: true, want: "x =\n\n  1  2  3\n\n"},
}

func TestDisplayMatrices(t *testing.T) {
	runDisplayTable(t, "M", matrixCases)
	ranTables["M"] = true
}
