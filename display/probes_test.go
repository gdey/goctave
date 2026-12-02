package display

import (
	"math"
	"strings"
	"testing"

	"github.com/gdey/goctave/value"
)

// Probes are oracle cases without a hand-written expectation: they record
// what the package prints today in testdata/oracle_expected.txt so that the
// next run of testdata/oracle_cases.m through a real Octave shows where the
// inferred rules are still wrong. Every probe is UNVERIFIED until such a run
// is added to truthRuns; from then on TestOracleFiles compares the package
// output with the real one. They cover the places where a rule had to be
// guessed (see the UNVERIFIED notes in real.go, printf.go and num2str.go).

// dprobe is a display probe. src is a complete statement: "x = ..." is
// shown with Display under the name x, "disp(...)" with Disp.
type dprobe struct {
	src  string
	v    value.Value
	long bool
}

func negZero() float64 { return math.Copysign(0, -1) }

func cmat(r, c int, zs ...complex128) *value.Array {
	cm := make([]complex128, len(zs))
	for i := 0; i < r; i++ {
		for j := 0; j < c; j++ {
			cm[i+j*r] = zs[i*c+j]
		}
	}
	return value.ComplexMatrix([]int{r, c}, cm)
}

func eye(n int, scale float64) *value.Array {
	d := make([]float64, n*n)
	for i := 0; i < n; i++ {
		d[i+i*n] = scale
	}
	return value.MarkDiagMatrix(value.Matrix(n, n, d))
}

func scaled(a *value.Array, f, add float64) *value.Array {
	xs := a.Float64s()
	out := make([]float64, len(xs))
	for i, x := range xs {
		out[i] = x*f + add
	}
	return value.Matrix(a.Dims()[0], a.Dims()[1], out)
}

func structArr(dims []int, fields ...string) *value.Struct {
	return value.NewStructArray(dims, fields...)
}

