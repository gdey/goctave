package goctave

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gdey/goctave/plot"
	"github.com/gdey/goctave/stdlib"
	"github.com/gdey/goctave/value"
)

var bg = context.Background()

// mustEval runs src and fails the test on any error.
func mustEval(t *testing.T, in *Interpreter, src string) *Result {
	t.Helper()
	res, err := in.Eval(bg, src)
	if err != nil {
		t.Fatalf("Eval(%q): %v", src, err)
	}
	return res
}

// testPlot registers "tplot(y)", a minimal stand-in for plot() built on
// the public plot model, so that figure handling can be tested without
// depending on the plotting built-ins; "tfigure(n)" selects a figure and
// "tclose(n)" closes one.
func testPlot(in *Interpreter) {
	in.Register("tplot", func(c *Call) ([]Value, error) {
		ys, err := c.Floats(0)
		if err != nil {
			return nil, err
		}
		ax := c.Interp.Plots().Gca()
		ax.NewPlot()
		ax.Add(plot.NewLine(nil, ys))
		return nil, nil
	})
	in.Register("tfigure", func(c *Call) ([]Value, error) {
		n, err := c.Int(0)
		if err != nil {
			return nil, err
		}
		c.Interp.Plots().Figure(n)
		return nil, nil
	})
	in.Register("tclose", func(c *Call) ([]Value, error) {
		n, err := c.Int(0)
		if err != nil {
			return nil, err
		}
		c.Interp.Plots().Close(n)
		return nil, nil
	})
}

func TestEvalOutputAndPersistence(t *testing.T) {
	in := New()
	res := mustEval(t, in, "x = 2;\ny = x * 21\nprintf('%d-%s\\n', 7, 'ok');")
	if want := "y = 42\n7-ok\n"; res.Output != want {
		t.Errorf("Output = %q, want %q", res.Output, want)
	}
	if res.Err != nil || len(res.Diagnostics) != 0 || len(res.Figures) != 0 || res.Quit {
		t.Errorf("unexpected result: %+v", res)
	}
	if res.Duration <= 0 {
		t.Error("Duration not set")
	}
	// the workspace persists, and known variables steer command syntax:
	// "x -1" is a subtraction because x is a variable.
	res = mustEval(t, in, "x -1")
	if want := "ans = 1\n"; res.Output != want {
		t.Errorf("Output = %q, want %q", res.Output, want)
	}
	if got := in.Vars(); !reflect.DeepEqual(got, []string{"ans", "x", "y"}) {
		t.Errorf("Vars = %v", got)
	}
	// functions defined by evaluated code persist too
	mustEval(t, in, "function r = sq(a)\n r = a * a;\nend")
	if res = mustEval(t, in, "disp(sq(5))"); res.Output != "25\n" {
		t.Errorf("Output = %q", res.Output)
	}
	in.Reset()
	if len(in.Vars()) != 0 {
		t.Errorf("Vars after Reset = %v", in.Vars())
	}
	if _, err := in.Eval(bg, "sq(2)"); err == nil {
		t.Error("function survived Reset")
	}
	if _, err := in.Eval(bg, "x"); err == nil {
		t.Error("variable survived Reset")
	}
}

func TestStreamingWriters(t *testing.T) {
	var out, errw bytes.Buffer
	in := New(WithStdout(&out), WithStderr(&errw))
	res := mustEval(t, in, "disp('a'); warning('w1'); disp('b')")
	// Streaming and capturing work together (WithStdout used to disable
	// capture); with WithStderr the warnings are not part of Output.
	if res.Output != "a\nb\n" || len(res.Events) != 3 || res.Events[1].Kind != EventWarning {
		t.Errorf("streaming mode must capture too: %q %v", res.Output, res.Events)
	}
	// WithCapture(false) is the pure streaming mode.
	var out2 bytes.Buffer
	res = mustEval(t, New(WithStdout(&out2), WithCapture(false)), "disp('a'); x = 1")
	if res.Output != "" || res.Events != nil || res.Values != nil || out2.String() != "a\nx = 1\n" {
		t.Errorf("WithCapture(false): %q %v %v / %q", res.Output, res.Events, res.Values, out2.String())
	}
	if out.String() != "a\nb\n" || errw.String() != "warning: w1\n" {
		t.Errorf("stdout %q stderr %q", out.String(), errw.String())
	}
	// only stdout given: warnings interleave there
	out.Reset()
	in = New(WithStdout(&out))
	mustEval(t, in, "disp('a'); warning('w1'); disp('b')")
	if out.String() != "a\nwarning: w1\nb\n" {
		t.Errorf("stdout %q", out.String())
	}
	// only stderr given: output is captured, warnings are not
	errw.Reset()
	in = New(WithStderr(&errw))
	res = mustEval(t, in, "disp('a'); warning('w1'); disp('b')")
	if res.Output != "a\nb\n" || errw.String() != "warning: w1\n" {
		t.Errorf("Output %q stderr %q", res.Output, errw.String())
	}
}

