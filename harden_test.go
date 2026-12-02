package goctave

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

func TestDefaultLimits(t *testing.T) {
	if got := New().Limits(); got != SafeLimits() {
		t.Errorf("New() limits = %+v, want SafeLimits", got)
	}
	s := SafeLimits()
	if s.Timeout <= 0 || s.MaxSteps <= 0 || s.MaxBytes <= 0 || s.MaxOutputBytes <= 0 || s.MaxFigures <= 0 ||
		s.MaxPlotPoints <= 0 || s.MaxSVGBytes <= 0 {
		t.Errorf("SafeLimits has an unlimited field: %+v", s)
	}
	if got := New(WithLimits(Unlimited)).Limits(); got != (Limits{}) {
		t.Errorf("Unlimited = %+v", got)
	}
	l := SafeLimits()
	l.Timeout = time.Second
	if got := New(WithLimits(l)).Limits(); got != l {
		t.Errorf("WithLimits = %+v", got)
	}
	// The defaults stop the classic runaway scripts quickly enough to be
	// tested only with tighter values; here: the step limit.
	l.MaxSteps = 10_000
	_, err := New(WithLimits(l)).Eval(bg, "while true, end")
	var oe *Error
	if !errors.As(err, &oe) || oe.Kind != LimitError || !errors.Is(err, ErrStepLimit) {
		t.Errorf("step limit: %v", err)
	}
}

func TestNilAndZeroInterpreter(t *testing.T) {
	for name, ip := range map[string]*Interpreter{"nil": nil, "zero": {}} {
		t.Run(name, func(t *testing.T) {
			res, err := ip.Eval(bg, "x = 1")
			if !errors.Is(err, ErrNotInitialized) || res == nil || res.Err == nil {
				t.Errorf("Eval: %v %v", res, err)
			}
			if _, err := ip.EvalFile(bg, "nope.m"); !errors.Is(err, ErrNotInitialized) {
				t.Errorf("EvalFile: %v", err)
			}
			if _, err := ip.Call(bg, "sin", 1, 1.0); !errors.Is(err, ErrNotInitialized) {
				t.Errorf("Call: %v", err)
			}
			if br, err := ip.RunBlock(bg, "x = 1", BlockOptions{}); !errors.Is(err, ErrNotInitialized) || br == nil {
				t.Errorf("RunBlock: %v %v", br, err)
			}
			if err := ip.Set("x", 1); !errors.Is(err, ErrNotInitialized) {
				t.Errorf("Set: %v", err)
			}
			if err := ip.RegisterFunc("f", func() {}); !errors.Is(err, ErrNotInitialized) {
				t.Errorf("RegisterFunc: %v", err)
			}
			if _, err := ip.GetFloat("x"); !errors.Is(err, ErrNotInitialized) {
				t.Errorf("GetFloat: %v", err)
			}
			if v, ok := ip.Get("x"); v != nil || ok {
				t.Error("Get")
			}
			if !errors.Is(ip.PathError(), ErrNotInitialized) {
				t.Error("PathError")
			}
			ip.Delete("x")
			ip.Reset()
			ip.SetLimits(Limits{})
			ip.Register("f", nil)
			if ip.Vars() != nil || ip.Functions() != nil || ip.Figures() != nil || ip.HasFunction("sin") ||
				ip.Interp() != nil || ip.Resolver() != nil || ip.Interrupt() || ip.Limits() != (Limits{}) {
				t.Error("accessors of an uninitialised interpreter must return zero values")
			}
			if ip.Check("x = (") == nil || ip.HighlightHTML("x = 1") == "" {
				t.Error("Check / HighlightHTML should still work")
			}
		})
	}
	var f *Figure
	if _, err := f.SVG(); err == nil {
		t.Error("nil Figure.SVG")
	}
	if f.Model() != nil || f.Title() != "" {
		t.Error("nil Figure accessors")
	}
	if _, _, err := f.Encode(bg, FigureSVG, ThemeLight); err == nil {
		t.Error("nil Figure.Encode")
	}
}

