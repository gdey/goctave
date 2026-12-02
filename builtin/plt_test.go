package builtin_test

import (
	"context"
	"encoding/xml"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/gdey/goctave/builtin"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/plot"
	"github.com/gdey/goctave/plot/svg"
)

// pltRun evaluates src in a fresh interpreter and fails the test on error.
func pltRun(t *testing.T, src string) *interp.Interp {
	t.Helper()
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "test", src); err != nil {
		t.Fatalf("unexpected error: %v\nsource:\n%s\noutput: %q", err, src, out.String())
	}
	pltRenderAll(t, in)
	return in
}

// pltRenderAll renders every open figure and checks the SVG is well-formed
// XML.
func pltRenderAll(t *testing.T, in *interp.Interp) {
	t.Helper()
	for _, f := range in.Plots().Figures() {
		s, err := svg.RenderString(f, svg.Options{})
		if err != nil {
			t.Fatalf("figure %d: render: %v", f.Number, err)
		}
		pltCheckXML(t, s)
	}
}

func pltCheckXML(t *testing.T, s string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(s))
	n := 0
	for {
		_, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("SVG is not well-formed XML: %v", err)
		}
		n++
	}
	if n < 3 || !strings.Contains(s, "<svg") {
		t.Fatalf("SVG output looks empty: %q", s)
	}
}

// pltAx returns the current axes of the current figure without creating
// anything.
func pltAx(t *testing.T, in *interp.Interp) *plot.Axes {
	t.Helper()
	f := in.Plots().CurrentFigure()
	if f == nil || f.Current == nil {
		t.Fatalf("no current axes")
	}
	return f.Current
}

func pltLines(ax *plot.Axes) []*plot.Line {
	var out []*plot.Line
	for _, o := range ax.Objects {
		if l, ok := o.(*plot.Line); ok {
			out = append(out, l)
		}
	}
	return out
}

func pltEq(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-12 && !(math.IsNaN(a[i]) && math.IsNaN(b[i])) {
			return false
		}
	}
	return true
}

func pltHex(t *testing.T, p plot.Paint) string {
	t.Helper()
	c, ok := p.Or(plot.Black)
	if !ok {
		return "none"
	}
	return c.Hex()
}

// pltErrOf evaluates src and returns the error message ("" if none).
func pltErrOf(src string) string {
	in, _ := newInterp()
	err := in.EvalString(context.Background(), "test", src)
	if err == nil {
		return ""
	}
	msg := err.Error()
	if e, ok := err.(*interp.Error); ok {
		msg = e.Message
	}
	return msg
}

func TestPltPlotForms(t *testing.T) {
	order := plot.DefaultColorOrder()
	tests := []struct {
		name, src string
		n         int
		x, y      [][]float64 // per line; nil entries are not checked
	}{
		{"y only", "plot([3 1 2]);", 1, [][]float64{{1, 2, 3}}, [][]float64{{3, 1, 2}}},
		{"column y", "plot([3; 1; 2]);", 1, [][]float64{{1, 2, 3}}, [][]float64{{3, 1, 2}}},
		{"x y", "plot([0 1 2], [5 6 7]);", 1, [][]float64{{0, 1, 2}}, [][]float64{{5, 6, 7}}},
		{"row x column y", "plot([0 1 2], [5; 6; 7]);", 1, [][]float64{{0, 1, 2}}, [][]float64{{5, 6, 7}}},
		{"x y fmt", "plot([0 1], [1 2], 'r--');", 1, nil, nil},
		{"two triples", "plot([0 1], [1 2], 'r', [0 1], [3 4], 'b');", 2,
			[][]float64{{0, 1}, {0, 1}}, [][]float64{{1, 2}, {3, 4}}},
		{"pairs without fmt", "plot([0 1], [1 2], [5 6], [3 4]);", 2,
			[][]float64{{0, 1}, {5, 6}}, [][]float64{{1, 2}, {3, 4}}},
		{"matrix y columns", "plot([1 2; 3 4; 5 6]);", 2,
			[][]float64{{1, 2, 3}, {1, 2, 3}}, [][]float64{{1, 3, 5}, {2, 4, 6}}},
		{"x vector matrix y columns", "plot([10 20 30], [1 2; 3 4; 5 6]);", 2,
			[][]float64{{10, 20, 30}, {10, 20, 30}}, [][]float64{{1, 3, 5}, {2, 4, 6}}},
		{"x vector matrix y rows", "plot([10 20 30], [1 2 3; 4 5 6]);", 2,
			[][]float64{{10, 20, 30}, {10, 20, 30}}, [][]float64{{1, 2, 3}, {4, 5, 6}}},
		{"matrix x vector y", "plot([1 2; 3 4; 5 6], [7 8 9]);", 2,
			[][]float64{{1, 3, 5}, {2, 4, 6}}, [][]float64{{7, 8, 9}, {7, 8, 9}}},
		{"matrix matrix", "plot([1 2; 3 4], [5 6; 7 8]);", 2,
			[][]float64{{1, 3}, {2, 4}}, [][]float64{{5, 7}, {6, 8}}},
		{"complex", "plot([1+2i, 3+4i, 5-1i]);", 1, [][]float64{{1, 3, 5}}, [][]float64{{2, 4, -1}}},
		{"scalar point", "plot(2, 3, 'o');", 1, [][]float64{{2}}, [][]float64{{3}}},
		{"NaN kept", "plot([1 NaN 3]);", 1, nil, [][]float64{{1, math.NaN(), 3}}},
		{"int and logical data", "plot(int32([1 2 3]), [true false true]);", 1,
			[][]float64{{1, 2, 3}}, [][]float64{{1, 0, 1}}},
		{"empty", "plot([], []);", 1, [][]float64{{}}, [][]float64{{}}},
		{"props at end", "plot([0 1], [1 2], 'LineWidth', 3, 'Color', [0 1 0]);", 1, nil, nil},
		{"fmt then props", "plot([0 1], [1 2], 'k:', 'linewidth', 2);", 1, nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := pltRun(t, tc.src)
			ls := pltLines(pltAx(t, in))
			if len(ls) != tc.n {
				t.Fatalf("got %d lines, want %d", len(ls), tc.n)
			}
			for i, l := range ls {
				if tc.x != nil && !pltEq(l.X, tc.x[i]) {
					t.Errorf("line %d: x = %v, want %v", i, l.X, tc.x[i])
				}
				if tc.y != nil && !pltEq(l.Y, tc.y[i]) {
					t.Errorf("line %d: y = %v, want %v", i, l.Y, tc.y[i])
				}
				if tc.name == "matrix y columns" && pltHex(t, l.Color) != order[i].Hex() {
					t.Errorf("line %d: colour %s, want %s", i, pltHex(t, l.Color), order[i].Hex())
				}
			}
		})
	}
}

func TestPltLineStyles(t *testing.T) {
	in := pltRun(t, `
h = plot([0 1], [1 2], 'r--o', [0 1], [2 3], 'g', [0 1], [3 4], 'x', [0 1], [4 5], ':k');
h2 = h(2);
`)
	ls := pltLines(pltAx(t, in))
	if len(ls) != 4 {
		t.Fatalf("got %d lines", len(ls))
	}
	if pltHex(t, ls[0].Color) != "#ff0000" || ls[0].LineStyle != plot.DashedLine || ls[0].Marker != "o" {
		t.Errorf("line 1: %+v", ls[0].LineProps)
	}
	if pltHex(t, ls[1].Color) != "#00ff00" || ls[1].HasMarker() || !ls[1].HasLine() {
		t.Errorf("line 2: %+v", ls[1].LineProps)
	}
	// a marker without a line style draws markers only
	if ls[2].Marker != "x" || ls[2].HasLine() {
		t.Errorf("line 3: %+v", ls[2].LineProps)
	}
	// its colour is the third colour of the cycle (every series advances it)
	if got, want := pltHex(t, ls[2].Color), plot.DefaultColorOrder()[2].Hex(); got != want {
		t.Errorf("line 3 colour %s, want %s", got, want)
	}
	if pltHex(t, ls[3].Color) != "#000000" || ls[3].LineStyle != plot.DottedLine {
		t.Errorf("line 4: %+v", ls[3].LineProps)
	}
	check(t, "handles", "h = plot([0 1], [1 2], 'r', [0 1], [2 3], 'g'); s = size(h); a = get(h(1), 'color'); b = get(h(2), 'linestyle'); k = plot(1:3);",
		"isequal(s, [2 1])", "isequal(a, [1 0 0])", "strcmp(b, '-')", "isscalar(k)", "ishandle(k)", "!ishandle(h(1))")
}

