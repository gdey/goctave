package display

import (
	"math"
	"testing"

	"github.com/gdey/goctave/value"
)

type fcase struct {
	src  string // Octave expression
	fmt  string // the template exactly as it appears between the quotes
	args []value.Value
	want string
	err  string // when set, the exact error message expected instead
	unv  bool   // UNVERIFIED against a real Octave
}

func a(vs ...value.Value) []value.Value { return vs }

var sprintfCases = []fcase{
	{src: `sprintf('%d', 5)`, fmt: `%d`, args: a(num(5)), want: "5"},
	{src: `sprintf('%i', 42)`, fmt: `%i`, args: a(num(42)), want: "42"},
	{src: `sprintf('%d,', [1 2 3])`, fmt: `%d,`, args: a(row(1, 2, 3)), want: "1,2,3,"},
	{src: `sprintf('%d and %d', 1)`, fmt: `%d and %d`, args: a(num(1)), want: "1 and "},
	{src: `sprintf('hello')`, fmt: `hello`, want: "hello"},
	{src: `sprintf('%d')`, fmt: `%d`, want: ""},
	{src: `sprintf('%d\n')`, fmt: `%d\n`, want: ""},
	{src: `sprintf('a%db%sc')`, fmt: `a%db%sc`, want: "a"},
	{src: `sprintf('%f', pi)`, fmt: `%f`, args: a(num(math.Pi)), want: "3.141593"},
	{src: `sprintf('%.2f', pi)`, fmt: `%.2f`, args: a(num(math.Pi)), want: "3.14"},
	{src: `sprintf('%10.4f|', pi)`, fmt: `%10.4f|`, args: a(num(math.Pi)), want: "    3.1416|"},
	{src: `sprintf('%-10.4f|', pi)`, fmt: `%-10.4f|`, args: a(num(math.Pi)), want: "3.1416    |"},
	{src: `sprintf('%08.3f', pi)`, fmt: `%08.3f`, args: a(num(math.Pi)), want: "0003.142"},
	{src: `sprintf('%e', 12345.678)`, fmt: `%e`, args: a(num(12345.678)), want: "1.234568e+04"},
	{src: `sprintf('%E', 0.000123)`, fmt: `%E`, args: a(num(0.000123)), want: "1.230000E-04"},
	{src: `sprintf('%+.2e', 12345)`, fmt: `%+.2e`, args: a(num(12345)), want: "+1.23e+04"},
	{src: `sprintf('%e', 0)`, fmt: `%e`, args: a(num(0)), want: "0.000000e+00"},
	{src: `sprintf('%g', 0.0001)`, fmt: `%g`, args: a(num(0.0001)), want: "0.0001"},
	{src: `sprintf('%g', 0.00001)`, fmt: `%g`, args: a(num(0.00001)), want: "1e-05"},
	{src: `sprintf('%g', 100000)`, fmt: `%g`, args: a(num(100000)), want: "100000"},
	{src: `sprintf('%g', 1e6)`, fmt: `%g`, args: a(num(1e6)), want: "1e+06"},
	{src: `sprintf('%g', pi)`, fmt: `%g`, args: a(num(math.Pi)), want: "3.14159"},
	{src: `sprintf('%g', 1.5)`, fmt: `%g`, args: a(num(1.5)), want: "1.5"},
	{src: `sprintf('%g', 0)`, fmt: `%g`, args: a(num(0)), want: "0"},
	{src: `sprintf('%g', 123456789)`, fmt: `%g`, args: a(num(123456789)), want: "1.23457e+08"},
	{src: `sprintf('%G', 1e-10)`, fmt: `%G`, args: a(num(1e-10)), want: "1E-10"},
	{src: `sprintf('%.10g', pi)`, fmt: `%.10g`, args: a(num(math.Pi)), want: "3.141592654"},
	{src: `sprintf('%.3g', 1234.5)`, fmt: `%.3g`, args: a(num(1234.5)), want: "1.23e+03"},
	{src: `sprintf('%#.3g', 1)`, fmt: `%#.3g`, args: a(num(1)), want: "1.00"},
	{src: `sprintf('%f', 1e10)`, fmt: `%f`, args: a(num(1e10)), want: "10000000000.000000"},
	{src: `sprintf('%.0f', 2.5)`, fmt: `%.0f`, args: a(num(2.5)), want: "2"},
	{src: `sprintf('%.0f', 3.5)`, fmt: `%.0f`, args: a(num(3.5)), want: "4"},
	{src: `sprintf('%5d|', 42)`, fmt: `%5d|`, args: a(num(42)), want: "   42|"},
	{src: `sprintf('%-5d|', 42)`, fmt: `%-5d|`, args: a(num(42)), want: "42   |"},
	{src: `sprintf('%05d', 42)`, fmt: `%05d`, args: a(num(42)), want: "00042"},
	{src: `sprintf('%+d', 5)`, fmt: `%+d`, args: a(num(5)), want: "+5"},
	{src: `sprintf('%+d', -5)`, fmt: `%+d`, args: a(num(-5)), want: "-5"},
	{src: `sprintf('% d', 5)`, fmt: `% d`, args: a(num(5)), want: " 5"},
	{src: `sprintf('%.3d', 5)`, fmt: `%.3d`, args: a(num(5)), want: "005"},
	{src: `sprintf('%d', 0)`, fmt: `%d`, args: a(num(0)), want: "0"},
	{src: `sprintf('%d', -17)`, fmt: `%d`, args: a(num(-17)), want: "-17"},
	{src: `sprintf('%x', 255)`, fmt: `%x`, args: a(num(255)), want: "ff"},
	{src: `sprintf('%X', 255)`, fmt: `%X`, args: a(num(255)), want: "FF"},
	{src: `sprintf('%o', 8)`, fmt: `%o`, args: a(num(8)), want: "10"},
	{src: `sprintf('%#x', 255)`, fmt: `%#x`, args: a(num(255)), want: "0xff"},
	{src: `sprintf('%#o', 8)`, fmt: `%#o`, args: a(num(8)), want: "010"},
	{src: `sprintf('%u', 42)`, fmt: `%u`, args: a(num(42)), want: "42"},
	{src: `sprintf('%ld', 5)`, fmt: `%ld`, args: a(num(5)), want: "5"},
	{src: `sprintf('%lu', 7)`, fmt: `%lu`, args: a(num(7)), want: "7"},
	{src: `sprintf('%hd', 3)`, fmt: `%hd`, args: a(num(3)), want: "3"},
	{src: `sprintf('%lf', 1.5)`, fmt: `%lf`, args: a(num(1.5)), err: "sprintf: invalid format specified"},
	{src: `sprintf('%c', 65)`, fmt: `%c`, args: a(num(65)), want: "A"},
	{src: `sprintf('%c%c%c', 'abc')`, fmt: `%c%c%c`, args: a(str("abc")), want: "abc"},
	{src: `sprintf('%c', 'hello')`, fmt: `%c`, args: a(str("hello")), want: "hello"},
	{src: `sprintf('%5c|', 'a')`, fmt: `%5c|`, args: a(str("a")), want: "    a|"},
	{src: `sprintf('%s', 'hello')`, fmt: `%s`, args: a(str("hello")), want: "hello"},
	{src: `sprintf('%10s|', 'abc')`, fmt: `%10s|`, args: a(str("abc")), want: "       abc|"},
	{src: `sprintf('%-10s|', 'abc')`, fmt: `%-10s|`, args: a(str("abc")), want: "abc       |"},
	{src: `sprintf('%.2s', 'hello')`, fmt: `%.2s`, args: a(str("hello")), want: "he"},
	{src: `sprintf('%s', 65)`, fmt: `%s`, args: a(num(65)), want: "A"},
	{src: `sprintf('%s', [72 105])`, fmt: `%s`, args: a(row(72, 105)), want: "Hi"},
	{src: `sprintf('%s', pi)`, fmt: `%s`, args: a(num(math.Pi)), want: ""},
	{src: `sprintf('%s', 1.5)`, fmt: `%s`, args: a(num(1.5)), want: ""},
	{src: `sprintf('%s|', 'abc', 'de')`, fmt: `%s|`, args: a(str("abc"), str("de")), want: "abc|de|"},
	{src: `sprintf('%s', 'abc', 'def')`, fmt: `%s`, args: a(str("abc"), str("def")), want: "abcdef"},
	{src: `sprintf('%s', '50%')`, fmt: `%s`, args: a(str("50%")), want: "50%"},
	{src: `sprintf('%s %d', 'abc', 5)`, fmt: `%s %d`, args: a(str("abc"), num(5)), want: "abc 5"},
	{src: `sprintf('%d %s', 1, 'abc')`, fmt: `%d %s`, args: a(num(1), str("abc")), want: "1 abc"},
	{src: `sprintf('%s-%s', 'ab', 65)`, fmt: `%s-%s`, args: a(str("ab"), num(65)), want: "ab-A"},
	{src: `sprintf('%d', 'a')`, fmt: `%d`, args: a(str("a")), want: "97"},
	{src: `sprintf('%d ', 'abc')`, fmt: `%d `, args: a(str("abc")), want: "97 98 99 "},
	{src: `sprintf('%d', 1.5)`, fmt: `%d`, args: a(num(1.5)), want: "1.5"},
	{src: `sprintf('%d', pi)`, fmt: `%d`, args: a(num(math.Pi)), want: "3.14159"},
	{src: `sprintf('%i', 0.1)`, fmt: `%i`, args: a(num(0.1)), want: "0.1"},
	{src: `sprintf('%d', -2.5)`, fmt: `%d`, args: a(num(-2.5)), want: "-2.5"},
	{src: `sprintf('%d', 1e10)`, fmt: `%d`, args: a(num(1e10)), want: "10000000000"},
	{src: `sprintf('%d', 2^53)`, fmt: `%d`, args: a(num(9007199254740992)), want: "9007199254740992"},
	{src: `sprintf('%d', Inf)`, fmt: `%d`, args: a(num(inf)), want: "Inf"},
	{src: `sprintf('%d', -Inf)`, fmt: `%d`, args: a(num(-inf)), want: "-Inf"},
	{src: `sprintf('%d', NaN)`, fmt: `%d`, args: a(num(nan)), want: "NaN"},
	{src: `sprintf('%f', NaN)`, fmt: `%f`, args: a(num(nan)), want: "NaN"},
	{src: `sprintf('%f', Inf)`, fmt: `%f`, args: a(num(inf)), want: "Inf"},
	{src: `sprintf('%f', -Inf)`, fmt: `%f`, args: a(num(-inf)), want: "-Inf"},
	{src: `sprintf('%g', NaN)`, fmt: `%g`, args: a(num(nan)), want: "NaN"},
	{src: `sprintf('%e', Inf)`, fmt: `%e`, args: a(num(inf)), want: "Inf"},
	{src: `sprintf('%5d|', NaN)`, fmt: `%5d|`, args: a(num(nan)), want: "  NaN|"},
	{src: `sprintf('%-5d|', Inf)`, fmt: `%-5d|`, args: a(num(inf)), want: "Inf  |"},
	{src: `sprintf('%5.1f|', Inf)`, fmt: `%5.1f|`, args: a(num(inf)), want: "  Inf|"},
	{src: `sprintf('%x', NaN)`, fmt: `%x`, args: a(num(nan)), want: "NaN"},
	{src: `sprintf('%d %s\n', 1, 'abc', 2, 'de')`, fmt: `%d %s\n`, args: a(num(1), str("abc"), num(2), str("de")), want: "1 abc\n2 de\n"},
	{src: `sprintf('%s=%d;', 'a', 1, 'bc', 2)`, fmt: `%s=%d;`, args: a(str("a"), num(1), str("bc"), num(2)), want: "a=1;bc=2;"},
	{src: `sprintf('%d,%d;', [1 2;3 4])`, fmt: `%d,%d;`, args: a(mat(2, 2, 1, 2, 3, 4)), want: "1,3;2,4;"},
	{src: `sprintf('%5.2f %5.2f\n', [1.5 2.5; 3.5 4.5])`, fmt: `%5.2f %5.2f\n`, args: a(mat(2, 2, 1.5, 2.5, 3.5, 4.5)), want: " 1.50  3.50\n 2.50  4.50\n"},
	{src: `sprintf('%d: %s\n', 1, 'one')`, fmt: `%d: %s\n`, args: a(num(1), str("one")), want: "1: one\n"},
	{src: `sprintf('%d-%d ', 1, 2, 3, 4)`, fmt: `%d-%d `, args: a(num(1), num(2), num(3), num(4)), want: "1-2 3-4 "},
	{src: `sprintf('%d', [])`, fmt: `%d`, args: a(value.Empty()), want: ""},
	{src: `sprintf('a%db', [])`, fmt: `a%db`, args: a(value.Empty()), want: "ab"},
	{src: `sprintf('%s', '')`, fmt: `%s`, args: a(str("")), want: ""},
	{src: `sprintf('[%s]', '')`, fmt: `[%s]`, args: a(str("")), want: "[]"},
	{src: `sprintf('%d', true)`, fmt: `%d`, args: a(value.Bool(true)), want: "1"},
	{src: `sprintf('%d %d', [true false])`, fmt: `%d %d`, args: a(typed[bool](1, 2, true, false)), want: "1 0"},
	{src: `sprintf('%d', int8(5))`, fmt: `%d`, args: a(typed[int8](1, 1, 5)), want: "5"},
	{src: `sprintf('%d', uint8(200))`, fmt: `%d`, args: a(typed[uint8](1, 1, 200)), want: "200"},
	{src: `sprintf('%f', single(1.5))`, fmt: `%f`, args: a(typed[float32](1, 1, 1.5)), want: "1.500000"},
	{src: `sprintf('%f %f', 1+2i)`, fmt: `%f %f`, args: a(value.Complex(1, 2)), want: "1.000000 "},
	{src: `sprintf('%d,', [1+2i 3-4i])`, fmt: `%d,`, args: a(crow(1+2i, 3-4i)), err: "octave_base_value::int64_scalar_value(): wrong type argument 'complex scalar'"},
	{src: `sprintf('%*d', 5, 42)`, fmt: `%*d`, args: a(num(5), num(42)), want: "   42"},
	{src: `sprintf('%-*d|', 5, 42)`, fmt: `%-*d|`, args: a(num(5), num(42)), want: "42   |"},
	{src: `sprintf('%.*f', 2, pi)`, fmt: `%.*f`, args: a(num(2), num(math.Pi)), want: "3.14"},
	{src: `sprintf('%*.*f', 8, 3, pi)`, fmt: `%*.*f`, args: a(num(8), num(3), num(math.Pi)), want: "   3.142"},
	{src: `sprintf('%%')`, fmt: `%%`, want: "%"},
	{src: `sprintf('100%%')`, fmt: `100%%`, want: "100%"},
	{src: `sprintf('%d%%', 50)`, fmt: `%d%%`, args: a(num(50)), want: "50%"},
	{src: `sprintf('a\tb')`, fmt: `a\tb`, want: "a\tb"},
	{src: `sprintf('a\\b')`, fmt: `a\\b`, want: `a\b`},
	{src: `sprintf('a\nb')`, fmt: `a\nb`, want: "a\nb"},
	{src: `sprintf('\x41\x42')`, fmt: `\x41\x42`, want: "AB"},
	{src: `sprintf('\101')`, fmt: `\101`, want: "A"},
	{src: `sprintf('\"q\"')`, fmt: `\"q\"`, want: `"q"`},
	{src: `sprintf('x\ry')`, fmt: `x\ry`, want: "x\ry"},
	{src: `sprintf('%d\t%d\n', 1, 2)`, fmt: `%d\t%d\n`, args: a(num(1), num(2)), want: "1\t2\n"},
	{fmt: `\a\b\f\v`, want: "\a\b\f\v"},
	// Output stops right before the first conversion that has no data
	// left, so the trailing newline is dropped.
	{src: `sprintf('%d %d\n', 1, 2, 3)`, fmt: `%d %d\n`, args: a(num(1), num(2), num(3)), want: "1 2\n3 "},
	// An empty argument uses up one conversion and prints as "".
	{src: `sprintf('%d\n', [])`, fmt: `%d\n`, args: a(value.Empty()), want: "\n"},
	// An empty string among other arguments uses up one conversion
	// (conformance goldens strings/strsplit_strjoin and
	// control/error_struct, Octave 11.3: "[a][][b]").
	{src: `sprintf('%d[%s]', 1, '')`, fmt: `%d[%s]`, args: a(num(1), str("")), want: "1[]"},
	{src: `sprintf('[%s]', 'a', '', 'b')`, fmt: `[%s]`, args: a(str("a"), str(""), str("b")), want: "[a][][b]"},
	{src: `sprintf('[%s]', '', 'a', '')`, fmt: `[%s]`, args: a(str(""), str("a"), str("")), want: "[][a][]"},
	// An empty numeric argument does the same; the empty value is padded
	// to the field width and also satisfies %d.
	{src: `sprintf('[%d]', 1, [], 2)`, fmt: `[%d]`, args: a(num(1), value.Empty(), num(2)), want: "[1][][2]"},
	{src: `sprintf('[%s]', 'a', [], 'b')`, fmt: `[%s]`, args: a(str("a"), value.Empty(), str("b")), want: "[a][][b]"},
	{src: `sprintf('[%3s]', 'a', '', 'b')`, fmt: `[%3s]`, args: a(str("a"), str(""), str("b")), want: "[  a][   ][  b]"},
	{src: `sprintf('[%d]', 1, '', 2)`, fmt: `[%d]`, args: a(num(1), str(""), num(2)), want: "[1][][2]"},
	{src: `sprintf('%s|%s|', '')`, fmt: `%s|%s|`, args: a(str("")), want: "|"},
	{src: `sprintf('%s=%d;', '', 1, 'b', 2)`, fmt: `%s=%d;`, args: a(str(""), num(1), str("b"), num(2)), want: "=1;b=2;"},
	{src: `sprintf('%s|%s|', 'a', '', 'b')`, fmt: `%s|%s|`, args: a(str("a"), str(""), str("b")), want: "a||b|"},
	// A template without conversions is printed once even when arguments
	// are given.
	{src: `sprintf('abc', 1, 2)`, fmt: `abc`, args: a(num(1), num(2)), want: "abc"},
	// Integer conversions of values that are not integers switch to %g.
	{src: `sprintf('%d', 1e20)`, fmt: `%d`, args: a(num(1e20)), want: "1e+20"},
	{src: `sprintf('%d', 1e10+0.5)`, fmt: `%d`, args: a(num(1e10 + 0.5)), want: "1e+10"},
	{src: `sprintf('%d', 1e-5)`, fmt: `%d`, args: a(num(1e-5)), want: "1e-05"},
	{src: `sprintf('%d', 1.23456789)`, fmt: `%d`, args: a(num(1.23456789)), want: "1.23457"},
	{src: `sprintf('%x', 1.5)`, fmt: `%x`, args: a(num(1.5)), want: "1.5"},
	{src: `sprintf('%x', -1)`, fmt: `%x`, args: a(num(-1)), want: "-1"},
	{src: `sprintf('%u', -1)`, fmt: `%u`, args: a(num(-1)), want: "-1"},
	{src: `sprintf('%5d|', 1.5)`, fmt: `%5d|`, args: a(num(1.5)), want: "  1.5|"},
	{src: `sprintf('%c', 1.5)`, fmt: `%c`, args: a(num(1.5)), want: "1.5"},
	{src: `sprintf('%s', -1)`, fmt: `%s`, args: a(num(-1)), want: ""},
	{src: `sprintf('%5s|', 65)`, fmt: `%5s|`, args: a(num(65)), want: "    A|"},
	// %s takes all that is left of a string.
	{src: `sprintf('%d%s', 'abc')`, fmt: `%d%s`, args: a(str("abc")), want: "97bc"},
	{src: `sprintf('%+d', Inf)`, fmt: `%+d`, args: a(num(inf)), want: "+Inf"},
	{src: `sprintf('%05d', NaN)`, fmt: `%05d`, args: a(num(nan)), want: "00NaN"},
}