func TestSetRejectsBadNames(t *testing.T) {
	in := New()
	for _, name := range []string{"", "1x", "a b", "a.b", "end", "if", "function", "while", "endfunction", "return", "x!"} {
		if err := in.Set(name, 1); err == nil {
			t.Errorf("Set(%q) succeeded", name)
		}
	}
	if len(in.Vars()) != 0 {
		t.Errorf("variables created: %v", in.Vars())
	}
	// words that are reserved only inside classdef are ordinary names
	for _, name := range []string{"x", "_y", "properties", "methods", "ans"} {
		if err := in.Set(name, 1); err != nil {
			t.Errorf("Set(%q): %v", name, err)
		}
	}
}

func TestCancelledContextRunsNothing(t *testing.T) {
	in := New()
	ctx, cancel := context.WithCancel(bg)
	cancel()
	res, err := in.Eval(ctx, "disp(1); x = 1;")
	var oe *Error
	if !errors.As(err, &oe) || oe.Kind != CancelledError || !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if _, ok := in.Get("x"); ok || res.Output != "" {
		t.Errorf("code ran under a cancelled context: %q", res.Output)
	}
	if _, err := in.Call(ctx, "sin", 1, 1.0); !errors.Is(err, context.Canceled) {
		t.Errorf("Call: %v", err)
	}
	if br, err := in.RunBlock(ctx, "disp(1)", BlockOptions{}); err != nil || br.Err == nil || br.Err.Kind != CancelledError {
		t.Errorf("RunBlock: %+v %v", br.Err, err)
	}
	mustEval(t, in, "x = 2;") // still usable
}

// TestCaptureIsLinear is the regression test for the quadratic string
// append of captured output (review P1-5).
func TestCaptureIsLinear(t *testing.T) {
	l := SafeLimits()
	l.MaxOutputBytes = 64 << 20
	in := New(WithLimits(l))
	start := time.Now()
	res := mustEval(t, in, "for i = 1:200000, x = 1, end")
	if want := strings.Repeat("x = 1\n", 200000); res.Output != want {
		t.Fatalf("Output has %d bytes, want %d", len(res.Output), len(want))
	}
	if len(res.Events) != 1 || res.Events[0].Text != res.Output {
		t.Errorf("%d events", len(res.Events))
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("capturing 200000 lines took %v", d)
	}
	if len(res.Values) != maxDisplayedValues {
		t.Errorf("%d values recorded, want the cap %d", len(res.Values), maxDisplayedValues)
	}
}