var displayProbes = []dprobe{
	// integer-valued scalars around the integer/e-notation boundary
	{src: "x = 999999", v: num(999999)},
	{src: "x = 1000000", v: num(1000000)},
	{src: "x = 1234567", v: num(1234567)},
	{src: "x = 12345678", v: num(12345678)},
	{src: "x = -100000", v: num(-100000)},
	{src: "x = -999999", v: num(-999999)},
	{src: "x = -1234567", v: num(-1234567)},
	{src: "x = 123456", v: num(123456)},
	// non-integers around the fixed/e-notation boundaries
	{src: "x = 99999.5", v: num(99999.5)},
	{src: "x = 9999.5", v: num(9999.5)},
	{src: "x = 99999.9", v: num(99999.9)},
	{src: "x = 100000.5", v: num(100000.5)},
	{src: "x = 0.002", v: num(0.002)},
	{src: "x = 0.009", v: num(0.009)},
	{src: "x = 0.01", v: num(0.01)},
	{src: "x = 0.0999999", v: num(0.0999999)},
	{src: "x = 0.099", v: num(0.099)},
	{src: "x = 0.999999", v: num(0.999999)},
	{src: "x = 999.99999", v: num(999.99999)},
	{src: "x = -0.001", v: num(-0.001)},
	{src: "x = -0.05", v: num(-0.05)},
	{src: "x = -12345.5", v: num(-12345.5)},
	{src: "x = 1e-5+1e-10", v: num(1e-5 + 1e-10)},
	// format long
	{src: "x = 0.5", v: num(0.5), long: true},
	{src: "x = 0.01", v: num(0.01), long: true},
	{src: "x = 0.001", v: num(0.001), long: true},
	{src: "x = 10.5", v: num(10.5), long: true},
	{src: "x = 12345.678", v: num(12345.678), long: true},
	{src: "x = 100000", v: num(100000), long: true},
	{src: "x = 123456789", v: num(123456789), long: true},
	{src: "x = 123456789012345", v: num(123456789012345), long: true},
	{src: "x = 1e15", v: num(1e15), long: true},
	{src: "x = 1234567890123456", v: num(1234567890123456), long: true},
	{src: "x = 2^53", v: num(9007199254740992), long: true},
	{src: "x = 1e16", v: num(1e16), long: true},
	{src: "x = 1e17", v: num(1e17), long: true},
	{src: "x = 1e15+0.5", v: num(1e15 + 0.5), long: true},
	{src: "x = 99999.5", v: num(99999.5), long: true},
	{src: "x = -pi", v: num(-math.Pi), long: true},
	{src: "x = 1e5/3", v: num(1e5 / 3), long: true},
	{src: "x = NaN", v: num(nan), long: true},
	// single precision
	{src: "x = single(0.05)", v: single(1, 1, 0.05)},
	{src: "x = single(100000)", v: single(1, 1, 100000)},
	{src: "x = single(1234567)", v: single(1, 1, 1234567)},
	{src: "x = single(1e10)", v: single(1, 1, 1e10)},
	{src: "x = single(12345.5)", v: single(1, 1, 12345.5)},
	{src: "x = single(0.05)", v: single(1, 1, 0.05), long: true},
	{src: "x = single(0.001)", v: single(1, 1, 0.001), long: true},
	{src: "x = single(10.5)", v: single(1, 1, 10.5), long: true},
	{src: "x = single(12345.5)", v: single(1, 1, 12345.5), long: true},
	{src: "x = single(1234567)", v: single(1, 1, 1234567), long: true},
	{src: "x = single(123456789)", v: single(1, 1, 123456789), long: true},
	{src: "x = single(1e10)", v: single(1, 1, 1e10), long: true},
	{src: "x = single([10.5 2.25])", v: single(1, 2, 10.5, 2.25), long: true},
	{src: "x = single([0.05 1])", v: single(1, 2, 0.05, 1), long: true},
	{src: "x = single([1 2 3])", v: single(1, 3, 1, 2, 3)},
	{src: "x = single([1.5 NaN Inf])", v: single(1, 3, 1.5, float32(nan), float32(inf))},

	// integer-valued matrices with large values
	{src: "x = [1 999999]", v: row(1, 999999)},
	{src: "x = [1 1234567]", v: row(1, 1234567)},
	{src: "x = [1000000 2000000]", v: row(1000000, 2000000)},
	{src: "x = [1 12345678]", v: row(1, 12345678)},
	{src: "x = [-100000 1]", v: row(-100000, 1)},
	{src: "x = [-999999 1]", v: row(-999999, 1)},
	{src: "x = [-1000000 1]", v: row(-1000000, 1)},
	{src: "x = [123456; -654321]", v: col(123456, -654321)},
	{src: "x = [1 2; 3 4] * 1e5", v: mat(2, 2, 1e5, 2e5, 3e5, 4e5)},
	{src: "x = [1 2; 3 4] * 1e6", v: mat(2, 2, 1e6, 2e6, 3e6, 4e6)},
	{src: "x = [1e10 1]", v: row(1e10, 1), long: true},
	{src: "x = [1e15 1]", v: row(1e15, 1), long: true},
	{src: "x = [1e16 1]", v: row(1e16, 1), long: true},
	{src: "x = [123456789 1]", v: row(123456789, 1), long: true},
	// mixed magnitudes
	{src: "x = [99999.5 1]", v: row(99999.5, 1)},
	{src: "x = [0.5 100000]", v: row(0.5, 100000)},
	{src: "x = [1 2.5 1000]", v: row(1, 2.5, 1000)},
	{src: "x = [1 2.5 10000]", v: row(1, 2.5, 10000)},
	{src: "x = [1 2.5 100000]", v: row(1, 2.5, 100000)},
	{src: "x = [0.01 0.02]", v: row(0.01, 0.02)},
	{src: "x = [0.011 0.5]", v: row(0.011, 0.5)},
	{src: "x = [0.1 99.5]", v: row(0.1, 99.5)},
	{src: "x = [0.01 99.5]", v: row(0.01, 99.5)},
	{src: "x = [0.5 999.5]", v: row(0.5, 999.5)},
	{src: "x = [0.05 999.5]", v: row(0.05, 999.5)},
	{src: "x = [1e5+0.5 1]", v: row(1e5+0.5, 1)},
	{src: "x = [1e-10 1]", v: row(1e-10, 1)},
	{src: "x = [1e-10 0]", v: row(1e-10, 0)},
	{src: "x = [0.001 0]", v: row(0.001, 0)},
	{src: "x = [0 0]", v: row(0, 0)},
	{src: "x = [0; 0.05; 12.5]", v: col(0, 0.05, 12.5)},
	{src: "x = [1.5 2.5; 1000.5 4]", v: mat(2, 2, 1.5, 2.5, 1000.5, 4)},
	{src: "x = [1e5 2e5] + 0.5", v: row(1e5+0.5, 2e5+0.5)},
	{src: "x = [1e-200 1e200]", v: row(1e-200, 1e200)},
	{src: "x = [1e-200 1]", v: row(1e-200, 1)},
	// negative entries
	{src: "x = [-0.001 1]", v: row(-0.001, 1)},
	{src: "x = [-1.5 -2.5]", v: row(-1.5, -2.5)},
	{src: "x = [-10.5 2]", v: row(-10.5, 2)},
	{src: "x = [-100.5 2.5]", v: row(-100.5, 2.5)},
	{src: "x = [-1000.5 2.5]", v: row(-1000.5, 2.5)},
	{src: "x = [-0 1.5]", v: row(negZero(), 1.5)},
	{src: "x = [0 -1.5]", v: row(0, -1.5)},
	{src: "x = [-1e-5 1]", v: row(-1e-5, 1)},
	{src: "x = [-1; -22; -333]", v: col(-1, -22, -333)},
	{src: "x = [-99999 -100000]", v: row(-99999, -100000)},
	// NaN and Inf
	{src: "x = [NaN 1]", v: row(nan, 1)},
	{src: "x = [1 NaN]", v: row(1, nan)},
	{src: "x = [NaN 1 2]", v: row(nan, 1, 2)},
	{src: "x = [1 NaN 1000]", v: row(1, nan, 1000)},
	{src: "x = [NaN 1000]", v: row(nan, 1000)},
	{src: "x = [1000 NaN]", v: row(1000, nan)},
	{src: "x = [-1000 NaN]", v: row(-1000, nan)},
	{src: "x = [NaN 100000]", v: row(nan, 100000)},
	{src: "x = [NaN 1e10]", v: row(nan, 1e10)},
	{src: "x = [1e10 NaN]", v: row(1e10, nan)},
	{src: "x = [NaN -5]", v: row(nan, -5)},
	{src: "x = [NaN; 12345; 5]", v: col(nan, 12345, 5)},
	{src: "x = [5; NaN; 12345]", v: col(5, nan, 12345)},
	{src: "x = [NaN 0.5]", v: row(nan, 0.5)},
	{src: "x = [NaN 0.001]", v: row(nan, 0.001)},
	{src: "x = [Inf 1]", v: row(inf, 1)},
	{src: "x = [1 Inf]", v: row(1, inf)},
	{src: "x = [-Inf 1.5]", v: row(-inf, 1.5)},
	{src: "x = [Inf 1000]", v: row(inf, 1000)},
	{src: "x = [Inf 100000]", v: row(inf, 100000)},
	{src: "x = [Inf 12345.5]", v: row(inf, 12345.5)},
	{src: "x = [NaN Inf]", v: row(nan, inf)},
	{src: "x = [Inf Inf]", v: row(inf, inf)},
	{src: "x = [NaN; Inf; 1]", v: col(nan, inf, 1)},
	{src: "x = [NaN NaN; NaN NaN]", v: mat(2, 2, nan, nan, nan, nan)},
	{src: "x = [Inf 0]", v: row(inf, 0)},
	{src: "x = [NaN 0]", v: row(nan, 0)},
	{src: "x = [NaN 1.5]", v: row(nan, 1.5), long: true},
	{src: "x = [NaN 1]", v: row(nan, 1), long: true},
	{src: "x = [Inf 1]", v: row(inf, 1), long: true},
	// format long matrices
	{src: "x = [1 2.5]", v: row(1, 2.5), long: true},
	{src: "x = [0.5 100]", v: row(0.5, 100), long: true},
	{src: "x = [0.05 1]", v: row(0.05, 1), long: true},
	{src: "x = [0 0.5]", v: row(0, 0.5), long: true},
	{src: "x = [0 0.05]", v: row(0, 0.05), long: true},
	{src: "x = [123456 1.5]", v: row(123456, 1.5), long: true},
	{src: "x = [1:12] / 2", v: scaled(seq(1, 12), 0.5, 0), long: true},
	{src: "x = [1:30] + 0", v: seq(1, 30), long: true},

	// integer classes and logical
	{src: "x = int8([-128 127])", v: typed[int8](1, 2, -128, 127)},
	{src: "x = uint8([0 255; 7 8])", v: typed[uint8](2, 2, 0, 7, 255, 8)},
	{src: "x = int16([100 -5; 7 8])", v: typed[int16](2, 2, 100, 7, -5, 8)},
	{src: "x = [intmax('int32') intmin('int32')]", v: typed[int32](1, 2, math.MaxInt32, math.MinInt32)},
	{src: "x = [intmax('int64') intmin('int64')]", v: typed[int64](1, 2, math.MaxInt64, math.MinInt64)},
	{src: "x = [intmax('uint64') 0]", v: typed[uint64](1, 2, math.MaxUint64, 0)},
	{src: "x = int8(-5)", v: typed[int8](1, 1, -5)},
	{src: "x = uint16(65535)", v: typed[uint16](1, 1, 65535)},
	{src: "x = int32([1; -22; 333])", v: typed[int32](3, 1, 1, -22, 333)},
	{src: "x = int8([0 0])", v: typed[int8](1, 2, 0, 0)},
	{src: "x = -int16(1:25)", v: negInt16(25)},
	{src: "x = int32(1:20) * 1000", v: mulInt32(20, 1000)},
	{src: "x = true(2,3)", v: typed[bool](2, 3, true, true, true, true, true, true)},
	{src: "x = [1 2 3] > 2", v: typed[bool](1, 3, false, false, true)},
	{src: "x = true(1,30)", v: value.Ones(value.Logical, 1, 30)},

	// ranges
	{src: "x = 0:5", v: vrange(0, 1, 5)},
	{src: "x = -2:2", v: vrange(-2, 1, 2)},
	{src: "x = 0:-1:-4", v: vrange(0, -1, -4)},
	{src: "x = -5:-1", v: vrange(-5, 1, -1)},
	{src: "x = 10:10:100", v: vrange(10, 10, 100)},
	{src: "x = 1:4:10", v: vrange(1, 4, 10)},
	{src: "x = 0:3:10", v: vrange(0, 3, 10)},
	{src: "x = 8:3:99", v: vrange(8, 3, 99)},
	{src: "x = 99:-3:8", v: vrange(99, -3, 8)},
	{src: "x = 1:1", v: vrange(1, 1, 1)},
	{src: "x = 2.5:2.5", v: vrange(2.5, 1, 2.5)},
	{src: "x = 0:100000:500000", v: vrange(0, 100000, 500000)},
	{src: "x = 0:1e6:3e6", v: vrange(0, 1e6, 3e6)},
	{src: "x = 1e5:1e5:5e5", v: vrange(1e5, 1e5, 5e5)},
	{src: "x = 0:0.1:0.5", v: vrange(0, 0.1, 0.5)},
	{src: "x = 1:0.5:3", v: vrange(1, 0.5, 3)},
	{src: "x = 0.5:1:4.5", v: vrange(0.5, 1, 4.5)},
	{src: "x = -1:0.5:1", v: vrange(-1, 0.5, 1)},
	{src: "x = 0:-0.25:-1", v: vrange(0, -0.25, -1)},
	{src: "x = 1:-0.5:-1", v: vrange(1, -0.5, -1)},
	{src: "x = -3:0.5:-1", v: vrange(-3, 0.5, -1)},
	{src: "x = 0:0.3:1", v: vrange(0, 0.3, 1)},
	{src: "x = 1:0.3:10", v: vrange(1, 0.3, 10)},
	{src: "x = 9.5:0.25:10.5", v: vrange(9.5, 0.25, 10.5)},
	{src: "x = 100:0.5:102", v: vrange(100, 0.5, 102)},
	{src: "x = 1000:0.5:1002", v: vrange(1000, 0.5, 1002)},
	{src: "x = 99999:0.5:100000", v: vrange(99999, 0.5, 100000)},
	{src: "x = 0:0.01:0.05", v: vrange(0, 0.01, 0.05)},
	{src: "x = 0:0.001:0.003", v: vrange(0, 0.001, 0.003)},
	{src: "x = 0.01:0.01:0.05", v: vrange(0.01, 0.01, 0.05)},
	{src: "x = 0:0.25:5", v: vrange(0, 0.25, 5)},
	{src: "x = -10:10", v: vrange(-10, 1, 10)},
	{src: "x = 0:0.25:1", v: vrange(0, 0.25, 1), long: true},
	{src: "x = 1:5", v: vrange(1, 1, 5), long: true},
	{src: "x = (0:0.25:1)'", v: col(0, 0.25, 0.5, 0.75, 1)},
	{src: "x = (0:0.25:1) + 0", v: rangeOf(0, 0.25, 1)},
	{src: "x = -(0:0.25:1)", v: row(negZero(), -0.25, -0.5, -0.75, -1)},
	{src: "r = 0:0.25:1; x = r(1:3)", v: row(0, 0.25, 0.5)},
	{src: "r = 0:0.25:1; x = r", v: vrange(0, 0.25, 1)},
	{src: "x = {0:0.25:1}", v: cell(vrange(0, 0.25, 1))},
	{src: "x = struct('r', 0:0.25:1)", v: strct("r", vrange(0, 0.25, 1))},
	{src: "disp(0:0.25:1)", v: vrange(0, 0.25, 1)},
	{src: "disp(1:5)", v: vrange(1, 1, 5)},
	{src: "disp(0:0.25:5)", v: vrange(0, 0.25, 5)},

	// diagonal matrices
	{src: "x = eye(3)", v: eye(3, 1)},
	{src: "x = eye(2) * 2.5", v: eye(2, 2.5)},
	{src: "x = eye(2) * 0.001", v: eye(2, 0.001)},
	{src: "x = -eye(2)", v: eye(2, -1)},
	{src: "x = eye(2) * 1e6", v: eye(2, 1e6)},
	{src: "x = eye(1)", v: num(1)},
	{src: "x = eye(2)", v: eye(2, 1), long: true},
	{src: "disp(eye(2))", v: eye(2, 1)},
	{src: "disp(eye(2) * 2.5)", v: eye(2, 2.5)},
	{src: "x = {eye(2)}", v: cell(eye(2, 1))},
	{src: "x = eye(2) + 0", v: mat(2, 2, 1, 0, 0, 1)},

	// complex scalars
	{src: "x = 1 + 0.5i", v: value.Complex(1, 0.5)},
	{src: "x = 100000 + 1i", v: value.Complex(100000, 1)},
	{src: "x = 1234567 + 1i", v: value.Complex(1234567, 1)},
	{src: "x = 0.05 + 1i", v: value.Complex(0.05, 1)},
	{src: "x = 0.001 + 0.002i", v: value.Complex(0.001, 0.002)},
	{src: "x = 1e5 + 0.5i", v: value.Complex(1e5, 0.5)},
	{src: "x = 1000.5 + 2i", v: value.Complex(1000.5, 2)},
	{src: "x = -0.5 - 0.25i", v: value.Complex(-0.5, -0.25)},
	{src: "x = -100 + 5i", v: value.Complex(-100, 5)},
	{src: "x = complex(NaN, NaN)", v: value.Complex(nan, nan)},
	{src: "x = complex(Inf, 1.5)", v: value.Complex(inf, 1.5)},
	{src: "x = complex(-Inf, -Inf)", v: value.Complex(-inf, -inf)},
	{src: "x = complex(1.5, NaN)", v: value.Complex(1.5, nan)},
	{src: "x = complex(0, 0)", v: value.Complex(0, 0)},
	{src: "x = complex(1, -0)", v: value.Complex(1, negZero())},
	{src: "x = complex(0, 0.5)", v: value.Complex(0, 0.5)},
	{src: "x = 1e100 + 1i", v: value.Complex(1e100, 1)},
	{src: "x = 3 + 4i", v: value.Complex(3, 4), long: true},
	{src: "x = 0.05 + 1i", v: value.Complex(0.05, 1), long: true},
	{src: "x = 10.5 + 1i", v: value.Complex(10.5, 1), long: true},
	{src: "x = single(1.5 + 2.5i)", v: typed[complex64](1, 1, complex(1.5, 2.5))},
	// complex matrices
	{src: "x = [1+2i, 3.5+1e5i]", v: crow(1+2i, complex(3.5, 1e5))},
	{src: "x = [0.001+0.001i, 1+1i]", v: crow(complex(0.001, 0.001), 1+1i)},
	{src: "x = [1e6+1i, 2]", v: crow(complex(1e6, 1), 2)},
	{src: "x = [100000+1i, 2]", v: crow(complex(100000, 1), 2)},
	{src: "x = [complex(NaN,1), 2+2i]", v: crow(complex(nan, 1), 2+2i)},
	{src: "x = [complex(Inf,1), 2+2i]", v: crow(complex(inf, 1), 2+2i)},
	{src: "x = [complex(1.5,NaN), 2]", v: crow(complex(1.5, nan), 2)},
	{src: "x = [complex(1.5,-Inf), 2]", v: crow(complex(1.5, inf*-1), 2)},
	{src: "x = [1+2i; -3-4i]", v: ccol(1+2i, -3-4i)},
	{src: "x = [100+2i; 3-4.5i]", v: ccol(100+2i, complex(3, -4.5))},
	{src: "x = [1+2i, 3-4i; -5+6i, 7]", v: cmat(2, 2, 1+2i, 3-4i, -5+6i, 7)},
	{src: "x = [0.5+100.5i, 1]", v: crow(complex(0.5, 100.5), 1)},
	{src: "x = [1000.5+1i, 1]", v: crow(complex(1000.5, 1), 1)},
	{src: "x = [0.05+1i, 1+1i]", v: crow(complex(0.05, 1), 1+1i)},
	{src: "x = [1i, 2i]", v: crow(1i, 2i)},
	{src: "x = [0.5i, 2]", v: crow(0.5i, 2)},
	{src: "x = (1:8) + (1:8)*i", v: crow(1+1i, 2+2i, 3+3i, 4+4i, 5+5i, 6+6i, 7+7i, 8+8i)},
	{src: "x = ((1:6) + (1:6)*i) / 2", v: crow(0.5+0.5i, 1+1i, 1.5+1.5i, 2+2i, 2.5+2.5i, 3+3i)},
	{src: "x = [1+2i, 3-4i]", v: crow(1+2i, 3-4i), long: true},
	{src: "x = [1e-5+1i, 1]", v: crow(complex(1e-5, 1), 1)},
	{src: "x = [1e100+1i, 1]", v: crow(complex(1e100, 1), 1)},

	// column splitting
	{src: "x = [1:20; 21:40]", v: twoRows(20)},
	{src: "x = -(1:20)", v: scaled(seq(1, 20), -1, 0)},
	{src: "x = (1:10) * 1e5 + 0.5", v: scaled(seq(1, 10), 1e5, 0.5)},
	{src: "x = (1:10) * 100.5", v: scaled(seq(1, 10), 100.5, 0)},
	{src: "x = (1:27) * 100", v: scaled(seq(1, 27), 100, 0)},
	{src: "x = [NaN 1:20]", v: nanThen(20)},
	{src: "x = (1:16) * 1000", v: scaled(seq(1, 16), 1000, 0)},
	{src: "x = (1:17) * 1000", v: scaled(seq(1, 17), 1000, 0)},
	{src: "x = ones(1,8) * 0.5", v: scaled(value.Ones(value.Double, 1, 8), 0.5, 0)},
	{src: "x = ones(1,9) * 0.5", v: scaled(value.Ones(value.Double, 1, 9), 0.5, 0)},
	{src: "x = ones(2,3,2) * 1.5", v: value.New([]int{2, 3, 2}, []float64{1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 1.5, 1.5})},
	{src: "x = int8(ones(2,2,2))", v: value.Ones(value.Int8, 2, 2, 2)},

	// empty shapes
	{src: "x = zeros(3,0)", v: value.Zeros(value.Double, 3, 0)},
	{src: "x = zeros(0,0,0)", v: value.Zeros(value.Double, 0, 0, 0)},
	{src: "x = single([])", v: value.Zeros(value.Single, 0, 0)},
	{src: "x = true(2,0)", v: value.Zeros(value.Logical, 2, 0)},
	{src: "x = char(zeros(3,0))", v: value.NewChar([]int{3, 0}, nil)},
	{src: "x = char(zeros(0,0))", v: value.NewChar([]int{0, 0}, nil)},
	{src: `x = ""`, v: value.StrDQ("")},
	{src: "x = cell(3,0)", v: value.NewCell(3, 0)},
	{src: "x = cell(0,3,2)", v: value.NewCell(0, 3, 2)},
	{src: "x = struct('a', cell(0,3))", v: structArr([]int{0, 3}, "a")},
	{src: "x = struct('a', {{}})", v: strct("a", value.NewCell(0, 0))},
	{src: "x = complex(zeros(0,3))", v: value.Zeros(value.Double, 0, 3)},
	{src: "disp(zeros(3,0))", v: value.Zeros(value.Double, 3, 0)},
	{src: "disp(1:0)", v: value.Zeros(value.Double, 1, 0)},
	{src: "disp(cell(2,0))", v: value.NewCell(2, 0)},
	{src: "disp(char(zeros(0,3)))", v: value.NewChar([]int{0, 3}, nil)},
	{src: "disp(struct('a', {}))", v: structArr([]int{0, 0}, "a")},

	// cells and structs
	{src: "x = {1, {2, 'a'; [1 2 3], {}}}", v: cell(num(1), value.CellFrom([]int{2, 2}, []value.Value{num(2), row(1, 2, 3), str("a"), value.NewCell(0, 0)}))},
	{src: "x = {[1.5 2.5; 3 4]}", v: cell(mat(2, 2, 1.5, 2.5, 3, 4))},
	{src: "x = {true, int8(5), single(2.5)}", v: cell(value.Bool(true), typed[int8](1, 1, 5), single(1, 1, 2.5))},
	{src: "x = {[true false], int8([1 -2])}", v: cell(typed[bool](1, 2, true, false), typed[int8](1, 2, 1, -2))},
	{src: "x = {-1, -1.5, [-1 2]}", v: cell(num(-1), num(-1.5), row(-1, 2))},
	{src: "x = {1e10, 0.001, NaN, -Inf}", v: cell(num(1e10), num(0.001), num(nan), num(-inf))},
	{src: "x = {[1+2i 3-4i], 0.5i}", v: cell(crow(1+2i, 3-4i), value.Complex(0, 0.5))},
	{src: "x = {zeros(2,0), '', {}, cell(1,0)}", v: cell(value.Zeros(value.Double, 2, 0), str(""), value.NewCell(0, 0), value.NewCell(1, 0))},
	{src: "x = {1:20}", v: cell(vrange(1, 1, 20))},
	{src: "x = {{{}}}", v: cell(cell(value.NewCell(0, 0)))},
	{src: "x = {{1, 2}, {3; 4}}", v: cell(cell(num(1), num(2)), value.CellFrom([]int{2, 1}, []value.Value{num(3), num(4)}))},
	{src: "x = {struct('a', {1, 2})}", v: cell(structArr([]int{1, 2}, "a"))},
	{src: "x = {struct('a', 1, 'b', {{2, 'c'}})}", v: cell(strct("a", num(1), "b", cell(num(2), str("c"))))},
	{src: "x = {zeros(2,2,2)}", v: cell(value.Zeros(value.Double, 2, 2, 2))},
	{src: "x = struct('m', [1.5 2.5; 3 4], 'c', {{1, 'two'}}, 's', struct('t', struct('u', 5)))", v: strct("m", mat(2, 2, 1.5, 2.5, 3, 4), "c", cell(num(1), str("two")), "s", strct("t", strct("u", num(5))))},
	{src: "x = struct('c', {{1, {2, [3 4]}}})", v: strct("c", cell(num(1), cell(num(2), row(3, 4))))},
	{src: "x = struct('z', 0.5i, 'b', [true false], 'e', zeros(0,3))", v: strct("z", value.Complex(0, 0.5), "b", typed[bool](1, 2, true, false), "e", value.Zeros(value.Double, 0, 3))},
	{src: "x = struct('n', zeros(1,2,2))", v: strct("n", value.Zeros(value.Double, 1, 2, 2))},
	{src: "x = struct('s', struct('a', {}))", v: strct("s", structArr([]int{0, 0}, "a"))},
	{src: "x = struct('w', 1:20)", v: strct("w", vrange(1, 1, 20))},
	{src: "x = repmat(struct('a', 1, 'b', 2), 3, 1)", v: structArr([]int{3, 1}, "a", "b")},
	{src: "x = repmat(struct(), 1, 3)", v: structArr([]int{1, 3})},
	{src: "x = repmat(struct('a', 1), 2, 2, 2)", v: structArr([]int{2, 2, 2}, "a")},
	{src: "disp({})", v: value.NewCell(0, 0)},
	{src: "disp({1, 'a', [1 2; 3 4]})", v: cell(num(1), str("a"), mat(2, 2, 1, 2, 3, 4))},
	{src: "disp(struct())", v: value.NewStruct()},
	{src: "disp(struct('a', 1, 's', struct('b', [1 2])))", v: strct("a", num(1), "s", strct("b", row(1, 2)))},
	{src: "disp(struct('c', {{1, 2}}))", v: strct("c", cell(num(1), num(2)))},
	{src: "disp({struct('a', 1)})", v: cell(strct("a", num(1)))},

	// disp variants
	{src: "disp(-0)", v: num(negZero())},
	{src: "disp(1e5)", v: num(1e5)},
	{src: "disp(1234567)", v: num(1234567)},
	{src: "disp(0.001)", v: num(0.001)},
	{src: "disp([1.5 NaN])", v: row(1.5, nan)},
	{src: "disp([1e10 1])", v: row(1e10, 1)},
	{src: "disp(int8([1; 2]))", v: typed[int8](2, 1, 1, 2)},
	{src: "disp(int32([-5; 10]))", v: typed[int32](2, 1, -5, 10)},
	{src: "disp(true(2,2))", v: value.Ones(value.Logical, 2, 2)},
	{src: "disp([1+2i; 3.5-4i])", v: ccol(1+2i, complex(3.5, -4))},
	{src: "disp(0.001 + 1i)", v: value.Complex(0.001, 1)},
	{src: "disp(-1 - 1i)", v: value.Complex(-1, -1)},
	{src: "disp(single(2.5))", v: single(1, 1, 2.5)},
	{src: "disp(-pi)", v: num(-math.Pi), long: true},
	{src: "disp([0.05 1])", v: row(0.05, 1), long: true},
	{src: "disp(ones(2,2,2))", v: value.Ones(value.Double, 2, 2, 2)},
	{src: "disp([1 2; 3 4] * 0.5)", v: mat(2, 2, 0.5, 1, 1.5, 2)},
	{src: "disp((1:13) + 0.5)", v: scaled(seq(1, 13), 1, 0.5)},
}