func TestSprintf(t *testing.T) {
	for i, c := range sprintfCases {
		id := "F" + itoa3(i+1)
		got, err := Sprintf(c.fmt, c.args)
		code := "printf('[%s]\\n', " + c.src + ");"
		if c.err != "" {
			if err == nil || err.Error() != c.err {
				t.Errorf("%s: %s\n got error: %v\nwant error: %s", id, c.src, err, c.err)
			}
			addOracle(id, code, "ERROR: "+c.err+"\n", c.unv)
			continue
		}
		if err != nil {
			t.Errorf("%s: %s: unexpected error %v", id, c.src, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: %s\n got: %q\nwant: %q", id, c.src, got, c.want)
		}
		if c.src != "" {
			addOracle(id, code, "["+c.want+"]\n", c.unv)
		}
	}
	ranTables["F"] = true
}

func TestSprintfErrors(t *testing.T) {
	bad := []struct {
		tmpl string
		arg  value.Value
		want string
	}{
		{"%d", cell(num(1)), "sprintf: wrong type argument 'cell'"},
		{"%d", strct("a", num(1)), "sprintf: wrong type argument 'scalar struct'"},
		{"%s", value.NewFuncHandle("sin", nil), "octave_base_value::array_value(): wrong type argument 'function handle'"},
		{"%d", value.Complex(3, 4), "octave_base_value::int64_scalar_value(): wrong type argument 'complex scalar'"},
	}
	for _, c := range bad {
		_, err := Sprintf(c.tmpl, a(c.arg))
		if err == nil || err.Error() != c.want {
			t.Errorf("Sprintf(%q) with %s: got error %v, want %q", c.tmpl, c.arg.Class(), err, c.want)
		}
	}
	// A function handle under any other conversion prints nothing.
	if got, err := Sprintf("%d", a(value.NewFuncHandle("sin", nil))); err != nil || got != "" {
		t.Errorf("Sprintf(%%d, @sin) = %q, %v", got, err)
	}
	// Templates Octave rejects (they must not panic either).
	for _, f := range []string{"%", "%5", "%.", "%-", "%q", "%*", "abc%", "%a", "%lf", "%3$d", "%z"} {
		if _, err := Sprintf(f, a(num(1), num(2))); err == nil || err.Error() != "sprintf: invalid format specified" {
			t.Errorf("Sprintf(%q): got error %v, want invalid format", f, err)
		}
	}
	for _, f := range []string{`\`, `\x`, `\8`, "%999999999999d", "%.999999999999f", "%5%|"} {
		if _, err := Sprintf(f, a(num(1), num(2))); err != nil {
			t.Errorf("Sprintf(%q): unexpected error %v", f, err)
		}
	}
	// The caller's name starts the messages, and bad escapes are reported.
	if _, _, err := Format("printf", "%z", nil); err == nil || err.Error() != "printf: invalid format specified" {
		t.Errorf("Format(printf, %%z): %v", err)
	}
	// A double-quoted template has been through the parser's escape pass
	// already and gets no second one.
	if got, err := FormatRaw("sprintf", `a\nb%d`, a(num(1))); err != nil || got != `a\nb1` {
		t.Errorf("FormatRaw = %q, %v", got, err)
	}
	got, warns, err := Format("printf", `a\qb\x`, nil)
	wantW := []string{`unrecognized escape sequence '\q' -- converting to 'q'`, `malformed hex escape sequence '\x' -- converting to '\0'`}
	if err != nil || got != "aqb\x00" || len(warns) != 2 || warns[0] != wantW[0] || warns[1] != wantW[1] {
		t.Errorf("Format escapes: %q %q %v", got, warns, err)
	}
}

func TestUnescape(t *testing.T) {
	cases := []struct{ in, want string }{
		{`plain`, "plain"},
		{`a\nb`, "a\nb"},
		{`\t|\\|\'|\"`, "\t|\\|'|\""},
		{`\0`, "\x00"},
		{`\1234`, "S4"},
		{`\x4`, "\x04"},
		{`\x414`, "A4"},
		{`\q`, `q`},
		{`end\`, `end\`},
	}
	for _, c := range cases {
		if got := Unescape(c.in); got != c.want {
			t.Errorf("Unescape(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFormatHelpers(t *testing.T) {
	g := []struct {
		x    float64
		prec int
		want string
	}{
		{math.Pi, 0, "3.14159"}, {math.Pi, 10, "3.141592654"}, {1e10, 6, "1e+10"}, {100000, 6, "100000"},
		{0.0001, 6, "0.0001"}, {1e-5, 6, "1e-05"}, {inf, 6, "Inf"}, {-inf, 6, "-Inf"}, {nan, 6, "NaN"},
		{0.1 + 0.2, 15, "0.3"}, {1.0 / 3, 15, "0.333333333333333"},
	}
	for _, c := range g {
		if got := FormatG(c.x, c.prec); got != c.want {
			t.Errorf("FormatG(%v, %d) = %q, want %q", c.x, c.prec, got, c.want)
		}
	}
	i := []struct {
		x    float64
		want string
	}{
		{2.5, "3"}, {-2.5, "-3"}, {2.4, "2"}, {-0.4, "-0"}, {0, "0"}, {1e10, "10000000000"}, {inf, "Inf"}, {-inf, "-Inf"}, {nan, "NaN"},
	}
	for _, c := range i {
		if got := Int2Str(c.x); got != c.want {
			t.Errorf("Int2Str(%v) = %q, want %q", c.x, got, c.want)
		}
	}
	s := []struct {
		x    float64
		long bool
		want string
	}{
		{5, false, "5"}, {math.Pi, false, "3.1416"}, {math.Pi, true, "3.141592653589793"}, {-0.5, false, "-0.5000"},
		{1e-5, false, "1.0000e-05"}, {nan, false, "NaN"}, {-inf, true, "-Inf"},
	}
	for _, c := range s {
		if got := ScalarString(c.x, c.long); got != c.want {
			t.Errorf("ScalarString(%v, %v) = %q, want %q", c.x, c.long, got, c.want)
		}
	}
	if got := ComplexScalarString(complex(3, -4), false); got != " 3 - 4i" {
		t.Errorf("ComplexScalarString = %q", got)
	}
}