func TestEventLines(t *testing.T) {
	in := New()
	src := "disp('a')\n" + // 1
		"for i = 1:2\n  disp(i)\nend\n" + // 2-4
		"x = 5\n" + // 5
		"warning('careful')\n" + // 6
		"plot(1:3);\n" + // 7
		"title('t');\n" + // 8
		"disp('z')\n" + // 9
		"function f()\n  error('my:id', 'inner failure');\nend\n" + // 10-12
		"y = [1, ...\n 2];\n" + // 13-14
		"f();\n" // 15
	res, err := in.EvalNamed(bg, "nb", src)
	type ev struct {
		kind      EventKind
		line, end int
		text      string
	}
	var got []ev
	for _, e := range res.Events {
		text := e.Text
		if e.Kind == EventFigure {
			text = ""
		}
		got = append(got, ev{e.Kind, e.Line, e.EndLine, text})
	}
	want := []ev{
		{EventOutput, 1, 1, "a\n"},
		{EventOutput, 2, 4, "1\n2\n"},
		{EventOutput, 5, 5, "x = 5\n"},
		{EventWarning, 6, 6, "warning: careful\n"},
		{EventFigure, 8, 8, ""},
		{EventOutput, 9, 9, "z\n"},
		{EventError, 15, 15, "error: inner failure"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events:\n got %+v\nwant %+v", got, want)
	}
	var oe *Error
	if !errors.As(err, &oe) {
		t.Fatal(err)
	}
	if oe.Line != 15 || oe.EndLine != 15 || oe.Inner.Name != "f" || oe.Inner.Line != 11 || oe.Inner.File != "nb" {
		t.Errorf("error position: line %d-%d, inner %+v", oe.Line, oe.EndLine, oe.Inner)
	}
	if len(res.Figures) != 1 || res.Figures[0].Line != 8 || res.Figures[0].Title() != "t" {
		t.Errorf("figure: %+v", res.Figures)
	}
	// the event handler sees the same lines
	var lines []int
	in = New(WithEventHandler(func(e Event) { lines = append(lines, e.Line) }))
	mustEval(t, in, "disp(1)\n\ndisp(3)")
	if !reflect.DeepEqual(lines, []int{1, 3}) {
		t.Errorf("handler lines = %v", lines)
	}
	// a top-level error has itself as innermost frame
	_, err = in.Eval(bg, "a = 1;\nerror('top');")
	if !errors.As(err, &oe) || oe.Line != 2 || oe.Inner.Line != 2 || oe.Inner.Name != "" {
		t.Errorf("top-level error: %+v", oe)
	}
}

func TestValuesAndAns(t *testing.T) {
	in := New()
	res := mustEval(t, in, "x = 5\ny = 6;\nA = [1 2; 3 4]\n3 + 4\ndisp('text')\ns = 'hi'")
	type dv struct {
		name string
		line int
		text string
	}
	var got []dv
	for _, v := range res.Values {
		got = append(got, dv{v.Name, v.Line, v.Text})
	}
	want := []dv{
		{"x", 1, "x = 5\n"},
		{"A", 3, "A =\n\n   1   2\n   3   4\n\n"},
		{"ans", 4, "ans = 7\n"},
		{"s", 6, "s = hi\n"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("values:\n got %#v\nwant %#v", got, want)
	}
	if f, err := ToFloat64(res.Values[0].Value); err != nil || f != 5 {
		t.Errorf("value of x: %v %v", f, err)
	}
	if _, _, m, err := ToMatrix(res.Values[1].Value); err != nil || m[1][0] != 3 {
		t.Errorf("value of A: %v %v", m, err)
	}
	if f, err := ToFloat64(res.Ans); err != nil || f != 7 {
		t.Errorf("Ans = %v %v", res.Ans, err)
	}
	// ans not assigned by this evaluation: nil
	if res := mustEval(t, in, "z = 1;"); res.Ans != nil || res.Values != nil {
		t.Errorf("Ans = %v, Values = %v", res.Ans, res.Values)
	}
	// suppressed expression still sets Ans
	if res := mustEval(t, in, "10 * 2;"); res.Ans == nil || len(res.Values) != 0 {
		t.Errorf("suppressed ans: %v", res.Ans)
	}
	// a displayed value followed by printed text in the same statement
	res = mustEval(t, in, "for k = 1:2, q = k, disp('after'), end")
	if len(res.Values) != 2 || res.Values[0].Name != "q" || !strings.HasPrefix(res.Values[0].Text, "q = 1\n") {
		t.Errorf("values in a loop: %+v", res.Values)
	}
	if res.Values[0].Text != "q = 1\n" {
		t.Logf("NOTE: display text includes following output (no display-done hook): %q", res.Values[0].Text)
	}
}

// TestInterrupt must be run with -race: Interrupt is the one method that
// may be called from another goroutine.
func TestInterrupt(t *testing.T) {
	in := New(WithLimits(Unlimited))
	if in.Interrupt() {
		t.Error("Interrupt with nothing running reported true")
	}
	for round := 0; round < 3; round++ {
		var wg sync.WaitGroup
		started := make(chan struct{})
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-started
			deadline := time.Now().Add(10 * time.Second)
			for !in.Interrupt() && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
		}()
		close(started)
		start := time.Now()
		res, err := in.Eval(bg, "n = 0;\nwhile true, n = n + 1; end")
		wg.Wait()
		var oe *Error
		if !errors.As(err, &oe) || oe.Kind != CancelledError || !errors.Is(err, ErrInterrupted) || !errors.Is(err, context.Canceled) {
			t.Fatalf("round %d: err = %v", round, err)
		}
		if oe.Line != 2 || res.Err != oe {
			t.Errorf("interrupt position: line %d", oe.Line)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("interrupt took %v", d)
		}
		// the workspace keeps its state and the interpreter stays usable
		n, err := in.GetFloat("n")
		if err != nil || n <= 0 {
			t.Errorf("n = %v, %v", n, err)
		}
		if res := mustEval(t, in, "disp(1 + 1)"); res.Output != "2\n" {
			t.Errorf("after interrupt: %q", res.Output)
		}
		if in.Interrupt() {
			t.Error("Interrupt after the run reported true")
		}
	}
	// the script cannot catch the interrupt
	go func() {
		for !in.Interrupt() {
			time.Sleep(time.Millisecond)
		}
	}()
	res, err := in.Eval(bg, "try, while true, end, catch, disp('caught'), end")
	if !errors.Is(err, ErrInterrupted) || strings.Contains(res.Output, "caught") {
		t.Errorf("interrupt was caught by the script: %v %q", err, res.Output)
	}
	// RunBlock and Call are interruptible too
	go func() {
		for !in.Interrupt() {
			time.Sleep(time.Millisecond)
		}
	}()
	br, err := in.RunBlock(bg, "disp('start')\nwhile true, end", BlockOptions{})
	if err != nil || br.Err == nil || !errors.Is(br.Err, ErrInterrupted) || br.Text != "start\nerror: interrupted\n" {
		t.Errorf("RunBlock interrupt: %v %+v %q", err, br.Err, br.Text)
	}
	mustEval(t, in, "function spin(), while true, end, end")
	go func() {
		for !in.Interrupt() {
			time.Sleep(time.Millisecond)
		}
	}()
	if _, err := in.Call(bg, "spin", 0); !errors.Is(err, ErrInterrupted) {
		t.Errorf("Call interrupt: %v", err)
	}
}

func TestMemoryLimit(t *testing.T) {
	l := SafeLimits()
	l.MaxBytes = 8 << 20
	in := New(WithLimits(l))
	for _, src := range []string{
		"x = zeros(4000);",                      // 128 MB
		"x = ones(3000, 1) * ones(1, 3000);",    // 72 MB product
		"x = []; x(5e6) = 1;",                   // growth by indexing
		"s = 'a'; while true, s = [s s]; end",   // doubling string
		"c = cell(2000);",                       // cell storage
		"x = 1:1e7; y = x + 1;",                 // range arithmetic
		"x = rand(2000);",                       // generator
		"x = repmat('a', 3000, 3000);",          // char storage
		"x = zeros(1e5);",                       // far beyond any budget
		"x = eye(1e6);",                         //
		"a = zeros(700); b = a; c = [a; b; a];", // concatenation over the budget
	} {
		_, err := in.Eval(bg, src)
		var oe *Error
		if !errors.As(err, &oe) {
			t.Errorf("%s: no error under an 8 MB budget", src)
			in.Reset()
			continue
		}
		if !strings.Contains(oe.Message, "out of memory") && oe.Kind != LimitError {
			t.Errorf("%s: unexpected error %v (kind %v)", src, err, oe.Kind)
		}
		in.Reset()
	}
	// a modest computation fits
	if res := mustEval(t, in, "x = zeros(100); disp(sum(x(:)))"); res.Output != "0\n" {
		t.Errorf("Output = %q", res.Output)
	}
}

func TestFigureLimits(t *testing.T) {
	l := SafeLimits()
	l.MaxFigures = 3
	l.MaxPlotPoints = 1000
	in := New(WithLimits(l))
	if _, err := in.Eval(bg, "for i = 1:10, figure; end"); err == nil {
		t.Error("MaxFigures not enforced")
	}
	if n := len(in.Figures()); n > 3 {
		t.Errorf("%d figures open", n)
	}
	in.Reset()
	if _, err := in.Eval(bg, "plot(1:5000, 1:5000, 'o');"); err == nil {
		t.Error("MaxPlotPoints not enforced")
	}
	in.Reset()
	res := mustEval(t, in, "plot(1:500);")
	if len(res.Figures) != 1 {
		t.Fatalf("figures: %d", len(res.Figures))
	}
}

func TestSVGLimits(t *testing.T) {
	l := SafeLimits()
	l.MaxSVGBytes = 20_000
	in := New(WithLimits(l))
	res := mustEval(t, in, "plot(rand(1, 2000), 'o');")
	fig := res.Figures[0]
	if _, err := fig.SVG(); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("SVG over the limit: %v", err)
	}
	var buf bytes.Buffer
	if err := fig.WriteSVG(&buf); !errors.Is(err, ErrFigureTooLarge) || buf.Len() > 20_000 {
		t.Errorf("WriteSVG over the limit: %v, wrote %d bytes", err, buf.Len())
	}
	if _, _, err := fig.Encode(bg, FigureSVG, ThemeLight); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("Encode over the limit: %v", err)
	}
	// the per-call option overrides the recorded limit
	svg, err := fig.SVG(SVGMaxBytes(0))
	if err != nil || len(svg) <= 20_000 || !strings.HasSuffix(strings.TrimSpace(svg), "</svg>") {
		t.Errorf("SVGMaxBytes(0): %d bytes, %v", len(svg), err)
	}
	if _, err := fig.SVG(SVGMaxBytes(100)); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("SVGMaxBytes(100): %v", err)
	}
	// Interpreter.Figures snapshots carry the limit too
	if _, err := in.Figures()[0].SVG(); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("Figures()[0].SVG: %v", err)
	}
	// context
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if _, err := fig.SVGContext(ctx, SVGMaxBytes(0)); !errors.Is(err, context.Canceled) {
		t.Errorf("SVGContext cancelled: %v", err)
	}
	ctx, cancel = context.WithTimeout(bg, time.Nanosecond)
	defer cancel()
	time.Sleep(time.Millisecond)
	if err := fig.WriteSVGContext(ctx, &buf, SVGMaxBytes(0)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("WriteSVGContext deadline: %v", err)
	}
	// RunBlock reports the figure as a host-side error and keeps the text
	br, err := in.RunBlock(bg, "disp('ok'); plot(rand(1, 2000), 'o');", BlockOptions{})
	if !errors.Is(err, ErrFigureTooLarge) || br.Text != "ok\n" || len(br.Figures) != 0 || br.Err != nil {
		t.Errorf("RunBlock: %v %q %d", err, br.Text, len(br.Figures))
	}
}

