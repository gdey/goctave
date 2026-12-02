package display

import (
	"math"
	"testing"

	"github.com/gdey/goctave/value"
)

func exampleStruct() *value.Struct {
	return strct("a", num(1), "b", str("hello"), "m", mat(2, 2, 1, 2, 3, 4))
}

var containerCases = []dcase{
	// cells
	{src: "x = {1, 'a'}", v: cell(num(1), str("a")), want: "x =\n{\n  [1,1] = 1\n  [1,2] = a\n}\n\n"},
	{src: "x = {1, [1 2 3]; 'abc', 2.5}", v: value.CellFrom([]int{2, 2}, []value.Value{num(1), str("abc"), row(1, 2, 3), num(2.5)}), want: `x =
{
  [1,1] = 1
  [2,1] = abc
  [1,2] =

     1   2   3

  [2,2] = 2.5000
}

`},
	{src: "x = {}", v: value.NewCell(0, 0), want: "x = {}(0x0)\n"},
	{src: "x = cell(1,0)", v: value.NewCell(1, 0), want: "x = {}(1x0)\n"},
	{src: "x = cell(0,3)", v: value.NewCell(0, 3), want: "x = {}(0x3)\n"},
	{src: "x = {{1}}", v: cell(cell(num(1))), want: `x =
{
  [1,1] =
  {
    [1,1] = 1
  }

}

`},
	{src: "x = {[]}", v: cell(value.Empty()), want: "x =\n{\n  [1,1] = [](0x0)\n}\n\n"},
	{src: "x = cell(2,2)", v: value.NewCell(2, 2), want: "x =\n{\n  [1,1] = [](0x0)\n  [2,1] = [](0x0)\n  [1,2] = [](0x0)\n  [2,2] = [](0x0)\n}\n\n"},
	{src: "x = {1+2i, true, pi}", v: cell(value.Complex(1, 2), value.Bool(true), num(math.Pi)), want: "x =\n{\n  [1,1] =  1 + 2i\n  [1,2] = 1\n  [1,3] = 3.1416\n}\n\n"},
	{src: "x = {int8([1 2])}", v: cell(typed[int8](1, 2, 1, 2)), want: "x =\n{\n  [1,1] =\n\n    1  2\n\n}\n\n"},
	{src: "x = {[1;2]}", v: cell(col(1, 2)), want: "x =\n{\n  [1,1] =\n\n     1\n     2\n\n}\n\n"},
	{src: "x = {'abc'; 'de'}", v: value.CellFrom([]int{2, 1}, []value.Value{str("abc"), str("de")}), want: "x =\n{\n  [1,1] = abc\n  [2,1] = de\n}\n\n"},
	{src: "x = {{}}", v: cell(value.NewCell(0, 0)), want: "x =\n{\n  [1,1] = {}(0x0)\n}\n\n"},
	{src: "x = {zeros(0,3)}", v: cell(value.Zeros(value.Double, 0, 3)), want: "x =\n{\n  [1,1] = [](0x3)\n}\n\n"},
	{src: "x = {1.5, 'x', [1.5 2.5]}", v: cell(num(1.5), str("x"), row(1.5, 2.5)), want: `x =
{
  [1,1] = 1.5000
  [1,2] = x
  [1,3] =

     1.5000   2.5000

}

`},
	{src: "x = {1, {2, {3}}}", v: cell(num(1), cell(num(2), cell(num(3)))), want: `x =
{
  [1,1] = 1
  [1,2] =
  {
    [1,1] = 2
    [1,2] =
    {
      [1,1] = 3
    }

  }

}

`},
	{src: "x = {@sin}", v: cell(value.NewFuncHandle("sin", nil)), want: "x =\n{\n  [1,1] = @sin\n}\n\n"},
	// An empty string in a cell prints "[1,1] = " with nothing after it.
	{src: "x = {''}", v: cell(str("")), want: "x =\n{\n  [1,1] = \n}\n\n"},
	// An anonymous function in a cell is printed unindented.
	{src: "x = {@(x) x + 1}", v: cell(value.NewAnonFunc("@(x) x + 1", nil)), want: "x =\n{\n  [1,1] =\n\n@(x) x + 1\n\n}\n\n"},
	// The rows of a char matrix in a cell are not indented.
	{src: "x = {['ab';'cd']}", v: cell(value.CharMatrix([]string{"ab", "cd"})), want: "x =\n{\n  [1,1] =\n\nab\ncd\n\n}\n\n"},
	// N-d cells print only a summary.
	{src: "x = cell(1,1,2)", v: value.NewCell(1, 1, 2), want: "x = {1x1x2 Cell Array}\n"},
	// A struct inside a cell.
	{src: "x = {struct('a', 1)}", v: cell(strct("a", num(1))), want: `x =
{
  [1,1] =

    scalar structure containing the fields:

      a = 1

}

`},

	// structs
	{src: "x = struct('a', 1, 'b', 'hello', 'm', [1 2; 3 4])", v: exampleStruct(), want: `x =

  scalar structure containing the fields:

    a = 1
    b = hello
    m =

       1   2
       3   4


`},
	{src: "x = struct('a', 1)", v: strct("a", num(1)), want: "x =\n\n  scalar structure containing the fields:\n\n    a = 1\n\n"},
	{src: "x = struct('a', 1, 't', struct('x', 2))", v: strct("a", num(1), "t", strct("x", num(2))), want: `x =

  scalar structure containing the fields:

    a = 1
    t =

      scalar structure containing the fields:

        x = 2


`},
	{src: "x = struct('c', {{1, 'a'}})", v: strct("c", cell(num(1), str("a"))), want: `x =

  scalar structure containing the fields:

    c =
    {
      [1,1] = 1
      [1,2] = a
    }


`},
	{src: "x = struct('a', {1, 2, 3}, 'b', 'z')", v: value.NewStructArray([]int{1, 3}, "a", "b"), want: "x =\n\n  1x3 struct array containing the fields:\n\n    a\n    b\n\n"},
	{src: "x = repmat(struct('a', 1), 2, 2)", v: value.NewStructArray([]int{2, 2}, "a"), want: "x =\n\n  2x2 struct array containing the fields:\n\n    a\n\n"},
	{src: "x = struct('e', [], 'z', 1+2i, 't', true, 'f', @sin, 's', '')", v: strct("e", value.Empty(), "z", value.Complex(1, 2), "t", value.Bool(true), "f", value.NewFuncHandle("sin", nil), "s", str("")), want: `x =

  scalar structure containing the fields:

    e = [](0x0)
    z =  1 + 2i
    t = 1
    f = @sin
    s = 

`}, // an empty string field prints "s = "
	{src: "x = struct('v', [1.5; 2.5], 'k', int8([1 2 3]))", v: strct("v", col(1.5, 2.5), "k", typed[int8](1, 3, 1, 2, 3)), want: `x =

  scalar structure containing the fields:

    v =

       1.5000
       2.5000

    k =

      1  2  3


`},
	{src: "x = struct('p', pi, 'name', 'Bob', 'n', -3)", v: strct("p", num(math.Pi), "name", str("Bob"), "n", num(-3)), want: "x =\n\n  scalar structure containing the fields:\n\n    p = 3.1416\n    name = Bob\n    n = -3\n\n"},
	// A struct with no fields, empty struct arrays (which list their
	// fields like any struct array), and struct arrays or anonymous
	// functions nested in a struct.
	{src: "x = struct()", v: value.NewStruct(), want: "x =\n\n  scalar structure containing the fields:\n\n\n"},
	{src: "x = struct('a', {})", v: value.NewStructArray([]int{0, 0}, "a"), want: "x =\n\n  0x0 struct array containing the fields:\n\n    a\n\n"},
	{src: "x = struct('a', {}, 'b', {})", v: value.NewStructArray([]int{0, 0}, "a", "b"), want: "x =\n\n  0x0 struct array containing the fields:\n\n    a\n    b\n\n"},
	{src: "x = repmat(struct(), 0, 0)", v: value.NewStructArray([]int{0, 0}), want: "x =\n\n  0x0 struct array containing the fields:\n\n\n"},
	{src: "x = struct('t', struct('a', {1, 2}))", v: strct("t", value.NewStructArray([]int{1, 2}, "a")), want: `x =

  scalar structure containing the fields:

    t =

      1x2 struct array containing the fields:

        a


`},
	{src: "x = struct('f', @(x) x + 1)", v: strct("f", value.NewAnonFunc("@(x) x + 1", nil)), want: "x =\n\n  scalar structure containing the fields:\n\n    f =\n\n@(x) x + 1\n\n\n"},
	{src: "x = struct('c', {{}})", v: strct("c", value.NewCell(0, 0)), want: "x =\n\n  scalar structure containing the fields:\n\n    c = {}(0x0)\n\n"},
	{src: "x = struct('s', ['ab';'cd'])", v: strct("s", value.CharMatrix([]string{"ab", "cd"})), want: "x =\n\n  scalar structure containing the fields:\n\n    s =\n\nab\ncd\n\n\n"},
}