func TestPltPropertyPairs(t *testing.T) {
	in := pltRun(t, "plot([0 1], [1 2], [0 1], [2 3], 'LINEWIDTH', 2.5, 'marker', 's', 'MarkerFaceColor', 'r', 'DisplayName', 'both');")
	for i, l := range pltLines(pltAx(t, in)) {
		if l.LineWidth != 2.5 || l.Marker != "s" || pltHex(t, l.MarkerFaceColor) != "#ff0000" || l.DisplayName != "both" {
			t.Errorf("line %d: %+v", i, l)
		}
	}
	in = pltRun(t, "plot(1:3, [1 4 9], ';squares;', 1:3, [1 8 27], 'r;cubes;');")
	ax := pltAx(t, in)
	items := ax.LegendItems()
	if len(items) != 2 || items[0].Label != "squares" || items[1].Label != "cubes" {
		t.Errorf("legend items from keys: %+v", items)
	}
}

func TestPltHoldAndColors(t *testing.T) {
	order := plot.DefaultColorOrder()
	in := pltRun(t, `
plot([1 2 3]); title('first'); xlabel('x'); grid on
plot([4 5 6]);
`)
	ax := pltAx(t, in)
	if n := len(ax.Objects); n != 1 {
		t.Fatalf("a new plot without hold must replace: %d objects", n)
	}
	if ax.Title.Text != "" || ax.XAxis.Label.Text != "" || ax.XAxis.Grid {
		t.Errorf("axes properties were not reset by the second plot")
	}
	if got := pltHex(t, pltLines(ax)[0].Color); got != order[0].Hex() {
		t.Errorf("colour cycle not restarted: %s", got)
	}

	in = pltRun(t, `
plot([1 2 3]); title('kept');
hold on
plot([4 5 6]); plot([7 8 9], 'r'); plot([1 1 1]);
a = ishold;
hold off
b = ishold;
`)
	ax = pltAx(t, in)
	ls := pltLines(ax)
	if len(ls) != 4 || ax.Title.Text != "kept" {
		t.Fatalf("hold on: %d lines, title %q", len(ls), ax.Title.Text)
	}
	want := []string{order[0].Hex(), order[1].Hex(), "#ff0000", order[3].Hex()}
	for i, l := range ls {
		if got := pltHex(t, l.Color); got != want[i] {
			t.Errorf("line %d colour %s, want %s", i, got, want[i])
		}
	}
	check(t, "ishold", "figure; a = ishold; hold on; b = ishold; hold; c = ishold; hold('on'); d = ishold; hold off; e = ishold; hold all; f = ishold;",
		"!a", "b", "!c", "d", "!e", "f")
	check(t, "ishold creates nothing", "a = ishold; n = isempty(get(0, 'currentfigure'));", "!a", "n")
}

func TestPltLogPlots(t *testing.T) {
	tests := []struct {
		fn         string
		xlog, ylog bool
	}{{"semilogx", true, false}, {"semilogy", false, true}, {"loglog", true, true}, {"plot", false, false}}
	for _, tc := range tests {
		in := pltRun(t, tc.fn+"([1 10 100], [1 100 10000], 'b-', 'LineWidth', 1.5);")
		ax := pltAx(t, in)
		if (ax.XAxis.Scale == plot.Log) != tc.xlog || (ax.YAxis.Scale == plot.Log) != tc.ylog {
			t.Errorf("%s: scales %v %v", tc.fn, ax.XAxis.Scale, ax.YAxis.Scale)
		}
		if l := pltLines(ax); len(l) != 1 || l[0].LineWidth != 1.5 {
			t.Errorf("%s: lines %v", tc.fn, l)
		}
	}
	in := pltRun(t, "semilogy(1:3, [1 10 100], 'r-', 1:3, [2 20 200], 'b-', 'LineWidth', 1.5); hold on; semilogy(1:3, [5 5 5], 'k--'); hold off")
	ax := pltAx(t, in)
	if len(ax.Objects) != 3 || ax.YAxis.Scale != plot.Log {
		t.Errorf("semilogy with hold: %d objects, scale %v", len(ax.Objects), ax.YAxis.Scale)
	}
}

func TestPltFigures(t *testing.T) {
	check(t, "figure numbers", "a = figure; b = figure; c = figure(7); d = gcf; figure(1); e = gcf; f = figure;",
		"a == 1", "b == 2", "c == 7", "d == 7", "e == 1", "f == 3")
	check(t, "close", "figure(1); figure(2); figure(3); close(2); a = isfigure(2); close; b = isfigure(3); c = gcf; close all; d = isempty(get(0, 'currentfigure'));",
		"!a", "!b", "c == 1", "d")
	check(t, "close forms", "figure; figure; close('all'); a = isfigure(1); figure(4); figure(5); close([4 5]); b = any(isfigure([4 5])); figure(2); close all force; c = isfigure(2);",
		"!a", "!b", "!c")
	check(t, "gcf gca create", "h = gca; f = gcf; t = get(h, 'type'); p = get(h, 'parent');",
		"f == 1", "strcmp(t, 'axes')", "p == 1", "isaxes(h)", "ishandle(h)", "!isfigure(h)", "isfigure(f)")
	check(t, "figure props", "f = figure('Name', 'My fig', 'Position', [10 20 800 300]); n = get(f, 'name'); p = get(f, 'position'); figure(3, 'name', 'x'); m = get(gcf, 'name');",
		"strcmp(n, 'My fig')", "isequal(p(3:4), [800 300])", "strcmp(m, 'x')", "strcmp(get(f, 'type'), 'figure')")
	check(t, "ishandle arrays", "figure(2); h = plot(1:3); r = ishandle([2 h 99; 0 -1e6 2.5]); s = ishandle('a'); u = isfigure([2 3]);",
		"isequal(r, [true true false; true false false])", "!s", "isequal(u, [true false])", "islogical(r)")
	check(t, "clf cla", "plot(1:3); hold on; plot(3:-1:1); cla; n = numel(get(gca, 'children')); k = ishold; plot(1:3); title('t'); clf; m = numel(get(gcf, 'children'));",
		"n == 0", "k", "m == 0")
	check(t, "toolkit", "a = graphics_toolkit(); b = available_graphics_toolkits(); graphics_toolkit('goctave'); drawnow; shg; refresh; newplot; figure(gcf);",
		"strcmp(a, 'goctave')", "iscellstr(b) && strcmp(b{1}, 'goctave')")

	in := pltRun(t, "figure; plot(1:3); figure; plot(1:5); hold on; plot(5:-1:1);")
	figs := in.Plots().Figures()
	if len(figs) != 2 || len(figs[0].Axes[0].Objects) != 1 || len(figs[1].Axes[0].Objects) != 2 {
		t.Errorf("unexpected figure contents")
	}
	if d := in.Plots().Dirty(); len(d) != 2 {
		t.Errorf("both figures must be dirty, got %d", len(d))
	}
}

func TestPltSubplot(t *testing.T) {
	in := pltRun(t, `
h1 = subplot(2, 2, 1); plot(1:3);
subplot(2, 2, 2); plot(1:4);
subplot(223); plot(1:5);
h4 = subplot(2, 2, 4); plot(1:6);
again = subplot(2, 2, 1);
hold on; plot(3:-1:1); hold off
same = (again == h1);
n = numel(get(gcf, 'children'));
subplot(h4); cur = (gca == h4);
`)
	f := in.Plots().CurrentFigure()
	if len(f.Axes) != 4 {
		t.Fatalf("got %d axes", len(f.Axes))
	}
	wantN := []int{2, 1, 1, 1}
	for i, a := range f.Axes {
		if len(a.Objects) != wantN[i] {
			t.Errorf("axes %d: %d objects, want %d", i, len(a.Objects), wantN[i])
		}
		if a.Subplot == nil || a.Subplot.Rows != 2 || a.Subplot.Cols != 2 || a.Subplot.Indices[0] != i+1 {
			t.Errorf("axes %d: subplot info %+v", i, a.Subplot)
		}
	}
	for _, name := range []string{"same", "cur"} {
		v, _ := in.GetVar(name)
		if v == nil || v.(interface{ Float(int) float64 }).Float(0) != 1 {
			t.Errorf("%s is not true", name)
		}
	}
	in = pltRun(t, "subplot(2, 2, [1 2]); plot(1:3); subplot(2, 2, 3); bar([1 2]); subplot(2, 1, 2); plot(1:2);")
	f = in.Plots().CurrentFigure()
	// the 2x1 lower subplot overlaps (and replaces) the 2x2 lower-left one
	if len(f.Axes) != 2 {
		t.Errorf("overlapping subplot must be replaced: %d axes", len(f.Axes))
	}
	if w := f.Axes[0].OuterPosition.W; w < 0.9 {
		t.Errorf("spanning subplot is not full width: %v", w)
	}
}

