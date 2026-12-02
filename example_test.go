package goctave_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gdey/goctave"
)

// Run a script and collect what it prints.
func Example() {
	in := goctave.New()
	res, err := in.Eval(context.Background(), `
		name = 'world';
		printf("hello, %s\n", name);
		x = [1 2 3] * 2
	`)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Print(res.Output)
	// Output:
	// hello, world
	// x =
	//
	//    2   4   6
	//
}

// The workspace persists between Eval calls; Go values go in with Set and
// come out with Get.
func Example_variables() {
	in := goctave.New()
	ctx := context.Background()

	in.Set("prices", []float64{9.5, 20, 4.25})
	in.Set("opts", map[string]any{"vat": 0.2, "currency": "EUR"})

	in.Eval(ctx, `total = 0; for p = prices, total = total + p; end`)
	in.Eval(ctx, `gross = total * (1 + opts.vat); label = [opts.currency ' total'];`)

	gross, _ := in.Get("gross")
	label, _ := in.Get("label")
	g, _ := goctave.ToFloat64(gross)
	l, _ := goctave.ToString(label)
	fmt.Printf("%s: %.2f\n", l, g)

	// ToGo converts any value to its natural Go form; Format gives
	// Octave's display text.
	in.Eval(ctx, `m = [1 2; 3 4]; s = struct('id', 7, 'tags', {{'a', 'b'}});`)
	m, _ := in.Get("m")
	s, _ := in.Get("s")
	fmt.Println(goctave.ToGo(m))
	fmt.Println(goctave.ToGo(s))
	fmt.Println(goctave.Format(m))
	fmt.Println(in.Vars())
	// Output:
	// EUR total: 40.50
	// [[1 2] [3 4]]
	// map[id:7 tags:[a b]]
	//    1   2
	//    3   4
	// [gross label m opts p prices s total]
}

// Eval returns the partial result together with the error. The error is
// always a *goctave.Error; its Kind tells script mistakes from limits.
func Example_errorHandling() {
	in := goctave.New()
	res, err := in.Eval(context.Background(), `
disp('step 1')
function check(v)
  if v < 0
    error('Demo:negative', 'value %d is negative', v);
  end
end
check(-5)
disp('never reached')
`)
	fmt.Print(res.Output)

	var oe *goctave.Error
	if errors.As(err, &oe) {
		fmt.Println(oe)               // what Octave would print
		fmt.Println(oe.Kind)          // runtime, parse, limit, cancelled or internal
		fmt.Println(oe.Identifier)    // the Octave error identifier
		fmt.Println("line", oe.Line)  // top-level statement that failed
		for _, fr := range oe.Stack { // innermost frame first
			fmt.Printf("  in %q at line %d\n", fr.Name, fr.Line)
		}
	}

	// Syntax errors are reported before anything runs.
	res, err = in.Eval(context.Background(), "disp('x')\ny = (1 + ;")
	if errors.As(err, &oe) && oe.Kind == goctave.ParseError {
		d := res.Diagnostics[0]
		fmt.Printf("syntax error at %d:%d, output %q\n", d.Line, d.Col, res.Output)
	}
	// Output:
	// step 1
	// error: value -5 is negative
	// runtime
	// Demo:negative
	// line 8
	//   in "check" at line 5
	//   in "" at line 8
	// syntax error at 2:10, output ""
}