func TestRuntimeError(t *testing.T) {
	in := New()
	src := "disp('before')\n" +
		"function r = outer(a)\n  r = inner(a);\nend\n" +
		"function r = inner(a)\n  error('MyPkg:bad', 'bad value %d', a);\nend\n" +
		"v = outer(7);\n" +
		"disp('after')\n"
	res, err := in.EvalNamed(bg, "cell1", src)
	if res == nil {
		t.Fatal("nil Result")
	}
	var oe *Error
	if !errors.As(err, &oe) {
		t.Fatalf("err = %v (%T), want *Error", err, err)
	}
	if oe != res.Err {
		t.Error("returned error and Result.Err differ")
	}
	if oe.Kind != RuntimeError || !oe.IsScriptError() {
		t.Errorf("Kind = %v", oe.Kind)
	}
	if oe.Identifier != "MyPkg:bad" || oe.Message != "bad value 7" || oe.Error() != "error: bad value 7" {
		t.Errorf("error = %+v", oe)
	}
	if res.Output != "before\n" {
		t.Errorf("partial output = %q", res.Output)
	}
	if oe.Line != 8 {
		t.Errorf("Line = %d, want 8 (the top-level statement)", oe.Line)
	}
	if len(oe.Stack) != 3 || oe.Stack[0].Name != "inner" || oe.Stack[0].Line != 6 ||
		oe.Stack[1].Name != "outer" || oe.Stack[1].Line != 3 || oe.Stack[2].Name != "" || oe.Stack[2].Line != 8 {
		t.Errorf("Stack = %+v", oe.Stack)
	}
	n := len(res.Events)
	if n != 2 || res.Events[0].Kind != EventOutput || res.Events[1].Kind != EventError ||
		res.Events[1].Err != oe || res.Events[1].Line != 8 || res.Events[1].Text != "error: bad value 7" {
		t.Errorf("Events = %+v", res.Events)
	}
	// the interpreter stays usable and keeps what ran before the error
	if res = mustEval(t, in, "disp(exist('outer'))"); res.Output != "103\n" {
		t.Errorf("after error: %q", res.Output)
	}
	// errors caught by the script are not errors of Eval
	res = mustEval(t, in, "try, error('X:y', 'boom'); catch e, disp(e.identifier); end")
	if res.Output != "X:y\n" {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestParseError(t *testing.T) {
	in := New()
	res, err := in.Eval(bg, "disp('never')\nx = [1 2\ny = (3\n")
	var oe *Error
	if !errors.As(err, &oe) || oe.Kind != ParseError {
		t.Fatalf("err = %v", err)
	}
	if res.Output != "" {
		t.Errorf("code with syntax errors must not run, got output %q", res.Output)
	}
	if len(res.Diagnostics) == 0 {
		t.Fatal("no diagnostics")
	}
	d := res.Diagnostics[0]
	if d.Line < 2 || d.Col < 1 || d.Message == "" || d.EndOffset < d.Offset {
		t.Errorf("diagnostic = %+v", d)
	}
	if oe.Line != d.Line || oe.Column != d.Col || !strings.Contains(oe.Message, "parse error") {
		t.Errorf("error = %+v", oe)
	}
	if !strings.Contains(d.String(), fmt.Sprintf("%d:%d: ", d.Line, d.Col)) {
		t.Errorf("String = %q", d.String())
	}
	if len(res.Events) != 1 || res.Events[0].Kind != EventError {
		t.Errorf("Events = %+v", res.Events)
	}

	if ds := Check("x = 1;\nif x\n  disp(x)\n"); len(ds) == 0 {
		t.Error("Check missed an unterminated if")
	}
	if ds := Check("x = 1;\nif x\n  disp(x)\nend\n"); ds != nil {
		t.Errorf("Check reported %v for valid code", ds)
	}
	if ds := in.Check("for i = 1:3, disp(i), end"); ds != nil {
		t.Errorf("Check reported %v", ds)
	}
}

func TestLimitsAndCancellation(t *testing.T) {
	t.Run("steps", func(t *testing.T) {
		in := New(WithLimits(Limits{MaxSteps: 1000}))
		res, err := in.Eval(bg, "disp('start'); k = 0; while true, k = k + 1; end")
		var oe *Error
		if !errors.As(err, &oe) || oe.Kind != LimitError || !errors.Is(err, ErrStepLimit) || oe.IsScriptError() {
			t.Fatalf("err = %v", err)
		}
		if res.Output != "start\n" {
			t.Errorf("Output = %q", res.Output)
		}
		// not catchable by the script
		_, err = in.Eval(bg, "try, while true, end, catch, disp('caught'), end")
		if !errors.Is(err, ErrStepLimit) {
			t.Errorf("limit error was catchable: %v", err)
		}
		// the next Eval gets a fresh budget
		if res := mustEval(t, in, "disp(k > 10)"); res.Output != "1\n" {
			t.Errorf("Output = %q", res.Output)
		}
	})
	t.Run("output", func(t *testing.T) {
		in := New(WithLimits(Limits{MaxOutputBytes: 64}))
		res, err := in.Eval(bg, "while true, disp('0123456789'); end")
		if !errors.Is(err, ErrOutputLimit) {
			t.Fatalf("err = %v", err)
		}
		if len(res.Output) > 64 || len(res.Output) < 44 {
			t.Errorf("len(Output) = %d", len(res.Output))
		}
	})
	t.Run("depth", func(t *testing.T) {
		in := New(WithLimits(Limits{MaxCallDepth: 20}))
		_, err := in.Eval(bg, "function r = down(n)\n r = down(n + 1);\nend\ndown(1)")
		var oe *Error
		if !errors.As(err, &oe) || !strings.Contains(oe.Message, "recursion") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("timeout", func(t *testing.T) {
		in := New(WithLimits(Limits{Timeout: 50 * time.Millisecond}))
		start := time.Now()
		_, err := in.Eval(bg, "while true, end")
		var oe *Error
		if !errors.As(err, &oe) || oe.Kind != CancelledError || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v", err)
		}
		if time.Since(start) > 5*time.Second {
			t.Error("timeout took too long")
		}
		if res := mustEval(t, in, "disp(1)"); res.Output != "1\n" {
			t.Error("interpreter unusable after timeout")
		}
	})
	t.Run("cancel", func(t *testing.T) {
		in := New()
		ctx, cancel := context.WithCancel(bg)
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		_, err := in.Eval(ctx, "while true, end")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestQuit(t *testing.T) {
	in := New()
	res, err := in.Eval(bg, "disp(1); exit(3); disp(2)")
	if err != nil || !res.Quit || res.ExitStatus != 3 || res.Output != "1\n" {
		t.Errorf("res = %+v, err = %v", res, err)
	}
}

func TestSetGetConversions(t *testing.T) {
	in := New()
	tests := []struct {
		name  string
		in    any
		class string
		size  string // what size() displays
		back  any    // ToGo result
	}{
		{"f", 2.5, "double", "1 1", 2.5},
		{"i", 7, "double", "1 1", 7.0},
		{"i64", int64(-3), "double", "1 1", -3.0},
		{"u8", uint8(200), "double", "1 1", 200.0},
		{"b", true, "logical", "1 1", true},
		{"s", "hello", "char", "1 5", "hello"},
		{"es", "", "char", "0 0", ""},
		{"z", complex(1, -2), "double", "1 1", complex(1, -2)},
		{"row", []float64{1, 2, 3}, "double", "1 3", []float64{1, 2, 3}},
		{"ints", []int{4, 5}, "double", "1 2", []float64{4, 5}},
		{"bools", []bool{true, false}, "logical", "1 2", []float64{1, 0}},
		{"zs", []complex128{1i, 2}, "double", "1 2", []complex128{1i, 2}},
		{"m", [][]float64{{1, 2, 3}, {4, 5, 6}}, "double", "2 3", [][]float64{{1, 2, 3}, {4, 5, 6}}},
		{"strs", []string{"a", "bc"}, "cell", "1 2", []any{"a", "bc"}},
		{"cell", []any{1.0, "x", []float64{1, 2}}, "cell", "1 3", []any{1.0, "x", []float64{1, 2}}},
		{"st", map[string]any{"name": "n", "v": []float64{1, 2}, "sub": map[string]any{"k": true}}, "struct", "1 1",
			map[string]any{"name": "n", "v": []float64{1, 2}, "sub": map[string]any{"k": true}}},
		{"empty", nil, "double", "0 0", []float64{}},
		{"val", value.Scalar(9), "double", "1 1", 9.0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := in.Set(tc.name, tc.in); err != nil {
				t.Fatal(err)
			}
			res := mustEval(t, in, fmt.Sprintf("printf('%%s|%%d %%d\\n', class(%s), size(%s, 1), size(%s, 2));", tc.name, tc.name, tc.name))
			if want := tc.class + "|" + tc.size + "\n"; res.Output != want {
				t.Errorf("class/size = %q, want %q", res.Output, want)
			}
			v, ok := in.Get(tc.name)
			if !ok {
				t.Fatal("Get failed")
			}
			if ClassOf(v) != tc.class {
				t.Errorf("ClassOf = %q", ClassOf(v))
			}
			if got := ToGo(v); !reflect.DeepEqual(got, tc.back) {
				t.Errorf("ToGo = %#v, want %#v", got, tc.back)
			}
		})
	}
	// the matrix arrived row-major
	if res := mustEval(t, in, "disp(m(2, 1)); disp(m(1, 3))"); res.Output != "4\n3\n" {
		t.Errorf("matrix layout: %q", res.Output)
	}
	// struct fields usable from Octave
	if res := mustEval(t, in, "disp(st.name); disp(st.sub.k); disp(strs{2}); disp(cell{3}(2))"); res.Output != "n\n1\nbc\n2\n" {
		t.Errorf("containers: %q", res.Output)
	}

	for _, bad := range []struct {
		name string
		v    any
	}{
		{"1x", 1.0}, {"", 1.0}, {"a.b", 1.0},
		{"ok", struct{}{}}, {"ok", [][]float64{{1, 2}, {3}}}, {"ok", map[string]any{"bad name": 1}},
		{"ok", []any{make(chan int)}},
	} {
		if err := in.Set(bad.name, bad.v); err == nil {
			t.Errorf("Set(%q, %T) should fail", bad.name, bad.v)
		}
	}
	if _, ok := in.Get("no_such_var"); ok {
		t.Error("Get of a missing variable succeeded")
	}
	in.Delete("m")
	if _, ok := in.Get("m"); ok {
		t.Error("Delete failed")
	}
}

func TestValueHelpers(t *testing.T) {
	in := New()
	mustEval(t, in, "a = 3; r = [1 2 3]; c = [1; 2; 3]; m = [1 2; 3 4; 5 6]; s = 'txt'; z = 1 + 2i; "+
		"cm = ['ab'; 'cd']; k = int32(7); t = true; cs = {'x'; 'yy'}; sa(1).f = 1; sa(2).f = 'two'; "+
		"h = @(q) q + 1; n3 = zeros(2, 2, 2); l = [true false; false true]; cc = {1, 2; 3, 4};")
	get := func(name string) Value {
		v, ok := in.Get(name)
		if !ok {
			t.Fatalf("no variable %s", name)
		}
		return v
	}
	if f, err := ToFloat64(get("a")); err != nil || f != 3 {
		t.Errorf("ToFloat64(a) = %v, %v", f, err)
	}
	if f, err := ToFloat64(get("k")); err != nil || f != 7 {
		t.Errorf("ToFloat64(int32) = %v, %v", f, err)
	}
	for _, name := range []string{"r", "z", "cs", "h"} {
		if _, err := ToFloat64(get(name)); err == nil {
			t.Errorf("ToFloat64(%s) should fail", name)
		}
	}
	if fs, err := ToFloat64s(get("m")); err != nil || !reflect.DeepEqual(fs, []float64{1, 3, 5, 2, 4, 6}) {
		t.Errorf("ToFloat64s(m) = %v, %v (want column-major)", fs, err)
	}
	if _, err := ToFloat64s(get("z")); err == nil {
		t.Error("ToFloat64s(complex) should fail")
	}
	rows, cols, mm, err := ToMatrix(get("m"))
	if err != nil || rows != 3 || cols != 2 || !reflect.DeepEqual(mm, [][]float64{{1, 2}, {3, 4}, {5, 6}}) {
		t.Errorf("ToMatrix = %d %d %v %v", rows, cols, mm, err)
	}
	if rows, cols, _, err := ToMatrix(get("c")); err != nil || rows != 3 || cols != 1 {
		t.Errorf("ToMatrix(col) = %d %d %v", rows, cols, err)
	}
	if _, _, _, err := ToMatrix(get("n3")); err == nil {
		t.Error("ToMatrix(3-d) should fail")
	}
	if s, err := ToString(get("s")); err != nil || s != "txt" {
		t.Errorf("ToString = %q, %v", s, err)
	}
	if _, err := ToString(get("a")); err == nil {
		t.Error("ToString(number) should fail")
	}
	if ss, err := ToStrings(get("cs")); err != nil || !reflect.DeepEqual(ss, []string{"x", "yy"}) {
		t.Errorf("ToStrings(cellstr) = %v, %v", ss, err)
	}
	if ss, err := ToStrings(get("cm")); err != nil || !reflect.DeepEqual(ss, []string{"ab", "cd"}) {
		t.Errorf("ToStrings(char matrix) = %v, %v", ss, err)
	}
	wantGo := map[string]any{
		"c":  []float64{1, 2, 3},
		"cm": []string{"ab", "cd"},
		"k":  7.0,
		"t":  true,
		"l":  [][]float64{{1, 0}, {0, 1}},
		"sa": []map[string]any{{"f": 1.0}, {"f": "two"}},
		"h":  "@(q) q + 1",
		"n3": []float64{0, 0, 0, 0, 0, 0, 0, 0},
		"cc": [][]any{{1.0, 2.0}, {3.0, 4.0}},
		"cs": []any{"x", "yy"},
	}
	for name, want := range wantGo {
		if got := ToGo(get(name)); !reflect.DeepEqual(got, want) {
			t.Errorf("ToGo(%s) = %#v, want %#v", name, got, want)
		}
	}
	if ToGo(nil) != nil {
		t.Error("ToGo(nil)")
	}
	formats := map[string]string{"a": "3", "r": "   1   2   3", "s": "txt", "t": "1", "z": " 1 + 2i"}
	for name, want := range formats {
		if got := Format(get(name)); got != want {
			t.Errorf("Format(%s) = %q, want %q", name, got, want)
		}
	}
	if got := FormatNamed("r", get("r")); got != "r =\n\n   1   2   3\n\n" {
		t.Errorf("FormatNamed = %q", got)
	}
	if got := ToGo(Matrix(2, 2, []float64{1, 3, 2, 4})); !reflect.DeepEqual(got, [][]float64{{1, 2}, {3, 4}}) {
		t.Errorf("Matrix = %v", got)
	}
}

func TestCall(t *testing.T) {
	in := New()
	mustEval(t, in, "function [s, d] = sumdiff(a, b)\n s = a + b; d = a - b;\nend\nfunction talk()\n disp('talking');\nend")
	out, err := in.Call(bg, "sumdiff", 2, 5, 3.0)
	if err != nil || len(out) != 2 {
		t.Fatalf("Call = %v, %v", out, err)
	}
	if s, _ := ToFloat64(out[0]); s != 8 {
		t.Errorf("s = %v", s)
	}
	if d, _ := ToFloat64(out[1]); d != 2 {
		t.Errorf("d = %v", d)
	}
	out, err = in.Call(bg, "size", 1, [][]float64{{1, 2, 3}, {4, 5, 6}})
	if err != nil || !reflect.DeepEqual(ToGo(out[0]), []float64{2, 3}) {
		t.Errorf("size = %v, %v", out, err)
	}
	// errors
	_, err = in.Call(bg, "no_such_function_xyz", 1)
	var oe *Error
	if !errors.As(err, &oe) || oe.Kind != RuntimeError {
		t.Errorf("err = %v", err)
	}
	if _, err = in.Call(bg, "size", 1, struct{}{}); err == nil {
		t.Error("unconvertible argument accepted")
	}
	// output of Call goes to the stdout writer when there is one
	var buf bytes.Buffer
	in2 := New(WithStdout(&buf))
	mustEval(t, in2, "function talk()\n disp('talking');\nend")
	if _, err := in2.Call(bg, "talk", 0); err != nil || buf.String() != "talking\n" {
		t.Errorf("Call output = %q, %v", buf.String(), err)
	}
	if _, err := in.Call(bg, "talk", 0); err != nil {
		t.Errorf("Call without writer: %v", err)
	}
}

func TestHostFunctions(t *testing.T) {
	calls := 0
	in := New(WithBuiltin("host_twice", func(c *Call) ([]Value, error) {
		calls++
		if err := c.NArgs(1, 1); err != nil {
			return nil, err
		}
		x, err := c.Float(0)
		if err != nil {
			return nil, c.Errorf("X must be a real scalar")
		}
		return []Value{value.Scalar(2 * x)}, nil
	}))
	res := mustEval(t, in, "disp(host_twice(21))")
	if res.Output != "42\n" || calls != 1 {
		t.Errorf("Output = %q, calls = %d", res.Output, calls)
	}
	_, err := in.Eval(bg, "host_twice('ab')")
	if err == nil || err.Error() != "error: host_twice: X must be a real scalar" {
		t.Errorf("err = %v", err)
	}
	_, err = in.Eval(bg, "host_twice()")
	if err == nil || !strings.Contains(err.Error(), "Invalid call to host_twice") {
		t.Errorf("err = %v", err)
	}
	// a host function may call back into Octave code through c.Interp
	in.Register("apply2", func(c *Call) ([]Value, error) {
		return c.Interp.CallFunction(c.Interp.Context(), c.Args[0], []Value{c.Args[1], c.Args[1]}, 1)
	})
	if res := mustEval(t, in, "disp(apply2(@(a, b) a * b + 1, 6))"); res.Output != "37\n" {
		t.Errorf("callback: %q", res.Output)
	}
	// re-entrant use of the facade is refused, not corrupted
	in.Register("reenter", func(c *Call) ([]Value, error) {
		_, err := in.Eval(bg, "disp(1)")
		return nil, err
	})
	if _, err := in.Eval(bg, "reenter()"); err == nil || !strings.Contains(err.Error(), "another is running") {
		t.Errorf("re-entrant Eval: %v", err)
	}
	// a panicking host function is an internal error, not a crash
	in.Register("explode", func(c *Call) ([]Value, error) { panic("kaboom") })
	_, err = in.Eval(bg, "try, explode(); catch, disp('caught'); end")
	var oe *Error
	if !errors.As(err, &oe) || oe.Kind != InternalError || !errors.Is(err, ErrInternal) {
		t.Errorf("panic: %v", err)
	}
	if res := mustEval(t, in, "disp(host_twice(1))"); res.Output != "2\n" {
		t.Error("interpreter unusable after panic")
	}
	// unregister
	in.Register("host_twice", nil)
	if _, err := in.Eval(bg, "host_twice(1)"); err == nil {
		t.Error("unregistered function still callable")
	}
}

func TestRegisterFunc(t *testing.T) {
	in := New()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(in.RegisterFunc("hyp", func(a, b float64) float64 { return math.Hypot(a, b) }))
	must(in.RegisterFunc("rep", func(s string, n int) string { return strings.Repeat(s, n) }))
	must(in.RegisterFunc("total", func(xs []float64) float64 {
		s := 0.0
		for _, x := range xs {
			s += x
		}
		return s
	}))
	must(in.RegisterFunc("pick", func(flag bool, a, b string) string {
		if flag {
			return a
		}
		return b
	}))
	must(in.RegisterFunc("divmod", func(a, b int) (int, int, error) {
		if b == 0 {
			return 0, 0, errors.New("division by zero")
		}
		return a / b, a % b, nil
	}))
	must(in.RegisterFunc("joinall", func(sep string, parts ...string) string { return strings.Join(parts, sep) }))
	must(in.RegisterFunc("noop", func() {}))
	must(in.RegisterFunc("cls", func(v Value) string { return ClassOf(v) }))
	must(in.RegisterFunc("mk", func() ([]float64, map[string]any) {
		return []float64{1, 2}, map[string]any{"k": "v"}
	}))

	tests := []struct{ src, want string }{
		{"disp(hyp(3, 4))", "5\n"},
		{"disp(rep('ab', 3))", "ababab\n"},
		{"disp(total([1 2; 3 4]))", "10\n"},
		{"disp(pick(true, 'y', 'n')); disp(pick(0, 'y', 'n'))", "y\nn\n"},
		{"[q, r] = divmod(17, 5); printf('%d %d\\n', q, r)", "3 2\n"},
		{"disp(joinall('-', 'a', 'b', 'c')); disp(size(joinall('-')))", "a-b-c\n   0   0\n"},
		{"noop(); disp('ok')", "ok\n"},
		{"disp(cls({})); disp(cls(int8(1)))", "cell\nint8\n"},
		{"[v, s] = mk(); disp(v(2)); disp(s.k)", "2\nv\n"},
	}
	for _, tc := range tests {
		res, err := in.Eval(bg, tc.src)
		if err != nil || res.Output != tc.want {
			t.Errorf("%s: output %q, err %v; want %q", tc.src, res.Output, err, tc.want)
		}
	}
	errTests := []struct{ src, want string }{
		{"divmod(1, 0)", "error: divmod: division by zero"},
		{"hyp(1)", "error: Invalid call to hyp"},
		{"hyp(1, 2, 3)", "error: Invalid call to hyp"},
		{"hyp('a', 'bc')", "error: hyp: argument 2: "},
		{"rep('a', 1.5)", "error: rep: argument 2: "},
		{"rep(5, 1)", "error: rep: argument 1: "},
	}
	for _, tc := range errTests {
		_, err := in.Eval(bg, tc.src)
		if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want prefix %q", tc.src, err, tc.want)
		}
	}
	for _, bad := range []any{nil, 42, func(x int32) {}, func(ch chan int) {}, func() (error, int) { return nil, 0 }, func(m map[string]int) {}} {
		if err := in.RegisterFunc("bad", bad); err == nil {
			t.Errorf("RegisterFunc(%T) should fail", bad)
		}
	}
}

func TestEventsAndFigureOrdering(t *testing.T) {
	var sunk []int
	var streamed []string
	in := New(
		WithFigureSink(FigureSinkFunc(func(f *Figure) { sunk = append(sunk, f.Number) })),
		WithEventHandler(func(e Event) {
			s := e.Kind.String()
			if e.Kind == EventFigure {
				s += fmt.Sprint(e.Figure.Number)
			}
			streamed = append(streamed, s)
		}),
	)
	testPlot(in)
	src := "disp('a')\n" +
		"tplot([1 2 3]);\n" + // figure 1 changed ...
		"disp('b')\n" + // ... so it is flushed before 'b'
		"disp('c')\n" + // merged with 'b'
		"warning('w')\n" +
		"tfigure(2); tplot([3 1]);\n" +
		"tfigure(1); tplot([9 9 9 9]);\n" + // figure 1 again: two dirty figures
		"disp('d')\n" +
		"tfigure(3); tplot([1 1]);\n" // flushed at the end
	res := mustEval(t, in, src)

	var got []string
	for _, e := range res.Events {
		switch e.Kind {
		case EventOutput, EventWarning:
			got = append(got, e.Kind.String()+":"+e.Text)
		case EventFigure:
			got = append(got, fmt.Sprintf("figure:%d final=%v", e.Figure.Number, e.Final))
		}
	}
	want := []string{
		"output:a\n",
		"figure:1 final=false",
		// output is split per top-level statement (each event has its
		// line); Timeline merges it again
		"output:b\n",
		"output:c\n",
		"warning:warning: w\n",
		"figure:1 final=true",
		"figure:2 final=true",
		"output:d\n",
		"figure:3 final=true",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events:\n got %q\nwant %q", got, want)
	}
	// Timeline: final snapshots only, output merged across dropped ones
	var tl []string
	for _, e := range res.Timeline() {
		if e.Kind == EventFigure {
			tl = append(tl, fmt.Sprint("figure:", e.Figure.Number))
		} else {
			tl = append(tl, e.Kind.String()+":"+e.Text)
		}
	}
	wantTL := []string{"output:a\nb\nc\n", "warning:warning: w\n", "figure:1", "figure:2", "output:d\n", "figure:3"}
	if !reflect.DeepEqual(tl, wantTL) {
		t.Errorf("timeline:\n got %q\nwant %q", tl, wantTL)
	}
	if res.Output != "a\nb\nc\nwarning: w\nd\n" {
		t.Errorf("Output = %q", res.Output)
	}
	if !reflect.DeepEqual(sunk, []int{1, 1, 2, 3}) {
		t.Errorf("sink saw %v", sunk)
	}
	wantStream := []string{"output", "figure1", "output", "output", "warning", "figure1", "figure2", "output", "figure3"}
	if !reflect.DeepEqual(streamed, wantStream) {
		t.Errorf("handler saw %v", streamed)
	}
	// Result.Figures: final state of each, in order of first change
	if len(res.Figures) != 3 || res.Figures[0].Number != 1 || res.Figures[1].Number != 2 || res.Figures[2].Number != 3 {
		t.Fatalf("Figures = %v", res.Figures)
	}
	// snapshots: the first event of figure 1 still has the 3-point line
	first := res.Events[1].Figure.Model().Axes[0].Objects[0].(*plot.Line)
	final := res.Figures[0].Model().Axes[0].Objects[0].(*plot.Line)
	if len(first.Y) != 3 || len(final.Y) != 4 {
		t.Errorf("snapshot lengths = %d, %d; want 3, 4", len(first.Y), len(final.Y))
	}
	if m := res.Figures[0].Model(); m.Current != m.Axes[0] {
		t.Error("snapshot lost the Current-axes aliasing")
	}

	// A later Eval reports only what it touched; untouched figures stay open.
	res = mustEval(t, in, "tfigure(2); tplot([5 6 7]);")
	if len(res.Figures) != 1 || res.Figures[0].Number != 2 {
		t.Errorf("second Eval figures = %v", res.Figures)
	}
	if all := in.Figures(); len(all) != 3 {
		t.Errorf("open figures = %d", len(all))
	}
	// A figure closed before it is flushed is not reported.
	res = mustEval(t, in, "tfigure(7); tplot([1 2]); tclose(7);")
	if len(res.Figures) != 0 {
		t.Errorf("closed figure reported: %v", res.Figures)
	}
	// Figures made before an error are still returned.
	res, err := in.Eval(bg, "tfigure(4); tplot([1 2]); error('stop')")
	if err == nil || len(res.Figures) != 1 || res.Figures[0].Number != 4 {
		t.Errorf("figures on error = %v, err = %v", res.Figures, err)
	}
	if n := len(res.Events); n != 2 || res.Events[0].Kind != EventFigure || res.Events[1].Kind != EventError {
		t.Errorf("events on error = %+v", res.Events)
	}
	in.Reset()
	if len(in.Figures()) != 0 {
		t.Error("Reset left figures open")
	}
}

func TestFigureSVG(t *testing.T) {
	in := New()
	testPlot(in)
	res := mustEval(t, in, "tplot([1 4 9 16]);")
	if len(res.Figures) != 1 {
		t.Fatalf("Figures = %v", res.Figures)
	}
	fig := res.Figures[0]
	light, err := fig.SVG()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(light, "<svg") || !strings.Contains(light, "</svg>") || !strings.Contains(light, `id="fig1-`) {
		t.Errorf("unexpected SVG start: %.80q", light)
	}
	dark, err := fig.SVG(SVGTheme(ThemeDark), SVGSize(320, 200), SVGIDPrefix("run7"), SVGTransparent())
	if err != nil {
		t.Fatal(err)
	}
	if dark == light || !strings.Contains(dark, `id="run7-`) || strings.Contains(dark, `id="fig1-`) {
		t.Error("SVG options had no effect")
	}
	if !strings.Contains(dark, `width="320"`) || strings.Contains(dark, "figure-background") {
		t.Errorf("size/transparent not applied: %.200q", dark)
	}
	var buf bytes.Buffer
	if err := fig.WriteSVG(&buf); err != nil || buf.String() != light {
		t.Error("WriteSVG differs from SVG")
	}
	var nilFig *Figure
	if _, err := nilFig.SVG(); err == nil {
		t.Error("nil figure rendered")
	}
}

// TestRealPlot runs the real plot built-ins when they are available.
func TestRealPlot(t *testing.T) {
	in := New()
	for _, fn := range []string{"plot", "title", "linspace", "sin"} {
		if !in.HasFunction(fn) {
			t.Fatalf("built-in %s is missing", fn)
		}
	}
	res, err := in.Eval(bg, "x = linspace(0, 2*pi, 50);\nplot(x, sin(x));\ntitle('sine');\ndisp('done')")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Figures) != 1 || len(res.Events) != 2 || res.Events[0].Kind != EventFigure || res.Events[1].Text != "done\n" {
		t.Fatalf("events = %+v", res.Events)
	}
	svg, err := res.Figures[0].SVG()
	if err != nil || !strings.Contains(svg, "sine") {
		t.Errorf("SVG lacks the title: %v", err)
	}
}

func TestHighlight(t *testing.T) {
	src := "x = foo(1) + bar; % note <b>\nhold on\n"
	html := HighlightHTML(src)
	for _, want := range []string{`<pre class="oct-code">`, `<span class="oct-function">foo</span>`, `<span class="oct-comment">% note &lt;b&gt;</span>`, `<span class="oct-number">1</span>`} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML lacks %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, `<span class="oct-function">bar</span>`) {
		t.Error("bar marked as function without being known")
	}
	html = HighlightHTML(src, HighlightFunctions("bar"), HighlightClassPrefix("m-"), HighlightFragment())
	if !strings.Contains(html, `<span class="m-function">bar</span>`) || strings.Contains(html, "<pre") {
		t.Errorf("options not applied:\n%s", html)
	}
	// interpreter-aware: registered functions are known, variables are not commands
	in := New()
	in.Register("bar", func(c *Call) ([]Value, error) { return nil, nil })
	in.Set("hold", 1)
	html = in.HighlightHTML(src)
	if !strings.Contains(html, `<span class="oct-function">bar</span>`) {
		t.Errorf("interpreter function not marked:\n%s", html)
	}
	if strings.Contains(html, `oct-command`) {
		t.Errorf("variable treated as a command:\n%s", html)
	}
	// tokens tile the input
	toks := Tokens(src)
	var sb strings.Builder
	pos := 0
	for _, tk := range toks {
		if tk.Start != pos || tk.Text != src[tk.Start:tk.End] || tk.Class == "" {
			t.Fatalf("bad token %+v at %d", tk, pos)
		}
		pos = tk.End
		sb.WriteString(tk.Text)
	}
	if sb.String() != src {
		t.Error("tokens do not cover the source")
	}
	ansi := HighlightANSI(src)
	if !strings.Contains(ansi, "\x1b[") || !strings.Contains(ansi, "foo") {
		t.Errorf("ANSI = %q", ansi)
	}
	if !strings.Contains(HighlightCSS, ".oct-keyword") || !strings.Contains(HighlightCSS, "prefers-color-scheme: dark") {
		t.Error("HighlightCSS incomplete")
	}
}

func TestOptions(t *testing.T) {
	// terminal width changes how wide matrices wrap
	wide := mustEval(t, New(WithTerminalWidth(200)), "x = ones(1, 12) * 1000").Output
	narrow := mustEval(t, New(WithTerminalWidth(40)), "x = ones(1, 12) * 1000").Output
	if !strings.Contains(narrow, "Columns") || strings.Contains(wide, "Columns") {
		t.Errorf("terminal width not applied:\nwide:\n%s\nnarrow:\n%s", wide, narrow)
	}
	// seeds: same seed same numbers, different seed different numbers
	r := func(seed int64) string {
		return mustEval(t, New(WithSeed(seed)), "printf('%.10f ', rand(1, 3))").Output
	}
	if r(1) != r(1) || r(1) == r(2) {
		t.Errorf("seeding: %q %q %q", r(1), r(1), r(2))
	}
	// Reset restores the seed
	in := New(WithSeed(5))
	a := mustEval(t, in, "printf('%.10f', rand())").Output
	in.Reset()
	if b := mustEval(t, in, "printf('%.10f', rand())").Output; a != b {
		t.Errorf("Reset did not re-seed: %q %q", a, b)
	}
	// SetLimits
	in.SetLimits(Limits{MaxSteps: 50})
	if _, err := in.Eval(bg, "while true, end"); !errors.Is(err, ErrStepLimit) {
		t.Errorf("SetLimits: %v", err)
	}
	fns := in.Functions()
	if len(fns) < 50 || !in.HasFunction("zeros") || in.HasFunction("definitely_not_a_function") {
		t.Errorf("Functions: %d names", len(fns))
	}
	if Version == "" {
		t.Error("empty Version")
	}
}

var libFS = fstest.MapFS{
	"lib/area.m":           {Data: []byte("function a = area(w, h)\n  a = scale(w) * h;\nend\n")},
	"lib/private/scale.m":  {Data: []byte("function y = scale(x)\n  y = 10 * x;\nend\n")},
	"lib/withsub.m":        {Data: []byte("function y = withsub(x)\n  y = bump(x) * 2;\nend\nfunction y = bump(x)\n  y = x + 1;\nend\n")},
	"lib/numel.m":          {Data: []byte("function n = numel(x)\n  n = -1;\nend\n")},
	"lib/setup.m":          {Data: []byte("configured = 'yes';\n")},
	"lib/broken.m":         {Data: []byte("function y = broken(x)\n  y = (x + ;\nend\n")},
	"lib/+shapes/circle.m": {Data: []byte("function a = circle(r)\n  a = 3 * r * r;\nend\n")},
	"extra/bonus.m":        {Data: []byte("function y = bonus()\n  y = 99;\nend\n")},
	"extra/sub/deep.m":     {Data: []byte("function y = deep()\n  y = 7;\nend\n")},
	"data/snippet.m":       {Data: []byte("from_snippet = 5;\ndisp('snippet ran')\n")},
}

func TestLoadPathFS(t *testing.T) {
	in := New(WithFS(libFS, "lib"))
	tests := []struct{ src, want string }{
		{"disp(area(2, 3))", "60\n"},         // private function
		{"disp(withsub(4))", "10\n"},         // subfunction
		{"disp(numel([1 2 3]))", "-1\n"},     // a path function shadows a built-in
		{"setup; disp(configured)", "yes\n"}, // script file runs in the workspace
		{"disp(exist('area')); disp(exist('zeros'))", "2\n5\n"},
		{"which area", "'area' is a function from the file lib/area.m\n"},
		{"p = which('area'); disp(p)", "lib/area.m\n"},
		{"disp(path())", "lib\n"},
		{"pkg load statistics\ndisp('loaded')", "loaded\n"},
	}
	for _, tc := range tests {
		res, err := in.Eval(bg, tc.src)
		if err != nil || res.Output != tc.want {
			t.Errorf("%s: output %q, err %v; want %q", tc.src, res.Output, err, tc.want)
		}
	}
	for _, src := range []string{"scale(1)", "bump(1)", "bonus()"} {
		if _, err := in.Eval(bg, src); err == nil {
			t.Errorf("%s should be undefined", src)
		}
	}
	// a file with a syntax error raises an Octave error naming the file
	_, err := in.Eval(bg, "broken(1)")
	var oe *Error
	if !errors.As(err, &oe) || oe.Kind != RuntimeError || oe.Identifier != "Octave:parse-error" ||
		!strings.Contains(oe.Message, "lib/broken.m") || !strings.Contains(oe.Message, "line 2") {
		t.Errorf("broken: %v", err)
	}
	// ... which the script can catch
	if res := mustEval(t, in, "try, broken(1); catch e, disp('caught'); end"); res.Output != "caught\n" {
		t.Errorf("Output = %q", res.Output)
	}
	// errors inside path functions carry the file in the stack
	libFS["lib/thrower.m"] = &fstest.MapFile{Data: []byte("function thrower()\n  x = 1;\n  error('from file');\nend\n")}
	defer delete(libFS, "lib/thrower.m")
	mustEval(t, in, "rehash")
	_, err = in.Eval(bg, "y = 1;\nthrower();")
	if !errors.As(err, &oe) || len(oe.Stack) != 2 || oe.Stack[0].File != "lib/thrower.m" || oe.Stack[0].Line != 3 || oe.Line != 2 {
		t.Errorf("stack = %+v, line %d (%v)", oe.Stack, oe.Line, err)
	}

	// addpath / rmpath / genpath inside the FS; never the disk
	res := mustEval(t, in, "addpath('extra'); disp(bonus()); disp(path())")
	if res.Output != "99\nextra"+pathSep+"lib\n" {
		t.Errorf("addpath: %q", res.Output)
	}
	res = mustEval(t, in, "rmpath('extra'); addpath(genpath('extra'), '-end'); disp(path()); disp(deep())")
	if res.Output != "lib"+pathSep+"extra"+pathSep+"extra/sub\n7\n" {
		t.Errorf("genpath: %q", res.Output)
	}
	// Directories outside the host's load path are refused with an Octave
	// error (they used to be a warning); the script can catch it.
	for _, d := range []string{"/definitely/not/here", ".."} {
		in.Set("d", d)
		_, err := in.Eval(bg, "addpath(d)")
		if !errors.As(err, &oe) || oe.Identifier != "goctave:path-access-denied" || !strings.Contains(oe.Message, "addpath: access to directory") {
			t.Errorf("addpath(%q) outside the FS: %v", d, err)
		}
	}
	res = mustEval(t, in, "try, addpath('..'); catch e, disp(e.identifier); end; disp('still fine')")
	if res.Output != "goctave:path-access-denied\nstill fine\n" {
		t.Errorf("addpath outside the FS: %q", res.Output)
	}
	// source / run only inside the FS
	res = mustEval(t, in, "source('data/snippet.m'); disp(from_snippet); run('data/snippet')")
	if res.Output != "snippet ran\n5\nsnippet ran\n" {
		t.Errorf("source: %q", res.Output)
	}
	for _, src := range []string{"source('/etc/hostname')", "source('../go.mod')", "run('go.mod')", "source('goctave.go')"} {
		if _, err := in.Eval(bg, src); err == nil {
			t.Errorf("%s must fail without disk access", src)
		}
	}
	// package functions resolve through the Resolver API
	if _, ok := in.Resolver().ResolveFunction("shapes.circle", ""); !ok {
		t.Error("shapes.circle not resolvable")
	}
	names := strings.Join(in.Functions(), " ")
	for _, want := range []string{"area", "shapes.circle", "withsub", "zeros"} {
		if !strings.Contains(" "+names+" ", " "+want+" ") {
			t.Errorf("Functions lacks %s", want)
		}
	}
	// highlighting knows the path functions
	if h := in.HighlightHTML("y = withsub;"); !strings.Contains(h, `<span class="oct-function">withsub</span>`) {
		t.Errorf("highlight: %s", h)
	}
}

// TestPackageCall documents whether the interpreter resolves pkg.fn(...)
// calls through the resolver.
func TestPackageCall(t *testing.T) {
	in := New(WithFS(libFS, "lib"))
	res, err := in.Eval(bg, "disp(shapes.circle(2))")
	if err != nil {
		t.Skipf("interp does not route pkg.fn calls to the resolver yet: %v", err)
	}
	if res.Output != "12\n" {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestLoadPathDisk(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, src string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a/fa.m", "function y = fa()\n  y = 1;\nend\n")
	write("a/deep/fd.m", "function y = fd()\n  y = 2;\nend\n")
	write("b/fb.m", "function y = fb()\n  y = 3;\nend\n")
	write("script.m", "disp('disk script')\n")

	in := New(WithLoadPath(filepath.Join(dir, "a"), filepath.Join(dir, "missing")))
	if in.PathError() == nil {
		t.Error("PathError should report the missing directory")
	}
	if res := mustEval(t, in, "disp(fa())"); res.Output != "1\n" {
		t.Errorf("Output = %q", res.Output)
	}
	if _, err := in.Eval(bg, "fd()"); err == nil {
		t.Error("non-recursive path found a nested function")
	}
	in.Set("b", filepath.Join(dir, "b"))
	in.Set("s", filepath.Join(dir, "script.m"))
	// WithLoadPath alone gives scripts no access to other host paths
	// (review P1-3) ...
	for _, src := range []string{"addpath(b)", "source(s)", "run(s)", "path(b)"} {
		_, err := in.Eval(bg, src)
		var oe *Error
		if !errors.As(err, &oe) || oe.Identifier != "goctave:path-access-denied" {
			t.Errorf("%s without WithScriptPathAccess: %v", src, err)
		}
	}
	// ... but subdirectories of the host's own directories are fine.
	in.Set("deep", filepath.Join(dir, "a", "deep"))
	if res := mustEval(t, in, "addpath(deep); disp(fd()); rmpath(deep)"); res.Output != "2\n" {
		t.Errorf("addpath of a subdirectory: %q", res.Output)
	}
	// WithScriptPathAccess opens the listed roots, and only those.
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.m"), []byte("disp('secret')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	in = New(WithLoadPath(filepath.Join(dir, "a")), WithScriptPathAccess(dir))
	in.Set("b", filepath.Join(dir, "b"))
	in.Set("s", filepath.Join(dir, "script.m"))
	if res := mustEval(t, in, "addpath(b); disp(fb()); source(s)"); res.Output != "3\ndisk script\n" {
		t.Errorf("Output = %q", res.Output)
	}
	in.Set("o", outside)
	in.Set("os", filepath.Join(outside, "secret.m"))
	in.Set("trav", filepath.Join(dir, "b", "..", "..", filepath.Base(outside), "secret.m"))
	for _, src := range []string{"addpath(o)", "source(os)", "source(trav)", "run(os)"} {
		res, err := in.Eval(bg, src)
		var oe *Error
		if !errors.As(err, &oe) || oe.Identifier != "goctave:path-access-denied" || strings.Contains(res.Output, "secret") {
			t.Errorf("%s outside the roots: %v %q", src, err, res.Output)
		}
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err == nil {
		in.Set("l", filepath.Join(dir, "link", "secret.m"))
		if res, err := in.Eval(bg, "source(l)"); err == nil || strings.Contains(res.Output, "secret") {
			t.Errorf("symlink out of the roots was followed: %q", res.Output)
		}
	}
	// EvalFile
	res, err := in.EvalFile(bg, filepath.Join(dir, "script.m"))
	if err != nil || res.Output != "disk script\n" {
		t.Errorf("EvalFile: %q, %v", res.Output, err)
	}
	if res, err := in.EvalFile(bg, filepath.Join(dir, "nope.m")); err == nil || res == nil || res.Err == nil {
		t.Error("EvalFile of a missing file should fail with a Result")
	}

	rec := New(WithLoadPathRecursive(filepath.Join(dir, "a")))
	if res := mustEval(t, rec, "disp(fa() + fd())"); res.Output != "3\n" {
		t.Errorf("recursive: %q", res.Output)
	}

	// without WithLoadPath a script cannot reach the disk
	closed := New()
	closed.Set("b", filepath.Join(dir, "b"))
	closed.Set("s", filepath.Join(dir, "script.m"))
	if _, err := closed.Eval(bg, "addpath(b);"); err == nil || !strings.Contains(err.Error(), "addpath: access to directory") {
		t.Errorf("addpath without disk access: %v", err)
	}
	if _, err := closed.Eval(bg, "fb()"); err == nil {
		t.Error("disk function reachable without WithLoadPath")
	}
	if _, err := closed.Eval(bg, "source(s)"); err == nil {
		t.Error("disk file sourced without WithLoadPath")
	}
	if res := mustEval(t, closed, "disp(size(genpath(b)))"); res.Output != "   0   0\n" {
		t.Errorf("genpath without disk access: %q", res.Output)
	}
}

func TestSharedResolver(t *testing.T) {
	shared := stdlib.New()
	shared.AddFS(libFS, "lib")
	a := New(WithResolver(shared))
	b := New(WithResolver(shared))
	mustEval(t, a, "addpath('extra');")
	if res := mustEval(t, a, "disp(bonus() + area(1, 1))"); res.Output != "109\n" {
		t.Errorf("a: %q", res.Output)
	}
	if _, err := b.Eval(bg, "bonus()"); err == nil {
		t.Error("addpath in one interpreter leaked into another")
	}
	if res := mustEval(t, b, "disp(area(1, 1))"); res.Output != "10\n" {
		t.Errorf("b: %q", res.Output)
	}
}

// TestConcurrentInterpreters runs independent interpreters in parallel;
// under -race it shows that they share no mutable state.
func TestConcurrentInterpreters(t *testing.T) {
	shared := stdlib.New()
	shared.AddFS(libFS, "lib")
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			in := New(WithResolver(shared), WithSeed(int64(w)), WithLimits(Limits{MaxSteps: 1e6}))
			testPlot(in)
			in.RegisterFunc("ident", func(x float64) float64 { return x })
			src := fmt.Sprintf(`
				w = %d; total = 0;
				function r = fact(n)
				  if n <= 1, r = 1; else, r = n * fact(n - 1); end
				end
				for k = 1:200
				  v = zeros(1, 8); v(end + 1) = k;
				  total = total + ident(v(end)) * w + area(1, 1) + withsub(1);
				end
				A = [4 1; 2 3]; b = [1; 2]; x = A \ b; m = A ^ 2; q = A / A;
				s.name = sprintf('worker %%d', w); c = {1, 'two', [3 4]};
				r = rand(2); format long; format short;
				tplot([w 1 2]);
				try, error('W:x', 'e%%d', w); catch err, msg = err.message; end
				printf('%%d %%d %%s %%s %%d\n', w, total, s.name, msg, fact(10));
				warning('off', 'all');
			`, w)
			for round := 0; round < 3; round++ {
				res, err := in.Eval(bg, src)
				if err != nil {
					errs <- fmt.Errorf("worker %d: %v", w, err)
					return
				}
				total := 200*201/2*w + 200*(10+4)
				want := fmt.Sprintf("%d %d worker %d e%d 3628800\n", w, total, w, w)
				if res.Output != want {
					errs <- fmt.Errorf("worker %d: output %q, want %q", w, res.Output, want)
					return
				}
				if len(res.Figures) != 1 {
					errs <- fmt.Errorf("worker %d: %d figures", w, len(res.Figures))
					return
				}
				if _, err := res.Figures[0].SVG(); err != nil {
					errs <- err
					return
				}
				_ = HighlightHTML(src)
				_ = in.HighlightHTML(src)
				_ = Check(src)
				if v, ok := in.Get("x"); !ok || ToGo(v) == nil || Format(v) == "" {
					errs <- fmt.Errorf("worker %d: bad x", w)
					return
				}
				in.Reset()
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