func TestPltAxisCommands(t *testing.T) {
	in := pltRun(t, "plot(1:10); axis([0 20 -5 5]); v = axis; xl = xlim; yl = ylim;")
	ax := pltAx(t, in)
	if ax.XAxis.LimMode != plot.Manual || ax.XAxis.Lim != [2]float64{0, 20} || ax.YAxis.Lim != [2]float64{-5, 5} {
		t.Errorf("axis([..]): %+v %+v", ax.XAxis, ax.YAxis)
	}
	check(t, "axis query", "plot(1:10); axis([0 20 -5 5]); v = axis; xl = xlim; yl = ylim; xlim([2 3]); w = axis(); ylim('auto'); m = ylim('mode'); xlim auto",
		"isequal(v, [0 20 -5 5])", "isequal(xl, [0 20])", "isequal(yl, [-5 5])", "isequal(w, [2 3 -5 5])", "strcmp(m, 'auto')",
		"isequal(xlim, [1 10])", "isequal(get(gca, 'xlim'), [1 10])")
	check(t, "auto limits", "plot([0 1 2], [0.5 0.7 0.93]); v = axis;", "isequal(v, [0 2 0.5 0.95])")

	modes := []struct {
		cmd string
		ok  func(a *plot.Axes) bool
	}{
		{"axis equal", func(a *plot.Axes) bool { return a.Equal }},
		{"axis('square')", func(a *plot.Axes) bool { return a.Square }},
		{"axis tight", func(a *plot.Axes) bool { return a.Tight }},
		{"axis ij", func(a *plot.Axes) bool { return a.YAxis.Reversed }},
		{"axis ij; axis xy", func(a *plot.Axes) bool { return !a.YAxis.Reversed }},
		{"axis off", func(a *plot.Axes) bool { return a.Hidden }},
		{"axis off; axis on", func(a *plot.Axes) bool { return !a.Hidden }},
		{"axis image", func(a *plot.Axes) bool { return a.Equal && a.Tight }},
		{"axis equal; axis normal", func(a *plot.Axes) bool { return !a.Equal }},
		{"axis([0 1 0 1]); axis auto", func(a *plot.Axes) bool { return a.XAxis.LimMode == plot.Auto }},
		{"axis('equal', 'tight')", func(a *plot.Axes) bool { return a.Equal && a.Tight }},
		{"axis tight equal", func(a *plot.Axes) bool { return a.Equal && a.Tight }},
		{"axis equal; axis([-1.2 1.2 -1.2 1.2])", func(a *plot.Axes) bool {
			return a.Equal && a.XAxis.Lim == [2]float64{-1.2, 1.2} && a.YAxis.LimMode == plot.Manual
		}},
		{"axis([0 5 -Inf Inf])", func(a *plot.Axes) bool { return a.XAxis.Lim == [2]float64{0, 5} }},
		{"grid on", func(a *plot.Axes) bool { return a.XAxis.Grid && a.YAxis.Grid && !a.XAxis.MinorGrid }},
		{"grid on; grid off", func(a *plot.Axes) bool { return !a.XAxis.Grid && !a.YAxis.Grid }},
		{"grid", func(a *plot.Axes) bool { return a.XAxis.Grid }},
		{"grid; grid", func(a *plot.Axes) bool { return !a.XAxis.Grid }},
		{"grid minor", func(a *plot.Axes) bool { return a.XAxis.MinorGrid && a.YAxis.MinorGrid }},
		{"grid('on')", func(a *plot.Axes) bool { return a.XAxis.Grid }},
		{"grid(gca, 'on')", func(a *plot.Axes) bool { return a.XAxis.Grid }},
		{"box off", func(a *plot.Axes) bool { return !a.Box }},
		{"box off; box on", func(a *plot.Axes) bool { return a.Box }},
		{"box off; box", func(a *plot.Axes) bool { return a.Box }},
		{"xticks([1 5 9])", func(a *plot.Axes) bool {
			return a.XAxis.TickMode == plot.Manual && pltEq(a.XAxis.Ticks, []float64{1, 5, 9})
		}},
		{"yticks(0:5:10); yticklabels({'lo', 'mid', 'hi'})", func(a *plot.Axes) bool {
			return pltEq(a.YAxis.Ticks, []float64{0, 5, 10}) && strings.Join(a.YAxis.TickLabels, ",") == "lo,mid,hi"
		}},
		{"xticks([1 2]); xticklabels([10 20])", func(a *plot.Axes) bool { return strings.Join(a.XAxis.TickLabels, ",") == "10,20" }},
		{"set(gca, 'xtick', 1:3, 'xticklabel', {'a', 'b', 'c'})", func(a *plot.Axes) bool {
			return pltEq(a.XAxis.Ticks, []float64{1, 2, 3}) && strings.Join(a.XAxis.TickLabels, ",") == "a,b,c"
		}},
		{"set(gca, 'XScale', 'log', 'YDir', 'reverse', 'FontSize', 14, 'Box', 'off')", func(a *plot.Axes) bool {
			return a.XAxis.Scale == plot.Log && a.YAxis.Reversed && a.FontSize == 14 && !a.Box
		}},
		{"set(gca, 'xlim', [0 4], 'ygrid', 'on')", func(a *plot.Axes) bool {
			return a.XAxis.Lim == [2]float64{0, 4} && a.YAxis.Grid && !a.XAxis.Grid
		}},
		{"s.xlim = [0 4]; s.Tag = 'tagged'; set(gca, s)", func(a *plot.Axes) bool {
			return a.XAxis.Lim == [2]float64{0, 4} && a.Tag == "tagged"
		}},
		{"set(gca, {'xlim', 'tag'}, {[0 4], 'tagged'})", func(a *plot.Axes) bool {
			return a.XAxis.Lim == [2]float64{0, 4} && a.Tag == "tagged"
		}},
		{"set(gca, 'colororder', [1 0 0; 0 0 1]); hold on; plot(1:2); plot(2:3); plot(3:4)", func(a *plot.Axes) bool {
			l := pltLines(a)
			// the first line was drawn before: the cycle continues at index 1
			c1, _ := l[1].Color.Or(plot.Black)
			c2, _ := l[2].Color.Or(plot.Black)
			c3, _ := l[3].Color.Or(plot.Black)
			return len(l) == 4 && c1.Hex() == "#0000ff" && c2.Hex() == "#ff0000" && c3.Hex() == "#0000ff"
		}},
	}
	for _, m := range modes {
		t.Run(m.cmd, func(t *testing.T) {
			in := pltRun(t, "plot(1:10);\n"+m.cmd)
			if !m.ok(pltAx(t, in)) {
				t.Errorf("unexpected axes state after %q", m.cmd)
			}
		})
	}
	check(t, "tick queries", "plot(0:10, 0:10); a = xticks; xticks([1 5 9]); b = xticks; c = get(gca, 'xtick'); d = xticklabels; yticks('auto');",
		"isequal(a, 0:2:10)", "isequal(b, [1 5 9])", "isequal(c, [1 5 9])", "iscellstr(d) && strcmp(d{2}, '5')")
}