// TestSnapshotsBounded: a script that redraws and prints in a loop must
// not accumulate one figure snapshot per iteration.
func TestSnapshotsBounded(t *testing.T) {
	l := SafeLimits()
	l.MaxFigures = 2
	in := New(WithLimits(l))
	res := mustEval(t, in, "for i = 1:300, plot(1:i+1); disp(i); end")
	n := 0
	for _, ev := range res.Events {
		if ev.Kind == EventFigure {
			n++
			if ev.Figure == nil {
				t.Fatal("dropped snapshot left in Events")
			}
		}
	}
	if n == 0 || n > in.snapshotCap() {
		t.Errorf("%d figure snapshots kept, cap %d", n, in.snapshotCap())
	}
	if len(res.Figures) != 1 || !res.Events[len(res.Events)-2].Final && !res.Events[len(res.Events)-1].Final {
		t.Errorf("final figure missing: %d figures", len(res.Figures))
	}
	if tl := res.Timeline(); len(tl) != 2 || tl[1].Kind != EventOutput {
		// the last snapshot precedes the last line of output
		t.Logf("timeline has %d entries", len(tl))
	}
}

func TestConversions(t *testing.T) {
	in := New()
	// lossless 64-bit integers
	mustEval(t, in, "big = intmax('uint64'); neg = intmin('int64'); v = int64([1 2; 3 9007199254740993]); u8 = uint8(200);")
	get := func(name string) Value {
		v, ok := in.Get(name)
		if !ok {
			t.Fatalf("no variable %s", name)
		}
		return v
	}
	if got := ToGo(get("big")); got != uint64(math.MaxUint64) {
		t.Errorf("uint64 max -> %#v", got)
	}
	if got := ToGo(get("neg")); got != int64(math.MinInt64) {
		t.Errorf("int64 min -> %#v", got)
	}
	if got := ToGo(get("v")); !reflect.DeepEqual(got, [][]int64{{1, 2}, {3, 9007199254740993}}) {
		t.Errorf("int64 matrix -> %#v", got)
	}
	if got := ToGo(get("u8")); got != 200.0 {
		t.Errorf("uint8 -> %#v", got)
	}
	// FromGo: the Go types a host naturally has
	for _, tc := range []struct {
		name string
		in   any
		expr string // must evaluate to true for variable x
	}{
		{"[]int32", []int32{1, 2, 3}, "isequal(x, [1 2 3]) && isa(x, 'double')"},
		{"[]int64", []int64{-1, 5}, "isequal(x, [-1 5]) && isa(x, 'double')"},
		{"[]uint16", []uint16{7}, "isequal(x, 7)"},
		{"[]float32", []float32{0.5, 2}, "isequal(x, [0.5 2])"},
		{"[][]int", [][]int{{1, 2, 3}, {4, 5, 6}}, "isequal(x, [1 2 3; 4 5 6])"},
		{"[][]float32", [][]float32{{1}, {2}}, "isequal(x, [1; 2])"},
		{"[3]int", [3]int{1, 2, 3}, "isequal(x, [1 2 3])"},
		{"[]byte", []byte("hi"), "isa(x, 'uint8') && isequal(x, uint8([104 105]))"},
		{"map[string]float64", map[string]float64{"b": 2, "a": 1}, "isstruct(x) && x.a == 1 && x.b == 2 && isequal(fieldnames(x), {'a'; 'b'})"},
		{"map[string][]int", map[string][]int{"v": {1, 2}}, "isequal(x.v, [1 2])"},
		{"map[string]string", map[string]string{"s": "t"}, "strcmp(x.s, 't')"},
		{"map[float64]any", map[float64]any{2: "two", 1: 1.5}, "isobject(x) && x.Count == 2 && strcmp(x(2), 'two') && x(1) == 1.5"},
		{"map[int]string", map[int]string{3: "c"}, "strcmp(class(x), 'containers.Map') && strcmp(x(3), 'c')"},
		{"[]map[string]any", []map[string]any{{"a": 1}, {"a": 2}}, "iscell(x) && x{2}.a == 2"},
		{"nested []any", []any{[]any{1, "a"}, nil}, "iscell(x{1}) && isempty(x{2})"},
		{"int64", int64(1) << 40, "x == 2^40"},
		{"Int64Array", Int64Array([]int64{math.MaxInt64}), "isa(x, 'int64') && x == intmax('int64')"},
		{"Uint64Array", Uint64Array([]uint64{math.MaxUint64, 1}), "isa(x, 'uint64') && x(1) == intmax('uint64') && numel(x) == 2"},
	} {
		if err := in.Set("x", tc.in); err != nil {
			t.Errorf("%s: Set: %v", tc.name, err)
			continue
		}
		res, err := in.Eval(bg, "ok = "+tc.expr+";")
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		_ = res
		if ok, err := in.GetBool("ok"); err != nil || !ok {
			t.Errorf("%s: %s is false (x = %s)", tc.name, tc.expr, Format(get("x")))
		}
	}
	for _, bad := range []any{make(chan int), struct{ A int }{1}, map[string]any{"not valid": 1}, [][]int{{1, 2}, {3}}, map[bool]int{true: 1}} {
		if _, err := FromGo(bad); err == nil {
			t.Errorf("FromGo(%T) succeeded", bad)
		}
	}

	// containers.Map
	m, err := ContainerMap(map[string]any{"one": 1, "two words": []float64{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	in.Set("m", m)
	mustEval(t, in, "k = keys(m); n = m.Count; w = m('two words'); m('three') = 3;")
	if n, _ := in.GetFloat("n"); n != 2 {
		t.Errorf("Count = %v", n)
	}
	back := ToGo(get("m"))
	if mm, ok := back.(map[string]any); !ok || len(mm) != 3 || mm["one"] != 1.0 || !reflect.DeepEqual(mm["two words"], []float64{1, 2}) {
		t.Errorf("ToGo(containers.Map) = %#v", back)
	}
	mustEval(t, in, "nm = containers.Map('KeyType', 'double', 'ValueType', 'any'); nm(3) = 'x'; nm(1.5) = [1 2];")
	if mm, ok := ToGo(get("nm")).(map[float64]any); !ok || mm[3] != "x" || !reflect.DeepEqual(mm[1.5], []float64{1, 2}) {
		t.Errorf("numeric-key map = %#v", ToGo(get("nm")))
	}
	if _, err := ContainerMap(5); err == nil {
		t.Error("ContainerMap(5) succeeded")
	}
	if _, err := ContainerMap(map[bool]int{}); err == nil {
		t.Error("ContainerMap(map[bool]int) succeeded")
	}

	// NewMatrix validates
	if _, err := NewMatrix(2, 2, []float64{1}); err == nil {
		t.Error("NewMatrix with a short slice succeeded")
	}
	if _, err := NewMatrix(-1, 2, nil); err == nil {
		t.Error("NewMatrix with a negative size succeeded")
	}
	if _, err := NewMatrix(math.MaxInt, math.MaxInt, nil); err == nil {
		t.Error("NewMatrix with an overflowing size succeeded")
	}
	data := []float64{1, 2, 3, 4, 5, 6}
	mv, err := NewMatrix(2, 3, data)
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 99 // the matrix owns a copy
	in.Set("M", mv)
	if rows, err := in.GetMatrix("M"); err != nil || !reflect.DeepEqual(rows, [][]float64{{1, 3, 5}, {2, 4, 6}}) {
		t.Errorf("GetMatrix = %v, %v", rows, err)
	}
	if v, err := NewMatrix(0, 3, nil); err != nil || !reflect.DeepEqual(v.Dims(), []int{0, 3}) {
		t.Errorf("NewMatrix(0, 3) = %v, %v", v, err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("Matrix with a wrong length did not panic")
			}
		}()
		Matrix(2, 2, []float64{1})
	}()

	// typed getters
	mustEval(t, in, "f = 2.5; s = 'text'; b = true; vec = [1 2 3]; c = {1};")
	if f, err := in.GetFloat("f"); err != nil || f != 2.5 {
		t.Errorf("GetFloat = %v, %v", f, err)
	}
	if s, err := in.GetString("s"); err != nil || s != "text" {
		t.Errorf("GetString = %q, %v", s, err)
	}
	if b, err := in.GetBool("b"); err != nil || !b {
		t.Errorf("GetBool = %v, %v", b, err)
	}
	if xs, err := in.GetFloats("vec"); err != nil || !reflect.DeepEqual(xs, []float64{1, 2, 3}) {
		t.Errorf("GetFloats = %v, %v", xs, err)
	}
	for _, name := range []string{"missing", "vec", "s2", "c"} {
		if _, err := in.GetFloat(name); err == nil {
			t.Errorf("GetFloat(%s) succeeded", name)
		}
	}
	if _, err := in.GetString("f"); err == nil {
		t.Error("GetString of a number succeeded")
	}
	if _, err := in.GetBool("vec"); err == nil {
		t.Error("GetBool of a vector succeeded")
	}
	if _, err := in.GetMatrix("c"); err == nil {
		t.Error("GetMatrix of a cell succeeded")
	}
}

// TestSharedValuesDoNotExplode: converting or formatting a value in which
// one cell is referenced exponentially often must cost its size in
// memory, not its size when written out (review P0-3, host side).
func TestSharedValuesDoNotExplode(t *testing.T) {
	in := New()
	mustEval(t, in, "x = 1; for i = 1:40, x = {x, x}; end")
	x, _ := in.Get("x")
	done := make(chan any, 1)
	go func() { done <- ToGo(x) }()
	select {
	case got := <-done:
		if pair, ok := got.([]any); !ok || len(pair) != 2 {
			t.Errorf("ToGo = %T", got)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("ToGo of a shared value did not finish")
	}
	// deep nesting is cut off instead of overflowing the stack
	l := SafeLimits()
	l.MaxSteps = 0
	in = New(WithLimits(l))
	mustEval(t, in, "c = 1; for i = 1:50000, c = {c}; end")
	c, _ := in.Get("c")
	if ToGo(c) == nil {
		t.Error("ToGo of a deep value")
	}
	var deep any = 1
	for i := 0; i < 5000; i++ {
		deep = []any{deep}
	}
	if _, err := FromGo(deep); err == nil {
		t.Error("FromGo of a 5000-level value succeeded")
	}
}

// TestDeterminism runs every example script twice in fresh interpreters
// and compares the output and the SVG bytes of the figures.
func TestDeterminism(t *testing.T) {
	files, _ := filepath.Glob("examples/scripts/*.m")
	more, _ := filepath.Glob("examples/plots/*.m")
	files = append(files, more...)
	if len(files) < 10 {
		t.Fatalf("only %d example scripts found", len(files))
	}
	run := func(file string) (string, [][]byte) {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		in := New()
		br, err := in.RunBlock(bg, string(src), BlockOptions{Name: filepath.Base(file), Markdown: true})
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if br.Err != nil {
			t.Errorf("%s: %v", file, br.Err)
		}
		var figs [][]byte
		for _, f := range br.Figures {
			figs = append(figs, f.Data)
		}
		return br.Text + "\x00" + br.Markdown, figs
	}
	for _, file := range files {
		out1, figs1 := run(file)
		out2, figs2 := run(file)
		if out1 != out2 {
			t.Errorf("%s: output differs between two runs", file)
		}
		if len(figs1) != len(figs2) {
			t.Errorf("%s: %d and %d figures", file, len(figs1), len(figs2))
			continue
		}
		for i := range figs1 {
			if !bytes.Equal(figs1[i], figs2[i]) {
				t.Errorf("%s: figure %d differs between two runs", file, i+1)
			}
		}
	}
	// random numbers: fixed default seed, WithSeed, WithRandomSeed
	const src = "x = rand(1, 3); y = randn(); z = randi(100); p = randperm(5); printf('%.15g ', x, y, z, p);"
	a := mustEval(t, New(), src).Output
	if b := mustEval(t, New(), src).Output; a != b {
		t.Errorf("default seed is not fixed:\n%s\n%s", a, b)
	}
	if b := mustEval(t, New(WithSeed(DefaultSeed)), src).Output; a != b {
		t.Error("WithSeed(DefaultSeed) differs from the default")
	}
	if b := mustEval(t, New(WithSeed(7)), src).Output; a == b {
		t.Error("WithSeed(7) equals the default sequence")
	}
	r1 := mustEval(t, New(WithRandomSeed()), src).Output
	r2 := mustEval(t, New(WithRandomSeed()), src).Output
	if r1 == r2 || r1 == a {
		t.Error("WithRandomSeed gave a repeated sequence")
	}
	in := New()
	first := mustEval(t, in, src).Output
	in.Reset()
	if again := mustEval(t, in, src).Output; again != first {
		t.Error("Reset does not re-seed")
	}
}

// TestHighlightSanitizes: review P2-8, invalid UTF-8 and control bytes
// must not pass through HighlightHTML / HighlightANSI.
func TestHighlightSanitizes(t *testing.T) {
	src := "x = 'a\xffb';\x00 % c\x1b[31m\x07\ny\t= 2;\r\n"
	html := HighlightHTML(src)
	if strings.ContainsAny(html, "\x00\x1b\x07") || !utf8.ValidString(html) || !strings.Contains(html, "\t") {
		t.Errorf("HighlightHTML passed raw bytes through: %q", html)
	}
	if !strings.Contains(html, "a�b") {
		t.Errorf("invalid UTF-8 not replaced: %q", html)
	}
	ansi := HighlightANSI("disp(1) % \x1b]0;title\x07 \x9b31m")
	if strings.Contains(ansi, "\x1b]0;") || strings.Contains(ansi, "\x07") || strings.Contains(ansi, "\u009b") {
		t.Errorf("HighlightANSI passed an escape sequence of the source through: %q", ansi)
	}
	// clean source is untouched (same string, no copy needed)
	const clean = "x = [1, 2];\n% café\n"
	if printable(clean) != clean || !strings.Contains(HighlightHTML(clean), "café") {
		t.Error("clean source changed")
	}
	// Tokens stays exact
	spans := Tokens(src)
	if spans[len(spans)-1].End != len(src) {
		t.Error("Tokens must cover the source exactly")
	}
}