func negInt16(n int) *value.Array {
	xs := make([]int16, n)
	for i := range xs {
		xs[i] = int16(-(i + 1))
	}
	return value.New([]int{1, n}, xs)
}

func mulInt32(n int, f int32) *value.Array {
	xs := make([]int32, n)
	for i := range xs {
		xs[i] = int32(i+1) * f
	}
	return value.New([]int{1, n}, xs)
}

func twoRows(n int) *value.Array {
	xs := make([]float64, 0, 2*n)
	for j := 1; j <= n; j++ {
		xs = append(xs, float64(j), float64(j+n))
	}
	return value.Matrix(2, n, xs)
}

func nanThen(n int) *value.Array {
	xs := []float64{nan}
	for j := 1; j <= n; j++ {
		xs = append(xs, float64(j))
	}
	return value.Row(xs...)
}

// sprobe is a probe of one of the string conversions; src is an Octave
// expression yielding a char array, which the script prints with disp.
type sprobe struct {
	src string
	got func() (string, error)
}

func n2s(v value.Value, arg value.Value) func() (string, error) {
	return func() (string, error) { return Num2Str(v, arg) }
}

func m2s(v value.Value, prec int) func() (string, error) {
	return func() (string, error) { return Mat2Str(v, prec) }
}

func i2s(x float64) func() (string, error) {
	return func() (string, error) { return Int2Str(x), nil }
}