func TestPltLabelsAndLegend(t *testing.T) {
	in := pltRun(t, `
plot(1:3, 'b', 1:3, [2 2 2], 'r');
ht = title('The \alpha title', 'FontSize', 16, 'FontWeight', 'normal', 'Color', 'r');
xlabel('time [s]'); ylabel({'two', 'lines'}); zlabel('z');
legend('first', 'second', 'location', 'northwest');
s = get(ht, 'string'); fs = get(ht, 'fontsize'); set(ht, 'string', 'changed');
xl = get(get(gca, 'xlabel'), 'string');
`)
	ax := pltAx(t, in)
	if ax.Title.Text != "changed" || ax.Title.FontSize != 16 || ax.Title.FontWeight != "normal" || pltHex(t, ax.Title.Color) != "#ff0000" {
		t.Errorf("title: %+v", ax.Title)
	}
	if ax.XAxis.Label.Text != "time [s]" || ax.YAxis.Label.Text != "two\nlines" || ax.ZAxis.Label.Text != "z" {
		t.Errorf("labels: %q %q %q", ax.XAxis.Label.Text, ax.YAxis.Label.Text, ax.ZAxis.Label.Text)
	}
	if !ax.Legend.Visible || ax.Legend.Location != "northwest" {
		t.Errorf("legend: %+v", ax.Legend)
	}
	items := ax.LegendItems()
	if len(items) != 2 || items[0].Label != "first" || items[1].Label != "second" || items[1].Object != ax.Objects[1] {
		t.Errorf("legend items: %+v", items)
	}
	check(t, "label handles", "ht = title('abc'); s = get(ht, 'string'); xlabel('q'); xl = get(get(gca, 'xlabel'), 'string'); ty = get(ht, 'type');",
		"strcmp(s, 'abc')", "strcmp(xl, 'q')", "strcmp(ty, 'text')", "ishandle(ht)")

	legends := []struct {
		name, src string
		visible   bool
		labels    string
		ok        func(a *plot.Axes) bool
	}{
		{"cell", "legend({'a', 'b'})", true, "a,b", nil},
		{"cell expansion", "c = {'a', 'b'}; legend(c{:})", true, "a,b", nil},
		{"char matrix", "legend(['aa'; 'bb'])", true, "aa,bb", nil},
		{"fewer labels", "legend('only')", true, "only", nil},
		{"location pair", "legend('a', 'b', 'Location', 'SouthEast')", true, "a,b",
			func(a *plot.Axes) bool { return a.Legend.Location == "southeast" }},
		{"cell and location", "legend({'a', 'b'}, 'location', 'northeastoutside')", true, "a,b",
			func(a *plot.Axes) bool { return a.Legend.Location == "northeastoutside" }},
		{"off", "legend('a', 'b'); legend off", false, "", nil},
		{"hide show", "legend('a', 'b'); legend('hide'); legend('show')", true, "a,b", nil},
		{"boxoff", "legend('a', 'b'); legend boxoff", true, "a,b", func(a *plot.Axes) bool { return !a.Legend.Box }},
		{"box pair", "legend('a', 'b', 'box', 'off', 'fontsize', 8)", true, "a,b",
			func(a *plot.Axes) bool { return !a.Legend.Box && a.Legend.FontSize == 8 }},
		{"show with location", "set(h(1), 'displayname', 'one'); legend('show', 'location', 'southwest')", true, "one",
			func(a *plot.Axes) bool { return a.Legend.Location == "southwest" }},
		{"no arg default names", "legend", true, "data1,data2", nil},
		{"no arg display names", "set(h(1), 'DisplayName', 'one'); set(h(2), 'displayname', 'two'); legend()", true, "one,two", nil},
		{"show", "set(h(2), 'displayname', 'two'); legend show", true, "two", nil},
		{"handles", "legend(h([2 1]), 'second', 'first')", true, "first,second", nil},
		{"relocate keeps labels", "legend('a', 'b'); legend('location', 'south')", true, "a,b",
			func(a *plot.Axes) bool { return a.Legend.Location == "south" }},
		{"set on handle", "hl = legend('a', 'b'); set(hl, 'location', 'west', 'box', 'off')", true, "a,b",
			func(a *plot.Axes) bool { return a.Legend.Location == "west" && !a.Legend.Box }},
	}
	for _, tc := range legends {
		t.Run("legend "+tc.name, func(t *testing.T) {
			in := pltRun(t, "h = plot(1:3, [1 2 3], 1:3, [3 2 1]);\n"+tc.src)
			ax := pltAx(t, in)
			if ax.Legend.Visible != tc.visible {
				t.Fatalf("visible = %v", ax.Legend.Visible)
			}
			var got []string
			for _, it := range ax.LegendItems() {
				got = append(got, it.Label)
			}
			if strings.Join(got, ",") != tc.labels {
				t.Errorf("labels %v, want %s", got, tc.labels)
			}
			if tc.ok != nil && !tc.ok(ax) {
				t.Errorf("unexpected legend state %+v", ax.Legend)
			}
		})
	}
}

func TestPltAxesHandleArgument(t *testing.T) {
	in := pltRun(t, `
a1 = subplot(1, 2, 1); a2 = subplot(1, 2, 2);
plot(a1, [1 2 3], [4 5 6], 'r'); hold(a1, 'on'); plot(a1, [3 2 1]); bar(a1, [1 2]);
title(a1, 'left'); xlabel(a1, 'lx'); grid(a1, 'on'); axis(a1, [0 5 0 10]); xlim(a1, [1 4]);
legend(a1, 'p', 'q'); text(a1, 1, 2, 'note'); line(a1, [0 1], [0 1]);
hist(a2, [1 2 2 3]); ylabel(a2, 'ry'); box(a2, 'off');
v = axis(a1); cur = (gca == a2); h1 = ishold(a1); h2 = ishold(a2);
axes(a1); cur2 = (gca == a1);
`)
	f := in.Plots().CurrentFigure()
	left, right := f.Axes[0], f.Axes[1]
	if len(left.Objects) != 5 || left.Title.Text != "left" || left.XAxis.Label.Text != "lx" || !left.XAxis.Grid ||
		left.XAxis.Lim != [2]float64{1, 4} || left.YAxis.Lim != [2]float64{0, 10} || len(left.LegendItems()) != 2 {
		t.Errorf("left axes: %d objects, %+v", len(left.Objects), left.XAxis)
	}
	if len(right.Objects) != 1 || right.Objects[0].Kind() != "bar" || right.YAxis.Label.Text != "ry" || right.Box || right.Title.Text != "" {
		t.Errorf("right axes: %d objects", len(right.Objects))
	}
	check(t, "handle argument values", "a1 = subplot(1, 2, 1); a2 = subplot(1, 2, 2); plot(a1, 1:3); hold(a1, 'on'); axis(a1, [0 5 0 10]); v = axis(a1); c1 = (gca == a2); h1 = ishold(a1); h2 = ishold(a2); axes(a1); c2 = (gca == a1); n = numel(get(gcf, 'children'));",
		"isequal(v, [0 5 0 10])", "c1", "h1", "!h2", "c2", "n == 2")
	check(t, "axes creates", "figure; a = axes; b = axes('FontSize', 12); n = numel(get(gcf, 'children')); fs = get(b, 'fontsize');",
		"n == 2", "a != b", "gca == b", "fs == 12")
}

func TestPltSetGet(t *testing.T) {
	check(t, "line props", `
h = plot([1 2 3], [4 5 6]);
set(h, 'linewidth', 2, 'Color', 'g', 'LineStyle', '--', 'Marker', 'o', 'MarkerSize', 9);
lw = get(h, 'LineWidth'); col = get(h, 'color'); ls = get(h, 'linestyle'); mk = get(h, 'marker');
set(h, 'ydata', [7 8 9]); yd = get(h, 'ydata'); xd = get(h, 'XData');
set(h, 'visible', 'off'); vis = get(h, 'visible');
set(h, 'UserData', {1, 'two'}); ud = get(h, 'userdata');
ty = get(h, 'type'); par = get(h, 'parent');
all = get(h);
`, "lw == 2", "isequal(col, [0 1 0])", "strcmp(ls, '--')", "strcmp(mk, 'o')", "isequal(yd, [7 8 9])", "isequal(xd, [1 2 3])",
		"strcmp(vis, 'off')", "iscell(ud) && strcmp(ud{2}, 'two')", "strcmp(ty, 'line')", "par == gca",
		"isstruct(all) && all.linewidth == 2 && isfield(all, 'markersize') && strcmp(all.type, 'line')")
	check(t, "multiple handles", "h = plot(1:3, [1 2 3], 1:3, [3 2 1]); set(h, 'linewidth', 4); w = get(h, 'linewidth'); c = get(h(2), {'linewidth', 'linestyle'});",
		"iscell(w) && isequal(size(w), [2 1]) && w{2} == 4", "isequal(size(c), [1 2]) && c{1} == 4 && strcmp(c{2}, '-')")
	check(t, "axes and figure", `
plot(1:3); set(gca, 'fontsize', 12); fs = get(gca, 'FontSize'); kids = get(gca, 'children');
set(gcf, 'color', [0.5 0.5 0.5], 'name', 'N'); fc = get(gcf, 'color'); ca = get(gcf, 'currentaxes');
sc = get(gca, 'xscale'); cf = get(0, 'currentfigure'); r = groot;
`, "fs == 12", "numel(kids) == 1 && ishandle(kids)", "isequal(fc, [0.5 0.5 0.5])", "ca == gca", "strcmp(sc, 'linear')", "cf == 1", "r == 0")
}