func TestDisplayContainers(t *testing.T) {
	runDisplayTable(t, "C", containerCases)
	ranTables["C"] = true
}

// dispCases use the same table type; src is the complete disp statement.
var dispCases = []dcase{
	{src: "disp(5)", v: num(5), want: "5\n"},
	{src: "disp(pi)", v: num(math.Pi), want: "3.1416\n"},
	{src: "disp(-0.5)", v: num(-0.5), want: "-0.5000\n"},
	{src: "disp(-7)", v: num(-7), want: "-7\n"},
	{src: "disp(0)", v: num(0), want: "0\n"},
	{src: "disp(100000)", v: num(100000), want: "100000\n"},
	{src: "disp(0.1)", v: num(0.1), want: "0.1000\n"},
	{src: "disp(1e-5)", v: num(1e-5), want: "1.0000e-05\n"},
	{src: "disp(123456.789)", v: num(123456.789), want: "1.2346e+05\n"},
	{src: "disp(NaN)", v: num(nan), want: "NaN\n"},
	{src: "disp(Inf)", v: num(inf), want: "Inf\n"},
	{src: "disp(-Inf)", v: num(-inf), want: "-Inf\n"},
	{src: "disp(pi)", v: num(math.Pi), long: true, want: "3.141592653589793\n"},
	{src: "disp(single(pi))", v: typed[float32](1, 1, float32(math.Pi)), want: "3.1416\n"},
	{src: "disp('hello')", v: str("hello"), want: "hello\n"},
	{src: "disp('a b c')", v: str("a b c"), want: "a b c\n"},
	{src: "disp('')", v: str(""), want: "\n"},
	{src: `disp("dq")`, v: value.StrDQ("dq"), want: "dq\n"},
	{src: "disp(['abc';'def'])", v: value.CharMatrix([]string{"abc", "def"}), want: "abc\ndef\n"},
	{src: "disp([1 2 3])", v: row(1, 2, 3), want: "   1   2   3\n"},
	{src: "disp([1.5 2.5])", v: row(1.5, 2.5), want: "   1.5000   2.5000\n"},
	{src: "disp([1 2;3 4])", v: mat(2, 2, 1, 2, 3, 4), want: "   1   2\n   3   4\n"},
	{src: "disp([1;2;3])", v: col(1, 2, 3), want: "   1\n   2\n   3\n"},
	{src: "disp(magic(3))", v: mat(3, 3, 8, 1, 6, 3, 5, 7, 4, 9, 2), want: "   8   1   6\n   3   5   7\n   4   9   2\n"},
	{src: "disp([0.001 1000])", v: row(0.001, 1000), want: "   1.0000e-03   1.0000e+03\n"},
	{src: "disp([NaN 1 Inf])", v: row(nan, 1, inf), want: "      NaN   1.0000      Inf\n"},
	{src: "disp([pi; exp(1)])", v: col(math.Pi, math.E), long: true, want: "   3.141592653589793\n   2.718281828459045\n"},
	{src: "disp(true)", v: value.Bool(true), want: "1\n"},
	{src: "disp([true false])", v: typed[bool](1, 2, true, false), want: "  1  0\n"},
	{src: "disp(logical(eye(2)))", v: typed[bool](2, 2, true, false, false, true), want: "  1  0\n  0  1\n"},
	{src: "disp(3+4i)", v: value.Complex(3, 4), want: " 3 + 4i\n"},
	{src: "disp(1.5+2.5i)", v: value.Complex(1.5, 2.5), want: " 1.5000 + 2.5000i\n"},
	{src: "disp([1+2i 3-4i])", v: crow(1+2i, 3-4i), want: "   1 + 2i   3 - 4i\n"},
	{src: "disp(int8(5))", v: typed[int8](1, 1, 5), want: "5\n"},
	{src: "disp(uint8(200))", v: typed[uint8](1, 1, 200), want: "200\n"},
	{src: "disp(int8([1 2 3]))", v: typed[int8](1, 3, 1, 2, 3), want: "  1  2  3\n"},
	{src: "disp(int32([-5 10]))", v: typed[int32](1, 2, -5, 10), want: "   -5   10\n"},
	{src: "disp({1})", v: cell(num(1)), want: "{\n  [1,1] = 1\n}\n"},
	{src: "disp({1, 'a'; [1 2], {2}})", v: value.CellFrom([]int{2, 2}, []value.Value{num(1), row(1, 2), str("a"), cell(num(2))}), want: `{
  [1,1] = 1
  [2,1] =

     1   2

  [1,2] = a
  [2,2] =
  {
    [1,1] = 2
  }

}
`},
	{src: "disp(@sin)", v: value.NewFuncHandle("sin", nil), want: "@sin\n"},
	{src: "disp(@(x) x + 1)", v: value.NewAnonFunc("@(x) x + 1", nil), want: "@(x) x + 1\n"},
	// Integer-valued doubles of more than 6 digits.
	{src: "disp(1e10)", v: num(1e10), want: "1.0000e+10\n"},
	// disp of empty values prints the dimensions line.
	{src: "disp([])", v: value.Empty(), want: "[](0x0)\n"},
	{src: "disp(zeros(0,3))", v: value.Zeros(value.Double, 0, 3), want: "[](0x3)\n"},
	{src: "disp({})", v: value.NewCell(0, 0), want: "{}(0x0)\n"},
	// disp of structs prints the fields without a heading.
	{src: "disp(struct('a', 1, 'b', 'hello'))", v: strct("a", num(1), "b", str("hello")), want: "    a = 1\n    b = hello\n"},
	{src: "disp(struct('a', {1, 2, 3}))", v: value.NewStructArray([]int{1, 3}, "a"), want: "  1x3 struct array containing the fields:\n\n    a\n"},
	// disp of a row wider than the terminal uses the same column headers
	// as the named display.
	{src: "disp([1:20] + 0)", v: seq(1, 20), want: ` Columns 1 through 16:

    1    2    3    4    5    6    7    8    9   10   11   12   13   14   15   16

 Columns 17 through 20:

   17   18   19   20
`},
	// disp of an N-d array.
	{src: "disp(zeros(1,2,2))", v: value.Zeros(value.Double, 1, 2, 2), want: "ans(:,:,1) =\n\n   0   0\n\nans(:,:,2) =\n\n   0   0\n"},
	{v: seq(1, 6), cols: 12, want: " Columns 1 through 3:\n\n   1   2   3\n\n Columns 4 through 6:\n\n   4   5   6\n"},
}

func TestDisp(t *testing.T) {
	for i, c := range dispCases {
		id := "P" + itoa3(i+1)
		got := DispString(c.v, Options{Long: c.long, Columns: c.cols, IsRange: c.rng, IsDiagonal: c.diag})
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
	ranTables["P"] = true
}

func TestDisplayErrors(t *testing.T) {
	if err := Display(new(failWriter), "x", num(1), Options{}); err == nil {
		t.Error("Display: want write error")
	}
	if err := Disp(new(failWriter), num(1), Options{}); err == nil {
		t.Error("Disp: want write error")
	}
	if err := Display(new(failWriter), "x", nil, Options{}); err == nil {
		t.Error("Display(nil): want error")
	}
}

type failWriter struct{}

func (*failWriter) Write([]byte) (int, error) { return 0, errFail }

var errFail = &value.Error{Msg: "write failed"}