func spf(format string, args ...value.Value) func() (string, error) {
	return func() (string, error) { return Sprintf(format, args) }
}

var stringProbes = []sprobe{
	// num2str
	{"num2str([-1.5 2.5])", n2s(row(-1.5, 2.5), nil)},
	{"num2str([1.5 -2.5])", n2s(row(1.5, -2.5), nil)},
	{"num2str(-0.5)", n2s(num(-0.5), nil)},
	{"num2str([10 -200])", n2s(row(10, -200), nil)},
	{"num2str([-1 -2])", n2s(row(-1, -2), nil)},
	{"num2str([-10; 5])", n2s(col(-10, 5), nil)},
	{"num2str([1 NaN -3])", n2s(row(1, nan, -3), nil)},
	{"num2str([1.5 NaN])", n2s(row(1.5, nan), nil)},
	{"num2str([Inf -Inf])", n2s(row(inf, -inf), nil)},
	{"num2str(123456789)", n2s(num(123456789), nil)},
	{"num2str(1.23456789e10)", n2s(num(1.23456789e10), nil)},
	{"num2str(1e16)", n2s(num(1e16), nil)},
	{"num2str(1e23)", n2s(num(1e23), nil)},
	{"num2str(1e5+0.5)", n2s(num(1e5+0.5), nil)},
	{"num2str(-0)", n2s(num(negZero()), nil)},
	{"num2str(1e-20)", n2s(num(1e-20), nil)},
	{"num2str(0.000123456789)", n2s(num(0.000123456789), nil)},
	{"num2str([0.001 1000])", n2s(row(0.001, 1000), nil)},
	{"num2str([1 2; 3 4] * 0.5)", n2s(mat(2, 2, 0.5, 1, 1.5, 2), nil)},
	{"num2str([1.5 1000.25; 3 4])", n2s(mat(2, 2, 1.5, 1000.25, 3, 4), nil)},
	{"num2str(int8([1 -2 3]))", n2s(typed[int8](1, 3, 1, -2, 3), nil)},
	{"num2str(uint8([1 2; 30 4]))", n2s(typed[uint8](2, 2, 1, 30, 2, 4), nil)},
	{"num2str(true(2))", n2s(value.Ones(value.Logical, 2, 2), nil)},
	{"num2str(single(0.1))", n2s(single(1, 1, 0.1), nil)},
	{"num2str(1+0.5i)", n2s(value.Complex(1, 0.5), nil)},
	{"num2str([1.5+2i 3-4.25i])", n2s(crow(complex(1.5, 2), complex(3, -4.25)), nil)},
	{"num2str(complex(1, 0))", n2s(value.Complex(1, 0), nil)},
	{"num2str(-1-1i)", n2s(value.Complex(-1, -1), nil)},
	{"num2str(3, 5)", n2s(num(3), num(5))},
	{"num2str(123.456, 2)", n2s(num(123.456), num(2))},
	{"num2str([pi; 100*pi], 4)", n2s(col(math.Pi, 100*math.Pi), num(4))},
	{"num2str([1 2 3], 3)", n2s(row(1, 2, 3), num(3))},
	{"num2str(-pi, 3)", n2s(num(-math.Pi), num(3))},
	{"num2str(pi, '%d')", n2s(num(math.Pi), str("%d"))},
	{"num2str([1 2 3], '%5.1f')", n2s(row(1, 2, 3), str("%5.1f"))},
	{"num2str([1 2; 3 4], '%d')", n2s(mat(2, 2, 1, 2, 3, 4), str("%d"))},
	{"num2str(1e10, '%g')", n2s(num(1e10), str("%g"))},
	// mat2str
	{"mat2str(single([1.5 2.5]))", m2s(single(1, 2, 1.5, 2.5), 0)},
	{"mat2str(int8(-5))", m2s(typed[int8](1, 1, -5), 0)},
	{"mat2str([1.5 NaN; Inf -Inf])", m2s(mat(2, 2, 1.5, nan, inf, -inf), 0)},
	{"mat2str(0.1+0.2)", m2s(num(0.1+0.2), 0)},
	{"mat2str(pi, 20)", m2s(num(math.Pi), 20)},
	{"mat2str([1+2i 3.5-4.25i; 5 6])", m2s(cmat(2, 2, 1+2i, complex(3.5, -4.25), 5, 6), 0)},
	{"mat2str(1e15)", m2s(num(1e15), 0)},
	{"mat2str(1e16)", m2s(num(1e16), 0)},
	{"mat2str(123456789.123456789)", m2s(num(123456789.123456789), 0)},
	{"mat2str(-0)", m2s(num(negZero()), 0)},
	{"mat2str(zeros(2,0))", m2s(value.Zeros(value.Double, 2, 0), 0)},
	{"mat2str(true(0,0))", m2s(value.Zeros(value.Logical, 0, 0), 0)},
	{"mat2str([0.1 1e-10])", m2s(row(0.1, 1e-10), 0)},
	{"mat2str(100000.5)", m2s(num(100000.5), 0)},
	{"mat2str(uint8([1 2; 3 4]))", m2s(typed[uint8](2, 2, 1, 3, 2, 4), 0)},
	{"mat2str(1:5)", m2s(vrange(1, 1, 5), 0)},
	{"mat2str([1 2 3]')", m2s(col(1, 2, 3), 0)},
	{"mat2str(1i)", m2s(value.Complex(0, 1), 0)},
	// int2str
	{"int2str(2.5)", i2s(2.5)},
	{"int2str(-2.5)", i2s(-2.5)},
	{"int2str(3.49)", i2s(3.49)},
	{"int2str(-0.4)", i2s(-0.4)},
	{"int2str(1e10)", i2s(1e10)},
	{"int2str(123456789.6)", i2s(123456789.6)},
	{"int2str(NaN)", i2s(nan)},
	{"int2str(Inf)", i2s(inf)},
	{"int2str(-Inf)", i2s(-inf)},
	// sprintf: data running out, empty arguments, odd conversions
	{`sprintf('%d,%d;', 1, 2, 3)`, spf(`%d,%d;`, num(1), num(2), num(3))},
	{`sprintf('%s|%s|', 'a')`, spf(`%s|%s|`, str("a"))},
	{`sprintf('%d|%s|%d|', 1, 'ab')`, spf(`%d|%s|%d|`, num(1), str("ab"))},
	{`sprintf('<%d>', [])`, spf(`<%d>`, value.Empty())},
	{`sprintf('<%s>', '')`, spf(`<%s>`, str(""))},
	{`sprintf('<%s>', [], [])`, spf(`<%s>`, value.Empty(), value.Empty())},
	{`sprintf('<%d>', [], 5)`, spf(`<%d>`, value.Empty(), num(5))},
	{`sprintf('<%d>', 5, [])`, spf(`<%d>`, num(5), value.Empty())},
	{`sprintf('<%s>', '', '')`, spf(`<%s>`, str(""), str(""))},
	{`sprintf('<%s,%d>', '', 5, 'x', 6)`, spf(`<%s,%d>`, str(""), num(5), str("x"), num(6))},
	{`sprintf('<%5s>', '', 'ab')`, spf(`<%5s>`, str(""), str("ab"))},
	{`sprintf('<%-5s>', '', 'ab')`, spf(`<%-5s>`, str(""), str("ab"))},
	{`sprintf('<%f>', 1, '', 2)`, spf(`<%f>`, num(1), str(""), num(2))},
	{`sprintf('<%s>', zeros(1,0), 'a')`, spf(`<%s>`, value.Zeros(value.Double, 1, 0), str("a"))},
	{`sprintf('%d', 123456789012)`, spf(`%d`, num(123456789012))},
	{`sprintf('%d', 1e15)`, spf(`%d`, num(1e15))},
	{`sprintf('%d', -0.5)`, spf(`%d`, num(-0.5))},
	{`sprintf('%i', 2.5)`, spf(`%i`, num(2.5))},
	{`sprintf('%x', 255)`, spf(`%x`, num(255))},
	{`sprintf('%x', 2.5)`, spf(`%x`, num(2.5))},
	{`sprintf('%5.2d|', 7)`, spf(`%5.2d|`, num(7))},
	{`sprintf('%g', 1e5)`, spf(`%g`, num(1e5))},
	{`sprintf('%g', 123456)`, spf(`%g`, num(123456))},
	{`sprintf('%g', 1234567)`, spf(`%g`, num(1234567))},
	{`sprintf('%g', 0.0001234)`, spf(`%g`, num(0.0001234))},
	{`sprintf('%g %g', NaN, -Inf)`, spf(`%g %g`, num(nan), num(-inf))},
	{`sprintf('%d %d', NaN, Inf)`, spf(`%d %d`, num(nan), num(inf))},
	{`sprintf('%5.1f|%-8.3e|', pi, pi)`, spf(`%5.1f|%-8.3e|`, num(math.Pi), num(math.Pi))},
	{`sprintf('%s', 'abc', 100)`, spf(`%s`, str("abc"), num(100))},
	{`sprintf('%s', 3.5)`, spf(`%s`, num(3.5))},
	{`sprintf('%c%c%c', 72, 105, 33)`, spf(`%c%c%c`, num(72), num(105), num(33))},
	{`sprintf('%d', true)`, spf(`%d`, value.Bool(true))},
	{`sprintf('%d ', int8([1 -2 3]))`, spf(`%d `, typed[int8](1, 3, 1, -2, 3))},
	{`sprintf('%d%%', 50)`, spf(`%d%%`, num(50))},
	{`sprintf('%.3s|', 'abcdef')`, spf(`%.3s|`, str("abcdef"))},
	{`sprintf('%*d|', 5, 42)`, spf(`%*d|`, num(5), num(42))},
	{`sprintf('%d %s;', 1, 'a', 2, 'b')`, spf(`%d %s;`, num(1), str("a"), num(2), str("b"))},
	{`sprintf('%d', [1 2; 3 4])`, spf(`%d`, mat(2, 2, 1, 2, 3, 4))},
	{`sprintf('%d+%di ', 1+2i)`, spf(`%d+%di `, value.Complex(1, 2))},
}

func TestProbes(t *testing.T) {
	for i, c := range displayProbes {
		id := "X" + itoa3(i+1)
		o := Options{Long: c.long}
		var got string
		if strings.HasPrefix(c.src, "disp(") {
			got = DispString(c.v, o)
		} else {
			got = String("x", c.v, o)
		}
		if got != "" && !strings.HasSuffix(got, "\n") {
			t.Errorf("%s: %s: output %q does not end with a newline", id, c.src, got)
		}
		code := c.src
		if c.long {
			code = "format long\n" + code + "\nformat short"
		}
		addProbe(id, code, got)
	}
	for i, c := range stringProbes {
		id := "Y" + itoa3(i+1)
		got, err := c.got()
		// Brackets make leading and trailing blanks visible and keep
		// multi-row results on separate lines.
		code := "s = " + c.src + "; for k = 1:max(rows(s), 1), printf('[%s]\\n', s(k:min(k, rows(s)),:)); end"
		if err != nil {
			// The oracle script prints a caught error this way.
			addProbe(id, code, "ERROR: "+err.Error()+"\n")
			continue
		}
		addProbe(id, code, "["+strings.ReplaceAll(got, "\n", "]\n[")+"]\n")
	}
	ranTables["X"] = true
}