func TestPltBarAndHist(t *testing.T) {
	in := pltRun(t, "h = bar([3 1 2]);")
	ax := pltAx(t, in)
	b, ok := ax.Objects[0].(*plot.Bar)
	if !ok || len(ax.Objects) != 1 || !pltEq(b.X, []float64{1, 2, 3}) || !pltEq(b.Y, []float64{3, 1, 2}) || b.Width != 0.8 {
		t.Fatalf("bar(y): %+v", ax.Objects[0])
	}
	bars := []struct {
		name, src string
		n         int
		ok        func(bs []*plot.Bar) bool
	}{
		{"x y", "bar([10 20 30], [3 1 2])", 1, func(bs []*plot.Bar) bool {
			return pltEq(bs[0].X, []float64{10, 20, 30}) && pltEq(bs[0].Y, []float64{3, 1, 2})
		}},
		{"ranges", "bar(1:4, [5 6 7 8])", 1, func(bs []*plot.Bar) bool { return pltEq(bs[0].Y, []float64{5, 6, 7, 8}) }},
		{"column", "bar([3; 1; 2])", 1, func(bs []*plot.Bar) bool { return len(bs[0].Y) == 3 }},
		{"grouped matrix", "bar([1 2; 3 4; 5 6])", 2, func(bs []*plot.Bar) bool {
			return pltEq(bs[0].Y, []float64{1, 3, 5}) && pltEq(bs[1].Y, []float64{2, 4, 6}) && bs[1].Count == 2 && bs[1].Index == 1
		}},
		{"stacked", "bar([1 2; 3 4; 5 6], 'stacked')", 2, func(bs []*plot.Bar) bool {
			return bs[1].Count == 1 && pltEq(bs[1].Bottom, []float64{1, 3, 5})
		}},
		{"width", "bar([1 2 3], 0.5)", 1, func(bs []*plot.Bar) bool { return bs[0].Width == 0.5 && len(bs[0].Y) == 3 }},
		{"x y width", "bar(1:3, [4 5 6], 1)", 1, func(bs []*plot.Bar) bool { return bs[0].Width == 1 }},
		{"colour", "bar([1 2 3], 'r')", 1, func(bs []*plot.Bar) bool {
			c, _ := bs[0].FaceColor.Or(plot.Black)
			return c.Hex() == "#ff0000"
		}},
		{"facecolor prop", "bar([1 2 3], 'FaceColor', [0 0 1], 'EdgeColor', 'none')", 1, func(bs []*plot.Bar) bool {
			c, _ := bs[0].FaceColor.Or(plot.Black)
			_, edge := bs[0].EdgeColor.Or(plot.Black)
			return c.Hex() == "#0000ff" && !edge
		}},
		{"barh", "barh([1 2 3])", 1, func(bs []*plot.Bar) bool { return bs[0].Horizontal }},
		{"auto colours", "bar([1 2; 3 4])", 2, func(bs []*plot.Bar) bool {
			c0, _ := bs[0].FaceColor.Or(plot.Black)
			c1, _ := bs[1].FaceColor.Or(plot.Black)
			o := plot.DefaultColorOrder()
			return c0.Hex() == o[0].Hex() && c1.Hex() == o[1].Hex()
		}},
		{"hist plot", "hist([1 2 2 3 3 3 4 4 4 4], 4)", 1, func(bs []*plot.Bar) bool {
			return pltEq(bs[0].Y, []float64{1, 2, 3, 4}) && bs[0].Width == 1 && pltEq(bs[0].X, []float64{1.375, 2.125, 2.875, 3.625})
		}},
		{"hist default bins", "hist([0 1 2 3 4 5 6 7 8 9 10])", 1, func(bs []*plot.Bar) bool { return len(bs[0].Y) == 10 }},
	}
	for _, tc := range bars {
		t.Run(tc.name, func(t *testing.T) {
			in := pltRun(t, tc.src)
			var bs []*plot.Bar
			for _, o := range pltAx(t, in).Objects {
				if b, ok := o.(*plot.Bar); ok {
					bs = append(bs, b)
				}
			}
			if len(bs) != tc.n || !tc.ok(bs) {
				t.Errorf("unexpected bars (%d)", len(bs))
			}
		})
	}
	check(t, "hist outputs", `
y = [1 2 2 3 3 3 4 4 4 4];
[nn, xx] = hist(y, 4); n2 = hist(y, [1 2 3 4]); [n3, x3] = hist(y);
[n4, x4] = hist(y, 4, 1); [n5, x5] = hist([y' y'], 2); n6 = hist(y', 4);
none_open = isempty(get(0, 'currentfigure'));
`, "isequal(nn, [1 2 3 4])", "max(abs(xx - [1.375 2.125 2.875 3.625])) < 1e-12", "isequal(n2, [1 2 3 4])",
		"isequal(size(n3), [1 10]) && sum(n3) == 10", "max(abs(x3(1) - 1.15)) < 1e-12", "max(abs(n4 - [0.1 0.2 0.3 0.4])) < 1e-12",
		"isequal(n5, [3 3; 7 7])", "isequal(size(x5), [2 1])", "isequal(n6, [1 2 3 4])", "none_open")
}