// Go functions become Octave functions. RegisterFunc converts arguments
// and results by reflection; Register gives full control.
func Example_hostFunction() {
	in := goctave.New()

	in.RegisterFunc("shout", func(s string, times int) string {
		return strings.TrimSpace(strings.Repeat(strings.ToUpper(s)+"! ", times))
	})
	in.RegisterFunc("lookup", func(key string) (float64, error) {
		stock := map[string]float64{"apples": 12, "pears": 0}
		n, ok := stock[key]
		if !ok {
			return 0, fmt.Errorf("unknown item %q", key)
		}
		return n, nil
	})
	in.Register("minmax", func(c *goctave.Call) ([]goctave.Value, error) {
		xs, err := c.Floats(0)
		if err != nil || len(xs) == 0 {
			return nil, c.Errorf("X must be a non-empty real array")
		}
		lo, hi := xs[0], xs[0]
		for _, x := range xs {
			lo, hi = min(lo, x), max(hi, x)
		}
		vlo, _ := goctave.FromGo(lo)
		vhi, _ := goctave.FromGo(hi)
		return []goctave.Value{vlo, vhi}, nil
	})

	res, err := in.Eval(context.Background(), `
		disp(shout('hey', 2))
		printf("%d apples\n", lookup('apples'));
		[lo, hi] = minmax([3 9 -2 5]);
		printf("%d..%d\n", lo, hi);
		lookup('kiwis')
	`)
	fmt.Print(res.Output)
	fmt.Println(err)

	// Octave functions can be called from Go as well.
	in.Eval(context.Background(), "function r = cube(x), r = x^3; end")
	out, _ := in.Call(context.Background(), "cube", 1, 3)
	fmt.Println(goctave.ToGo(out[0]))
	// Output:
	// HEY! HEY!
	// 12 apples
	// -2..9
	// error: lookup: unknown item "kiwis"
	// 27
}

// Highlighting is lexical and independent of evaluation.
func Example_highlighting() {
	src := "y = sqrt(2); % root\n"
	fmt.Println(goctave.HighlightHTML(src, goctave.HighlightFragment()))
	for _, t := range goctave.Tokens(src) {
		if t.Class != "whitespace" {
			fmt.Printf("%-11s %q\n", t.Class, t.Text)
		}
	}
	// Output:
	// <span class="oct-identifier">y</span> <span class="oct-operator">=</span> <span class="oct-function">sqrt</span><span class="oct-punctuation">(</span><span class="oct-number">2</span><span class="oct-punctuation">);</span> <span class="oct-comment">% root</span>
	//
	// identifier  "y"
	// operator    "="
	// function    "sqrt"
	// punctuation "("
	// number      "2"
	// punctuation ");"
	// comment     "% root"
}

// Untrusted scripts are bounded with Limits and the context.
func Example_timeout() {
	in := goctave.New(goctave.WithLimits(goctave.Limits{
		Timeout:        100 * time.Millisecond,
		MaxSteps:       50_000_000,
		MaxOutputBytes: 1 << 20,
	}))
	res, err := in.Eval(context.Background(), `
		disp('working...')
		while true
		end
	`)
	fmt.Print(res.Output)
	var oe *goctave.Error
	if errors.As(err, &oe) {
		fmt.Println(oe.Kind, errors.Is(err, context.DeadlineExceeded))
	}

	// A step limit is deterministic and independent of machine speed.
	in.SetLimits(goctave.Limits{MaxSteps: 10_000})
	_, err = in.Eval(context.Background(), "k = 0; while true, k++; end")
	fmt.Println(errors.Is(err, goctave.ErrStepLimit))
	// Output:
	// working...
	// cancelled true
	// true
}

// Events give output and figures in the order they were produced, for
// notebook-style display. (A host function stands in for a plot command
// to keep the example short; plot() behaves the same way.)
func Example_events() {
	in := goctave.New()
	in.Register("mark", func(c *goctave.Call) ([]goctave.Value, error) {
		c.Interp.Plots().Gca() // touching the current axes marks its figure as changed
		return nil, nil
	})
	res, _ := in.Eval(context.Background(), `
		disp('before')
		mark();
		disp('after')
		warning('careful');
	`)
	for _, ev := range res.Events {
		switch ev.Kind {
		case goctave.EventFigure:
			svg, _ := ev.Figure.SVG(goctave.SVGTheme(goctave.ThemeDark))
			fmt.Printf("figure %d (%v, final=%v)\n", ev.Figure.Number, strings.HasPrefix(svg, "<svg"), ev.Final)
		default:
			fmt.Printf("%s: %q\n", ev.Kind, ev.Text)
		}
	}
	// Output:
	// output: "before\n"
	// figure 1 (true, final=true)
	// output: "after\n"
	// warning: "warning: careful\n"
}