func TestPltOtherSeries(t *testing.T) {
	kinds := func(ax *plot.Axes) string {
		var k []string
		for _, o := range ax.Objects {
			k = append(k, o.Kind())
		}
		return strings.Join(k, ",")
	}
	tests := []struct {
		name, src, kinds string
		ok               func(a *plot.Axes) bool
	}{
		{"scatter", "scatter([1 2 3], [4 5 6])", "scatter", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Scatter)
			return pltEq(s.X, []float64{1, 2, 3}) && pltEq(s.Y, []float64{4, 5, 6}) && !s.Filled && s.SizeAt(0) == 36
		}},
		{"scatter size colour", "scatter([1 2 3], [4 5 6], 4, 'b')", "scatter", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Scatter)
			c, _ := s.Color.Or(plot.Black)
			return s.SizeAt(2) == 4 && c.Hex() == "#0000ff"
		}},
		{"scatter rgb filled marker", "scatter([1 2], [4 5], [10 20], [1 0 0], 'filled', 's')", "scatter", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Scatter)
			c, _ := s.Color.Or(plot.Black)
			return s.SizeAt(1) == 20 && c.Hex() == "#ff0000" && s.Filled && s.Marker == "s"
		}},
		{"scatter cdata", "scatter([1 2 3 4], [4 5 6 7], [], [10 20 30 40]); colorbar", "scatter", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Scatter)
			return pltEq(s.CData, []float64{10, 20, 30, 40}) && a.CLimits() == [2]float64{10, 40} && a.Colorbar.Visible
		}},
		{"scatter per-point rgb", "scatter([1 2], [4 5], 30, [1 0 0; 0 0 1], 'filled')", "scatter", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Scatter)
			return len(s.Colors) == 2 && s.Colors[1].Hex() == "#0000ff"
		}},
		{"scatter logical index", "x = [1 2 3 4]; in = x > 2; scatter(x(in), x(in), 4, 'b'); hold on; scatter(x(!in), x(!in), 4, 'r');", "scatter,scatter", nil},
		{"stairs", "stairs([1 2 3], [4 5 6], 'k-')", "stairs", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Stairs)
			c, _ := s.Color.Or(plot.White)
			return pltEq(s.Y, []float64{4, 5, 6}) && c.Hex() == "#000000"
		}},
		{"stem", "stem([1 2 3], [4 5 6], 'm')", "stem", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Stem)
			c, _ := s.Color.Or(plot.Black)
			return pltEq(s.X, []float64{1, 2, 3}) && c.Hex() == "#ff00ff" && s.HasLine() && s.HasMarker()
		}},
		{"stem filled", "stem([4 5 6], 'filled')", "stem", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Stem)
			_, filled := s.MarkerFaceColor.Or(plot.Black)
			return pltEq(s.X, []float64{1, 2, 3}) && filled && !s.MarkerFaceColor.IsAuto()
		}},
		{"area", "area([1 2 3], [4 5 6])", "area", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Area)
			return pltEq(s.Y, []float64{4, 5, 6}) && pltEq(s.Bottom, []float64{0, 0, 0})
		}},
		{"area stacked", "area([1 2; 3 4; 5 6])", "area,area", func(a *plot.Axes) bool {
			s := a.Objects[1].(*plot.Area)
			return pltEq(s.Y, []float64{3, 7, 11}) && pltEq(s.Bottom, []float64{1, 3, 5})
		}},
		{"area base", "area([4 5 6], 2, 'FaceColor', 'g')", "area", func(a *plot.Axes) bool {
			s := a.Objects[0].(*plot.Area)
			c, _ := s.FaceColor.Or(plot.Black)
			return pltEq(s.Bottom, []float64{2, 2, 2}) && c.Hex() == "#00ff00"
		}},
		{"errorbar y e", "errorbar([1 2 3], [0.1 0.2 0.3])", "errorbar", func(a *plot.Axes) bool {
			e := a.Objects[0].(*plot.ErrorBar)
			return pltEq(e.X, []float64{1, 2, 3}) && pltEq(e.YNeg, []float64{0.1, 0.2, 0.3}) && pltEq(e.YPos, e.YNeg)
		}},
		{"errorbar x y e fmt", "errorbar([1 2 3], [4 5 6], 1.5 * ones(1, 3), 'g.')", "errorbar", func(a *plot.Axes) bool {
			e := a.Objects[0].(*plot.ErrorBar)
			c, _ := e.Color.Or(plot.Black)
			return pltEq(e.Y, []float64{4, 5, 6}) && pltEq(e.YPos, []float64{1.5, 1.5, 1.5}) && c.Hex() == "#00ff00" && e.Marker == "."
		}},
		{"errorbar lower upper", "errorbar([1 2], [4 5], [1 1], [2 3])", "errorbar", func(a *plot.Axes) bool {
			e := a.Objects[0].(*plot.ErrorBar)
			return pltEq(e.YNeg, []float64{1, 1}) && pltEq(e.YPos, []float64{2, 3})
		}},
		{"fill", "fill([0 1 1], [0 0 1], 'r')", "patch", func(a *plot.Axes) bool {
			p := a.Objects[0].(*plot.Patch)
			c, _ := p.FaceColor.Or(plot.Black)
			return pltEq(p.X, []float64{0, 1, 1}) && c.Hex() == "#ff0000"
		}},
		{"fill triples", "fill([0 1 1], [0 0 1], 'r', [2 3 3], [0 0 1], [0 0 1], 'FaceAlpha', 0.5)", "patch,patch", func(a *plot.Axes) bool {
			p := a.Objects[1].(*plot.Patch)
			c, _ := p.FaceColor.Or(plot.Black)
			return c.Hex() == "#0000ff" && p.FaceAlpha == 0.5
		}},
		{"patch keeps plot", "plot(1:3); patch([1 2 2], [1 1 2], 'g', 'EdgeColor', 'none')", "line,patch", func(a *plot.Axes) bool {
			p := a.Objects[1].(*plot.Patch)
			_, edge := p.EdgeColor.Or(plot.Black)
			return !edge
		}},
		{"patch props only", "patch('XData', [0 1 1], 'YData', [0 0 1], 'FaceColor', 'y')", "patch", func(a *plot.Axes) bool {
			return pltEq(a.Objects[0].(*plot.Patch).Y, []float64{0, 0, 1})
		}},
		{"rectangle", "rectangle('Position', [1 2 3 4])", "patch", func(a *plot.Axes) bool {
			p := a.Objects[0].(*plot.Patch)
			_, filled := p.FaceColor.Or(plot.Black)
			return pltEq(p.X, []float64{1, 4, 4, 1}) && pltEq(p.Y, []float64{2, 2, 6, 6}) && !filled
		}},
		{"rectangle ellipse", "rectangle('Position', [0 0 2 2], 'Curvature', [1 1], 'FaceColor', 'c')", "patch", func(a *plot.Axes) bool {
			p := a.Objects[0].(*plot.Patch)
			for i := range p.X {
				if math.Abs(math.Hypot(p.X[i]-1, p.Y[i]-1)-1) > 1e-9 {
					return false
				}
			}
			return len(p.X) > 20
		}},
		{"text", "plot(1:3); text(1.5, 2, 'hello', 'FontSize', 14, 'HorizontalAlignment', 'center', 'Color', 'b', 'Rotation', 45)", "line,text", func(a *plot.Axes) bool {
			x := a.Objects[1].(*plot.Text)
			return x.X == 1.5 && x.Y == 2 && x.String == "hello" && x.FontSize == 14 && x.HAlign == "center" && x.Rotation == 45
		}},
		{"text vectors", "plot(1:3); h = text([1 2], [2 3], {'a', 'b'}); n = numel(h);", "line,text,text", func(a *plot.Axes) bool {
			return a.Objects[2].(*plot.Text).String == "b" && a.Objects[2].(*plot.Text).X == 2
		}},
		{"line keeps plot", "plot(1:3); line([1 3], [2 2], 'Color', 'k', 'LineStyle', '--')", "line,line", func(a *plot.Axes) bool {
			l := a.Objects[1].(*plot.Line)
			return pltEq(l.X, []float64{1, 3}) && l.LineStyle == plot.DashedLine
		}},
		{"line props only", "line('xdata', [0 1], 'ydata', [5 6])", "line", func(a *plot.Axes) bool {
			return pltEq(a.Objects[0].(*plot.Line).Y, []float64{5, 6})
		}},
		{"polar", "polar([0 pi/2 pi], [1 2 3], 'r')", "line", func(a *plot.Axes) bool {
			l := a.Objects[0].(*plot.Line)
			return a.Equal && math.Abs(l.X[2]+3) < 1e-12 && math.Abs(l.Y[1]-2) < 1e-12
		}},
		{"pie", "pie([1 1 2])", "patch,text,patch,text,patch,text", func(a *plot.Axes) bool {
			return a.Objects[5].(*plot.Text).String == "50%" && a.Equal && a.Hidden
		}},
		{"pie labels", "pie([1 3], [0 1], {'a', 'b'})", "patch,text,patch,text", func(a *plot.Axes) bool {
			return a.Objects[3].(*plot.Text).String == "b"
		}},
		{"contour", "[c, h] = contour([0 0 0; 0 1 0; 0 0 0]);", "contour", func(a *plot.Axes) bool {
			return len(a.Objects[0].(*plot.Contour).Z) == 3
		}},
		{"contour xyz levels", "contour([1 2 3], [10 20], [0 1 2; 1 2 3], [0.5 1.5], 'k')", "contour", func(a *plot.Axes) bool {
			ct := a.Objects[0].(*plot.Contour)
			return pltEq(ct.X, []float64{1, 2, 3}) && pltEq(ct.Y, []float64{10, 20}) && pltEq(ct.Levels, []float64{0.5, 1.5})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := pltRun(t, tc.src)
			ax := pltAx(t, in)
			if got := kinds(ax); got != tc.kinds {
				t.Fatalf("objects %q, want %q", got, tc.kinds)
			}
			if tc.ok != nil && !tc.ok(ax) {
				t.Errorf("unexpected object state: %+v", ax.Objects[len(ax.Objects)-1])
			}
		})
	}
	check(t, "stairs outputs", "[xs, ys] = stairs([1 2 3], [4 5 6]); no_fig = isempty(get(0, 'currentfigure'));",
		"isequal(xs, [1; 2; 2; 3; 3])", "isequal(ys, [4; 4; 5; 5; 6])", "no_fig")
}

func TestPltImagesAndColormaps(t *testing.T) {
	in := pltRun(t, "imagesc([1 2 3; 4 5 6]); colorbar;")
	ax := pltAx(t, in)
	im := ax.Objects[0].(*plot.Image)
	if r, c := im.Size(); r != 2 || c != 3 || !im.Scaled || im.C[1][0] != 4 {
		t.Errorf("imagesc data: %v", im.C)
	}
	if !ax.YAxis.Reversed || !ax.Tight || !ax.Colorbar.Visible || ax.CLimits() != [2]float64{1, 6} {
		t.Errorf("imagesc axes state: rev=%v tight=%v cb=%v clim=%v", ax.YAxis.Reversed, ax.Tight, ax.Colorbar.Visible, ax.CLimits())
	}
	in = pltRun(t, "imagesc([-2 -1 0 1], [10 20], [1 2 3 4; 5 6 7 8], [0 10]); axis equal; colormap(hot(16)); caxis")
	ax = pltAx(t, in)
	im = ax.Objects[0].(*plot.Image)
	if im.XData != [2]float64{-2, 1} || im.YData != [2]float64{10, 20} || ax.CLim != [2]float64{0, 10} || ax.CLimMode != plot.Manual || !ax.Equal {
		t.Errorf("imagesc(x, y, C, clim): %+v %v", im.XData, ax.CLim)
	}
	if cm := in.Plots().CurrentFigure().Colormap; len(cm) != 16 {
		t.Errorf("colormap(hot(16)): %d entries", len(cm))
	}
	in = pltRun(t, "image([1 2; 3 4]);")
	if im := pltAx(t, in).Objects[0].(*plot.Image); im.Scaled {
		t.Errorf("image must use direct colour mapping")
	}
	in = pltRun(t, "rgb = zeros(2, 2, 3); rgb(1, 2, 1) = 1; rgb(2, 1, 3) = 0.5; image(rgb);")
	if im := pltAx(t, in).Objects[0].(*plot.Image); im.RGB == nil || im.RGB[0][1].Hex() != "#ff0000" || im.RGB[1][0].B != 0.5 {
		t.Errorf("true colour image: %+v", im.RGB)
	}
	in = pltRun(t, "imshow([0 0.5; 1 0.25]);")
	ax = pltAx(t, in)
	if ax.CLim != [2]float64{0, 1} || !ax.Hidden || !ax.Equal || len(ax.Colormap) == 0 || ax.Colormap[0].Hex() != "#000000" {
		t.Errorf("imshow: clim %v hidden %v", ax.CLim, ax.Hidden)
	}
	in = pltRun(t, "imshow([10 20; 30 40], [10 40]); figure; imshow(uint8([0 128; 255 64])); figure; imshow([3 4; 5 9], []);")
	figs := in.Plots().Figures()
	want := [][2]float64{{10, 40}, {0, 255}, {3, 9}}
	for i, f := range figs {
		if f.Axes[0].CLim != want[i] {
			t.Errorf("imshow limits %d: %v, want %v", i, f.Axes[0].CLim, want[i])
		}
	}
	check(t, "colormap functions", `
j = jet; g = gray(4); h0 = hot(0); v = viridis(8); c1 = cool(1);
m0 = colormap; colormap('jet'); m1 = colormap; colormap(gray(5)); m2 = colormap(); colormap gray; m3 = colormap;
colormap(gca, [1 0 0; 0 1 0]); m4 = colormap(gca); m5 = get(gcf, 'colormap');
colormap default; m6 = colormap;
caxis([2 5]); cl = caxis; clim('auto'); cl2 = clim;
`, "isequal(size(j), [64 3])", "max(max(abs(g - [0 0 0; 1 1 1; 2 2 2; 3 3 3] / 3))) < 1e-12", "isequal(size(h0), [0 3])",
		"isequal(size(v), [8 3])", "isequal(size(c1), [1 3])", "isequal(m0, viridis(64))", "isequal(m1, jet(64))",
		"isequal(m2, gray(5))", "isequal(m3, gray(64))", "isequal(m4, [1 0 0; 0 1 0])", "isequal(m5, gray(64))",
		"isequal(m6, viridis(64))", "isequal(cl, [2 5])", "isequal(cl2, [0 1])",
		"all(all(j >= 0 & j <= 1))", "isequal(j(1, :), [0 0 0.5625]) && isequal(j(64, :), [0.5 0 0])", "max(abs(hot(8)(1, :) - [1/3 0 0])) < 1e-12 && isequal(hot(8)(7, :), [1 1 0.5])")
	check(t, "colorbar", "imagesc([1 2; 3 4]); h = colorbar('southoutside'); loc = get(h, 'location'); colorbar off; v = get(h, 'visible'); colorbar('location', 'eastoutside');",
		"strcmp(loc, 'southoutside')", "strcmp(v, 'off')", "strcmp(get(h, 'visible'), 'on')")
	check(t, "rgb helpers", `
a = rgb2hsv([1 0 0; 0 1 0; 0 0 1; 1 1 1; 0.5 0.25 0.25]); b = hsv2rgb(a); g = rgb2gray([1 1 1; 0 0 0]);
im = zeros(1, 2, 3); im(1, 2, 2) = 1; hi = rgb2hsv(im);
`, "max(max(abs(a - [0 1 1; 1/3 1 1; 2/3 1 1; 0 0 1; 0 0.5 0.5]))) < 1e-12",
		"max(max(abs(b - [1 0 0; 0 1 0; 0 0 1; 1 1 1; 0.5 0.25 0.25]))) < 1e-12",
		"max(max(abs(g - [1 1 1; 0 0 0]))) < 1e-12", "isequal(size(hi), [1 2 3]) && abs(hi(1, 2, 1) - 1/3) < 1e-12")
}

func TestPltErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"plot()", "Invalid call to plot"},
		{"plot([1 2 3], [1 2])", "plot: vector lengths must match"},
		{"plot([1 2 3], [1 2; 3 4])", "plot: matrix dimensions must match"},
		{"plot('r')", "plot: invalid data"},
		{"plot({1, 2})", "plot: invalid data"},
		{"plot(1:3, 'LineWidth')", "plot: properties must appear followed by a value"},
		{"plot(1:3, 'nosuchprop', 1)", "plot: unknown line property nosuchprop"},
		{"plot(1:3, 'linewidth', 'thick')", "plot: invalid value for line property \"linewidth\""},
		{"plot(zeros(2, 2, 2))", "plot: invalid data"},
		{"semilogx()", "Invalid call to semilogx"},
		{"figure(0)", "figure: N must be figure handle or figure number"},
		{"figure(1.5)", "figure: N must be figure handle or figure number"},
		{"close(42)", "close: first argument must be \"all\", a figure handle, or a figure name"},
		{"hold maybe", "hold: invalid hold STATE"},
		{"subplot(2, 2, 5)", "subplot: INDEX value must be >= 1 and <= ROWS*COLS"},
		{"subplot(0, 2, 1)", "subplot: ROWS and COLS must be positive integers"},
		{"axis([1 2 3])", "axis: expecting no args, or a numeric vector with 2, 4, or 6 elements"},
		{"axis([2 1 0 1])", "axis: limits(1) must be less than limits(2)"},
		{"axis bogus", "axis: unknown option 'bogus'"},
		{"xlim([1 2 3])", "xlim: LIMITS must be a 2-element vector"},
		{"ylim([2 1])", "ylim: axis limits must be increasing"},
		{"legend('a', 'location', 'nowhere')", "legend: unrecognized legend location"},
		{"grid sideways", "grid: valid options are \"on\", \"off\", or \"minor\""},
		{"set(gca, 'nosuch', 1)", "set: unknown axes property nosuch"},
		{"get(gca, 'nosuch')", "get: unknown axes property nosuch"},
		{"set(12345, 'color', 'r')", "set: invalid handle (= 12345)"},
		{"set(gca, 'xscale', 'cubic')", "set: invalid value for axes property \"xscale\""},
		{"get(-77)", "get: invalid handle (= -77)"},
		{"h = plot(1:3); close all; set(h, 'color', 'r')", "set: invalid handle"},
		{"bar()", "Invalid call to bar"},
		{"bar([1 2 3], [1 2])", "bar: length of X and Y must be equal"},
		{"hist()", "Invalid call to hist"},
		{"hist([1 2 3], -1)", "hist: number of bins NBINS must be positive"},
		{"hist([1+2i 3])", "hist: Y must be real-valued"},
		{"scatter([1 2 3], [1 2])", "scatter: X and Y must have the same number of elements"},
		{"scatter(1:3)", "Invalid call to scatter"},
		{"errorbar([1 2 3], [1 2 3], [1 2])", "errorbar: data argument sizes do not match"},
		{"colormap([1 2 3 4])", "colormap: MAP must be a real-valued N x 3 ([R,G,B]) matrix"},
		{"colormap([0 0 2])", "colormap: all MAP values must be in the range [0,1]"},
		{"colormap('nosuchmap')", "colormap: unknown colormap \"nosuchmap\""},
		{"imagesc()", "Invalid call to imagesc"},
		{"imagesc('abc')", "Invalid call to imagesc"},
		{"contour(5)", "contour: Z must be at least a 2x2 matrix"},
		{"text(1, 2)", "Invalid call to text"},
		{"title()", "Invalid call to title"},
		{"plot3(1:3, 1:3, 1:3)", "plot3: 3-D and this plot type are not implemented yet"},
		{"surf(ones(3))", "surf: 3-D and this plot type are not implemented yet"},
		{"mesh(ones(3))", "mesh: 3-D and this plot type are not implemented yet"},
		{"contourf(ones(3))", "contourf: 3-D and this plot type are not implemented yet"},
		{"quiver(1, 1, 1, 1)", "quiver: 3-D and this plot type are not implemented yet"},
		{"ginput(1)", "ginput: not available in embedded mode"},
		{"waitforbuttonpress", "waitforbuttonpress: not available in embedded mode"},
		{"graphics_toolkit('gnuplot')", "graphics_toolkit: gnuplot toolkit is not available"},
		{"print -dsvg out.svg", "print: no figure to print"},
		{"pie([1 -1])", "pie: X must contain finite non-negative values"},
	}
	for _, tc := range tests {
		t.Run(tc.src, func(t *testing.T) {
			got := pltErrOf(tc.src)
			if !strings.HasPrefix(got, tc.want) {
				t.Errorf("error %q, want prefix %q", got, tc.want)
			}
		})
	}
}

func TestPltFailedPlotKeepsNothingBroken(t *testing.T) {
	// A failing call must not panic and must leave a renderable state.
	in, _ := newInterp()
	ctx := context.Background()
	for _, src := range []string{"plot([1 2 3], [1 2])", "bar([1 2], [1 2 3])", "plot(1:3, 'bogus', 1)", "plot(NaN(1, 3))", "plot([])", "semilogy([-1 0 1])", "imagesc(NaN(2))", "bar([NaN 1])", "hist([NaN 1 2])", "plot(Inf)", "scatter([], [])", "pie(1)"} {
		_ = in.EvalString(ctx, "test", src)
		pltRenderAll(t, in)
	}
}

func TestPltPrintRequests(t *testing.T) {
	in := pltRun(t, `
figure(2); plot(1:3);
print -dsvg out.svg
print('fig.png');
print(2, '-dpng', '-r300', 'hi.png');
saveas(gcf, 'saved.pdf');
saveas(2, 'noext', 'svg');
hgsave(gcf, 'state');
print -dpdf
`)
	in.Plots().MarkClean()
	got := builtin.PlotPrintRequests(in)
	want := []builtin.PlotPrintRequest{
		{Figure: 2, File: "out.svg", Device: "svg"},
		{Figure: 2, File: "fig.png", Device: "png"},
		{Figure: 2, File: "hi.png", Device: "png", Options: []string{"-r300"}},
		{Figure: 2, File: "saved.pdf", Device: "pdf"},
		{Figure: 2, File: "noext", Device: "svg"},
		{Figure: 2, File: "state", Device: "ofig"},
		{Figure: 2, File: "", Device: "pdf"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d requests, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Figure != want[i].Figure || got[i].File != want[i].File || got[i].Device != want[i].Device ||
			strings.Join(got[i].Options, " ") != strings.Join(want[i].Options, " ") {
			t.Errorf("request %d: %+v, want %+v", i, got[i], want[i])
		}
	}
	if len(builtin.PlotPrintRequests(in)) != 0 {
		t.Errorf("the queue must be emptied by PlotPrintRequests")
	}
	// With a hook the request goes to the host and print marks the figure dirty.
	var hooked []builtin.PlotPrintRequest
	builtin.SetPlotPrintHook(in, func(r builtin.PlotPrintRequest) error {
		hooked = append(hooked, r)
		return nil
	})
	if err := in.EvalString(context.Background(), "test", "print('again.svg')"); err != nil {
		t.Fatal(err)
	}
	if len(hooked) != 1 || hooked[0].File != "again.svg" || len(builtin.PlotPrintRequests(in)) != 0 {
		t.Errorf("hook not used: %+v", hooked)
	}
	if d := in.Plots().Dirty(); len(d) != 1 || d[0].Number != 2 {
		t.Errorf("print must mark the figure dirty")
	}
	if _, err := os.Stat("again.svg"); err == nil {
		t.Errorf("print must not write files")
	}
}

func TestPltDirtyTracking(t *testing.T) {
	in := pltRun(t, "figure(1); h = plot(1:3); figure(2); plot(1:3);")
	st := in.Plots()
	st.MarkClean()
	ctx := context.Background()
	steps := []struct {
		src   string
		dirty []int
	}{
		{"x = ishandle(h); y = isfigure(1); z = ishold;", nil},
		{"set(h, 'color', 'r');", []int{1}},
		{"title('on two');", []int{2}},
		{"v = get(h, 'color');", []int{1}},
	}
	for _, s := range steps {
		if err := in.EvalString(ctx, "test", s.src); err != nil {
			t.Fatal(err)
		}
		var got []int
		for _, f := range st.Dirty() {
			got = append(got, f.Number)
		}
		sort.Ints(got)
		if len(got) != len(s.dirty) || (len(got) > 0 && got[0] != s.dirty[0]) {
			t.Errorf("after %q: dirty %v, want %v", s.src, got, s.dirty)
		}
		st.MarkClean()
	}
}

// TestPltGallery runs every showcase script (examples/scripts) and plot
// demo (examples/plots) in a fresh interpreter and
// writes its figures as SVG files to $GOCTAVE_GALLERY_DIR. It is skipped
// unless that variable is set:
//
//	GOCTAVE_GALLERY_DIR=/tmp/goctave-scripts-gallery go test ./builtin -run TestPltGallery -v
func TestPltGallery(t *testing.T) {
	dir := os.Getenv("GOCTAVE_GALLERY_DIR")
	if dir == "" {
		t.Skip("GOCTAVE_GALLERY_DIR is not set")
	}
	scripts, err := filepath.Glob(filepath.Join("..", "examples", "scripts", "*.m"))
	if err != nil || len(scripts) == 0 {
		t.Fatalf("no showcase scripts found: %v", err)
	}
	demos, _ := filepath.Glob(filepath.Join("..", "examples", "plots", "*.m"))
	scripts = append(scripts, demos...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range scripts {
		name := strings.TrimSuffix(filepath.Base(path), ".m")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			in, out := newInterp()
			runErr := in.EvalString(context.Background(), name, string(src))
			if err := os.WriteFile(filepath.Join(dir, name+".txt"), out.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, f := range in.Plots().Figures() {
				s, err := svg.RenderString(f, svg.Options{})
				if err != nil {
					t.Errorf("figure %d: %v", f.Number, err)
					continue
				}
				pltCheckXML(t, s)
				file := filepath.Join(dir, name+"_fig"+string(rune('0'+f.Number%10))+".svg")
				if err := os.WriteFile(file, []byte(s), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if runErr != nil {
				t.Errorf("script failed: %v", runErr)
			} else if len(in.Plots().Figures()) == 0 {
				t.Errorf("script produced no figure")
			}
		})
	}
}
