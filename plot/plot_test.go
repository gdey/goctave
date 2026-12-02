package plot

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(b)) }

func nearSlice(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !near(a[i], b[i]) {
			return false
		}
	}
	return true
}

func TestParseLineSpec(t *testing.T) {
	red, green, blue, black := RGB(1, 0, 0), RGB(0, 1, 0), RGB(0, 0, 1), RGB(0, 0, 0)
	tests := []struct {
		in   string
		want LineSpec
	}{
		{"", LineSpec{}},
		{"r", LineSpec{Color: red, HasColor: true}},
		{"r--o", LineSpec{Color: red, HasColor: true, LineStyle: "--", HasLineStyle: true, Marker: "o", HasMarker: true}},
		{"k:", LineSpec{Color: black, HasColor: true, LineStyle: ":", HasLineStyle: true}},
		{"b*", LineSpec{Color: blue, HasColor: true, Marker: "*", HasMarker: true}},
		{"-.g", LineSpec{Color: green, HasColor: true, LineStyle: "-.", HasLineStyle: true}},
		{"-", LineSpec{LineStyle: "-", HasLineStyle: true}},
		{"--", LineSpec{LineStyle: "--", HasLineStyle: true}},
		{"o-", LineSpec{LineStyle: "-", HasLineStyle: true, Marker: "o", HasMarker: true}},
		{"-.", LineSpec{LineStyle: "-.", HasLineStyle: true}},
		{".-", LineSpec{LineStyle: "-", HasLineStyle: true, Marker: ".", HasMarker: true}},
		{"x", LineSpec{Marker: "x", HasMarker: true}},
		{"^k", LineSpec{Color: black, HasColor: true, Marker: "^", HasMarker: true}},
		{"sg", LineSpec{Color: green, HasColor: true, Marker: "s", HasMarker: true}},
		{"dm", LineSpec{Color: RGB(1, 0, 1), HasColor: true, Marker: "d", HasMarker: true}},
		{"c+", LineSpec{Color: RGB(0, 1, 1), HasColor: true, Marker: "+", HasMarker: true}},
		{"y<", LineSpec{Color: RGB(1, 1, 0), HasColor: true, Marker: "<", HasMarker: true}},
		{"w>", LineSpec{Color: RGB(1, 1, 1), HasColor: true, Marker: ">", HasMarker: true}},
		{"p", LineSpec{Marker: "p", HasMarker: true}},
		{"h:", LineSpec{LineStyle: ":", HasLineStyle: true, Marker: "h", HasMarker: true}},
		{"v", LineSpec{Marker: "v", HasMarker: true}},
		{";data;", LineSpec{DisplayName: "data", HasDisplayName: true}},
		{"r-;data;", LineSpec{Color: red, HasColor: true, LineStyle: "-", HasLineStyle: true, DisplayName: "data", HasDisplayName: true}},
		{";sin(x);b--", LineSpec{Color: blue, HasColor: true, LineStyle: "--", HasLineStyle: true, DisplayName: "sin(x)", HasDisplayName: true}},
		{";;", LineSpec{HasDisplayName: true}},
		{"red", LineSpec{Color: red, HasColor: true}},
		{"black--", LineSpec{Color: black, HasColor: true, LineStyle: "--", HasLineStyle: true}},
	}
	for _, tc := range tests {
		got, err := ParseLineSpec(tc.in)
		if err != nil {
			t.Errorf("ParseLineSpec(%q): unexpected error %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseLineSpec(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
		if !IsLineSpec(tc.in) {
			t.Errorf("IsLineSpec(%q) = false", tc.in)
		}
	}
	for _, in := range []string{"q", "rr", "rg", "oo", "ox", "---", "-:", "r;unterminated", "linewidth", "color", "1", "r-o;a;;b;", "é"} {
		if _, err := ParseLineSpec(in); err == nil {
			t.Errorf("ParseLineSpec(%q): expected an error", in)
		}
		if IsLineSpec(in) {
			t.Errorf("IsLineSpec(%q) = true", in)
		}
	}
}

func TestLineSpecApply(t *testing.T) {
	tests := []struct {
		spec      string
		wantStyle LineStyle
		wantMark  Marker
	}{
		{"r", "-", "none"},
		{"ro", "none", "o"}, // marker without a line style: markers only
		{"r-o", "-", "o"},
		{"--", "--", "none"},
		{"*", "none", "*"},
		{":s", ":", "s"},
	}
	for _, tc := range tests {
		sp, err := ParseLineSpec(tc.spec)
		if err != nil {
			t.Fatal(err)
		}
		ln := NewLine(nil, []float64{1, 2})
		sp.Apply(&ln.LineProps)
		if ln.LineStyle != tc.wantStyle || ln.Marker != tc.wantMark {
			t.Errorf("%q: style %q marker %q, want %q %q", tc.spec, ln.LineStyle, ln.Marker, tc.wantStyle, tc.wantMark)
		}
	}
}

func TestParseColor(t *testing.T) {
	tests := []struct {
		in   string
		want Color
	}{
		{"r", RGB(1, 0, 0)}, {"red", RGB(1, 0, 0)}, {"RED", RGB(1, 0, 0)}, {" Green ", RGB(0, 1, 0)},
		{"b", RGB(0, 0, 1)}, {"c", RGB(0, 1, 1)}, {"magenta", RGB(1, 0, 1)}, {"y", RGB(1, 1, 0)},
		{"k", RGB(0, 0, 0)}, {"black", RGB(0, 0, 0)}, {"w", RGB(1, 1, 1)}, {"white", RGB(1, 1, 1)},
		{"#ff0000", RGB(1, 0, 0)}, {"#00FF00", RGB(0, 1, 0)}, {"#fff", RGB(1, 1, 1)},
		{"#00000080", Color{0, 0, 0, 128.0 / 255}},
	}
	for _, tc := range tests {
		got, err := ParseColor(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ParseColor(%q) = %v, %v; want %v", tc.in, got, err, tc.want)
		}
	}
	for _, in := range []string{"", "purple-ish", "#12", "#gggggg", "#12345", "rr"} {
		if _, err := ParseColor(in); err == nil {
			t.Errorf("ParseColor(%q): expected an error", in)
		}
	}
	if c, err := ToColor([]float64{0.1, 0.2, 0.3}); err != nil || c != RGB(0.1, 0.2, 0.3) {
		t.Errorf("ToColor triple = %v, %v", c, err)
	}
	for _, bad := range []any{[]float64{1, 2}, []float64{0, 0, 1.5}, []float64{0, math.NaN(), 0}, 3, nil} {
		if _, err := ToColor(bad); err == nil {
			t.Errorf("ToColor(%v): expected an error", bad)
		}
	}
	if got := RGB(1, 0.5, 0).Hex(); got != "#ff8000" {
		t.Errorf("Hex = %q", got)
	}
	for in, want := range map[string]PaintMode{"none": PaintNone, "auto": PaintAuto, "flat": PaintFlat, "r": PaintSolid} {
		p, err := ParsePaint(in)
		if err != nil || p.Mode != want {
			t.Errorf("ParsePaint(%q) = %v, %v", in, p, err)
		}
	}
}

func TestColorOrderAndColormaps(t *testing.T) {
	co := DefaultColorOrder()
	if len(co) != 7 || co[0] != RGB(0, 0.4470, 0.7410) || co[6] != RGB(0.6350, 0.0780, 0.1840) {
		t.Errorf("unexpected color order %v", co)
	}
	for _, name := range ColormapNames() {
		m, err := Colormap(name, 0)
		if err != nil || len(m) != DefaultColormapSize {
			t.Errorf("Colormap(%q): %d entries, %v", name, len(m), err)
		}
		for _, c := range m {
			if c.R < 0 || c.R > 1 || c.G < 0 || c.G > 1 || c.B < 0 || c.B > 1 || c.A != 1 {
				t.Errorf("Colormap(%q): component out of range: %v", name, c)
				break
			}
		}
	}
	g, _ := Colormap("gray", 3)
	if !reflect.DeepEqual(g, []Color{RGB(0, 0, 0), RGB(0.5, 0.5, 0.5), RGB(1, 1, 1)}) {
		t.Errorf("gray(3) = %v", g)
	}
	j, _ := Colormap("jet", 64)
	if j[0].B < 0.5 || j[0].R != 0 || j[63].R < 0.5 || j[63].B != 0 {
		t.Errorf("jet ends: %v %v", j[0], j[63])
	}
	v := DefaultColormap()
	if v[0].Luminance() > 0.2 || v[63].Luminance() < 0.7 {
		t.Errorf("viridis should run from dark to light: %v .. %v", v[0], v[63])
	}
	if _, err := Colormap("nope", 4); err == nil {
		t.Error("expected an error for an unknown colormap")
	}
	if c, ok := MapColor(g, 0.99, 0, 1); !ok || c != RGB(1, 1, 1) {
		t.Errorf("MapColor high = %v", c)
	}
	if c, ok := MapColor(g, -5, 0, 1); !ok || c != RGB(0, 0, 0) {
		t.Errorf("MapColor clamps low: %v", c)
	}
	if _, ok := MapColor(g, math.NaN(), 0, 1); ok {
		t.Error("MapColor(NaN) should not be ok")
	}
}

func TestNiceLimitsAndTicks(t *testing.T) {
	tests := []struct {
		lo, hi float64
		want   []float64
	}{
		{0, 10, []float64{0, 2, 4, 6, 8, 10}},
		{0, 2 * math.Pi, []float64{0, 1, 2, 3, 4, 5, 6, 7}},
		{-1, 1, []float64{-1, -0.5, 0, 0.5, 1}},
		{0, 1, []float64{0, 0.2, 0.4, 0.6, 0.8, 1}},
		{0, 100, []float64{0, 20, 40, 60, 80, 100}},
		{0, 5, []float64{0, 1, 2, 3, 4, 5}},
		{0, 20, []float64{0, 5, 10, 15, 20}},
		{0.3, 0.9, []float64{0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9}},
		{-3.2, 4.7, []float64{-4, -3, -2, -1, 0, 1, 2, 3, 4, 5}},
		{0, 0.003, []float64{0, 0.0005, 0.001, 0.0015, 0.002, 0.0025, 0.003}},
		{1, 1, []float64{0, 0.5, 1, 1.5, 2}}, // degenerate: widened by one either side
		{0, 123456, []float64{0, 20000, 40000, 60000, 80000, 100000, 120000, 140000}},
	}
	for _, tc := range tests {
		lo, hi, _ := NiceLimits(tc.lo, tc.hi, 0)
		got, _ := LinearTicks(lo, hi, 0)
		if !nearSlice(got, tc.want) {
			t.Errorf("range [%g, %g]: limits [%g, %g], ticks %v, want %v", tc.lo, tc.hi, lo, hi, got, tc.want)
		}
		if lo > tc.lo || hi < tc.hi {
			t.Errorf("range [%g, %g]: limits [%g, %g] do not contain the data", tc.lo, tc.hi, lo, hi)
		}
	}
	// Fewer ticks for small plot boxes.
	if got, _ := LinearTicks(0, 7, 4); !nearSlice(got, []float64{0, 2, 4, 6}) {
		t.Errorf("LinearTicks(0, 7, 4) = %v", got)
	}
	// Non-aligned (tight) limits keep at least two ticks.
	if got, _ := LinearTicks(0.31, 0.87, 0); len(got) < 2 || got[0] < 0.31 || got[len(got)-1] > 0.87 {
		t.Errorf("LinearTicks(0.31, 0.87) = %v", got)
	}
	if got, _ := LinearTicks(1, 1, 0); got != nil {
		t.Errorf("empty range should have no ticks, got %v", got)
	}
}

func TestFormatTicks(t *testing.T) {
	tests := []struct {
		in   []float64
		want []string
		exp  int
	}{
		{[]float64{0, 0.2, 0.4, 0.6000000000000001, 0.8, 1}, []string{"0", "0.2", "0.4", "0.6", "0.8", "1"}, 0},
		{[]float64{-1, -0.5, 0, 0.5, 1}, []string{"-1", "-0.5", "0", "0.5", "1"}, 0},
		{[]float64{0, 2000, 4000}, []string{"0", "2000", "4000"}, 0},
		{[]float64{0, 50000, 100000, 150000}, []string{"0", "0.5", "1", "1.5"}, 5},
		{[]float64{0, 1e6, 2e6, 3e6}, []string{"0", "1", "2", "3"}, 6},
		{[]float64{0, 0.0002, 0.0004}, []string{"0", "2", "4"}, -4},
		{[]float64{-0.0}, []string{"0"}, 0},
		{nil, []string{}, 0},
	}
	for _, tc := range tests {
		got, exp := FormatTicks(tc.in)
		if exp != tc.exp || len(got) != len(tc.want) {
			t.Errorf("FormatTicks(%v) = %v, %d; want %v, %d", tc.in, got, exp, tc.want, tc.exp)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("FormatTicks(%v) = %v, want %v", tc.in, got, tc.want)
				break
			}
		}
	}
}

func TestLogView(t *testing.T) {
	v := LogView(1e-3, 1e2, 0)
	var labels []string
	for _, tk := range v.Ticks {
		labels = append(labels, tk.Label)
	}
	want := []string{"10^{-3}", "10^{-2}", "10^{-1}", "10^{0}", "10^{1}", "10^{2}"}
	if !reflect.DeepEqual(labels, want) {
		t.Errorf("labels = %v, want %v", labels, want)
	}
	if len(v.Minor) != 5*8 {
		t.Errorf("got %d minor ticks, want 40", len(v.Minor))
	}
	if !v.Log || !near(v.Frac(1e-3), 0) || !near(v.Frac(1e2), 1) || !near(v.Frac(1), 0.6) {
		t.Errorf("Frac on log axis wrong: %g %g %g", v.Frac(1e-3), v.Frac(1e2), v.Frac(1))
	}
	if !math.IsNaN(v.Frac(0)) || !math.IsNaN(v.Frac(-1)) {
		t.Error("non-positive values must map to NaN on a log axis")
	}
	// Many decades: ticks are thinned.
	if v := LogView(1e-20, 1e20, 0); len(v.Ticks) > DefaultMaxTicks+1 || len(v.Ticks) < 3 {
		t.Errorf("40 decades gave %d ticks", len(v.Ticks))
	}
	// Less than a decade: falls back to plain numbers.
	if v := LogView(2, 8, 0); len(v.Ticks) < 2 || v.Ticks[0].Label != "2" {
		t.Errorf("sub-decade ticks = %v", v.Ticks)
	}
}

func TestAxesLimits(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	ax := NewAxes()
	xl, yl := ax.Limits()
	if xl != [2]float64{0, 1} || yl != [2]float64{0, 1} {
		t.Errorf("empty axes limits = %v %v", xl, yl)
	}
	// NaN and Inf are ignored for limits.
	ax.Add(NewLine([]float64{0, 1, 2, nan, 4, 10}, []float64{-1, nan, 0.5, 7, inf, 1}))
	xl, yl = ax.Limits()
	if xl != [2]float64{0, 10} || yl != [2]float64{-1, 1} {
		t.Errorf("limits = %v %v, want [0 10] [-1 1]", xl, yl)
	}
	ax.Tight = true
	ax.Objects = nil
	ax.Add(NewLine([]float64{0.3, 6.1}, []float64{-0.7, 0.9}))
	xl, yl = ax.Limits()
	if xl != [2]float64{0.3, 6.1} || yl != [2]float64{-0.7, 0.9} {
		t.Errorf("tight limits = %v %v", xl, yl)
	}
	ax.Tight = false
	ax.XAxis.SetLim(2, 3)
	if xl, _ = ax.Limits(); xl != [2]float64{2, 3} {
		t.Errorf("manual limits = %v", xl)
	}
	ax.XAxis.SetLim(0, inf) // upper end follows the data
	if xl, _ = ax.Limits(); xl != [2]float64{0, 6.1} {
		t.Errorf("half-open manual limits = %v", xl)
	}
	// Log scale: decades, non-positive values ignored.
	lg := NewAxes()
	lg.YAxis.Scale = Log
	lg.Add(NewLine(nil, []float64{-5, 0, 0.02, 3, 450}))
	if _, yl = lg.Limits(); !near(yl[0], 0.01) || !near(yl[1], 1000) {
		t.Errorf("log limits = %v", yl)
	}
	if xl, _ = lg.Limits(); xl != [2]float64{3, 5} {
		t.Errorf("x limits of the positive points = %v, want [3 5]", xl)
	}
	// Bars include the baseline and their width.
	b := NewAxes()
	b.Add(NewBars(nil, [][]float64{{3, 5, 2}}, BarGrouped, 0, false)[0])
	if xl, yl = b.Limits(); xl != [2]float64{0.5, 3.5} || yl != [2]float64{0, 5} {
		t.Errorf("bar limits = %v %v", xl, yl)
	}
	// Hidden objects, text and reference lines do not count.
	h := NewAxes()
	ln := NewLine([]float64{0, 100}, []float64{0, 100})
	ln.Hidden = true
	h.Add(ln, NewText(50, 50, "x"), NewXLine(42))
	if xl, yl = h.Limits(); xl != [2]float64{0, 1} || yl != [2]float64{0, 1} {
		t.Errorf("limits with only hidden objects = %v %v", xl, yl)
	}
}

func TestAxisViewManualTicks(t *testing.T) {
	ax := NewAxes()
	ax.XAxis.SetTicks([]float64{1, 2, 3, 9})
	ax.XAxis.SetTickLabels([]string{"a", "b"})
	v := ax.XAxis.View(0, 4, 0)
	if len(v.Ticks) != 3 || v.Ticks[0].Label != "a" || v.Ticks[1].Label != "b" || v.Ticks[2].Label != "a" {
		t.Errorf("manual ticks = %+v", v.Ticks)
	}
	ax.YAxis.Reversed = true
	y := ax.YAxis.View(0, 10, 0)
	if !near(y.Frac(0), 1) || !near(y.Frac(10), 0) {
		t.Errorf("reversed Frac: %g %g", y.Frac(0), y.Frac(10))
	}
	ax.YAxis.MinorTicks = true
	if y = ax.YAxis.View(0, 10, 0); len(y.Minor) == 0 {
		t.Error("expected minor ticks")
	}
	for _, m := range y.Minor {
		for _, tk := range y.Ticks {
			if near(m, tk.Value) {
				t.Errorf("minor tick %g coincides with a major tick", m)
			}
		}
	}
}

func TestHistogram(t *testing.T) {
	data := make([]float64, 0, 101)
	for i := 0; i <= 100; i++ {
		data = append(data, float64(i)/10)
	}
	counts, centers := Histogram(data, 0)
	if !nearSlice(centers, []float64{0.5, 1.5, 2.5, 3.5, 4.5, 5.5, 6.5, 7.5, 8.5, 9.5}) {
		t.Errorf("default centers = %v", centers)
	}
	sum := 0.0
	for _, c := range counts {
		sum += c
	}
	if sum != 101 {
		t.Errorf("counts sum to %g, want 101", sum)
	}
	// UNVERIFIED: a value exactly on a bin boundary is counted in the upper bin.
	counts, centers = Histogram([]float64{1, 2, 2, 3, 3, 3, 4, 4, 4, 4, math.NaN()}, 3)
	if !nearSlice(centers, []float64{1.5, 2.5, 3.5}) || !nearSlice(counts, []float64{1, 2, 7}) {
		t.Errorf("Histogram = %v at %v", counts, centers)
	}
	if got := HistogramCenters([]float64{-10, 0, 0.4, 0.6, 1, 2.9, 99}, []float64{0, 1, 3}); !nearSlice(got, []float64{3, 2, 2}) {
		t.Errorf("HistogramCenters = %v", got)
	}
	// All values equal: Octave spreads the bins over value ± 0.5.
	counts, centers = Histogram([]float64{5, 5, 5}, 2)
	if !nearSlice(centers, []float64{4.75, 5.25}) || counts[0]+counts[1] != 3 {
		t.Errorf("constant data: %v at %v", counts, centers)
	}
	if counts, centers = Histogram(nil, 4); len(counts) != 4 || len(centers) != 4 {
		t.Errorf("empty data: %v %v", counts, centers)
	}
}

func TestSubplotRect(t *testing.T) {
	tests := []struct {
		rows, cols int
		idx        []int
		want       Rect
	}{
		{1, 1, []int{1}, Rect{0, 0, 1, 1}},
		{2, 2, []int{1}, Rect{0, 0.5, 0.5, 0.5}},
		{2, 2, []int{2}, Rect{0.5, 0.5, 0.5, 0.5}},
		{2, 2, []int{3}, Rect{0, 0, 0.5, 0.5}},
		{2, 2, []int{4}, Rect{0.5, 0, 0.5, 0.5}},
		{2, 2, []int{1, 2}, Rect{0, 0.5, 1, 0.5}},
		{2, 2, []int{2, 4}, Rect{0.5, 0, 0.5, 1}},
		{2, 1, []int{2}, Rect{0, 0, 1, 0.5}},
		{2, 4, []int{6, 7}, Rect{0.25, 0, 0.5, 0.5}},
	}
	for _, tc := range tests {
		outer, inner, err := SubplotRect(tc.rows, tc.cols, tc.idx...)
		if err != nil || !rectsEqual(outer, tc.want) {
			t.Errorf("SubplotRect(%d, %d, %v) = %v, %v; want %v", tc.rows, tc.cols, tc.idx, outer, err, tc.want)
		}
		if inner.X < outer.X || inner.Y < outer.Y || inner.X+inner.W > outer.X+outer.W || inner.Y+inner.H > outer.Y+outer.H {
			t.Errorf("inner %v not inside outer %v", inner, outer)
		}
	}
	_, inner, _ := SubplotRect(1, 1, 1)
	if !rectsEqual(inner, DefaultAxesPosition) {
		t.Errorf("subplot(1,1,1) inner = %v", inner)
	}
	for _, bad := range [][]int{{2, 2, 5}, {2, 2, 0}, {0, 2, 1}, {2, -1, 1}} {
		if _, _, err := SubplotRect(bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("SubplotRect(%v): expected an error", bad)
		}
	}
	if _, _, err := SubplotRect(2, 2); err == nil {
		t.Error("missing index: expected an error")
	}
}

func TestStateFigures(t *testing.T) {
	st := NewState()
	if st.HasFigures() || st.CurrentFigure() != nil || st.IsHold() {
		t.Fatal("new state should be empty")
	}
	ax := st.Gca() // creates figure 1 and its axes on demand
	f1 := st.CurrentFigure()
	if f1 == nil || f1.Number != 1 || len(f1.Axes) != 1 || f1.Axes[0] != ax {
		t.Fatalf("Gca did not create figure 1: %+v", f1)
	}
	if f1.Width != 560 || f1.Height != 420 {
		t.Errorf("default size = %gx%g", f1.Width, f1.Height)
	}
	if st.Gca() != ax || st.Gcf() != f1 {
		t.Error("Gca / Gcf must be stable")
	}
	f3 := st.Figure(3)
	f2 := st.NewFigure()
	if f3.Number != 3 || f2.Number != 2 || st.CurrentFigure() != f2 {
		t.Errorf("figure numbering: %d %d", f3.Number, f2.Number)
	}
	if st.Figure(3) != f3 || st.CurrentFigure() != f3 {
		t.Error("Figure(3) should select the existing figure")
	}
	if n := len(st.Figures()); n != 3 {
		t.Errorf("%d figures, want 3", n)
	}
	if !st.Close(3) || st.Close(3) {
		t.Error("Close should report whether the figure existed")
	}
	if st.CurrentFigure() != f2 {
		t.Error("after closing the current figure the highest remaining one becomes current")
	}
	if got := st.Closed(); !reflect.DeepEqual(got, []int{3}) {
		t.Errorf("Closed = %v", got)
	}
	st.CloseAll()
	if st.HasFigures() || st.CloseCurrent() {
		t.Error("CloseAll left figures behind")
	}
	if st.Gcf().Number != 1 {
		t.Error("a new figure after close all should be number 1")
	}
}

func TestStateHoldAndColorCycle(t *testing.T) {
	st := NewState()
	ax := st.Gca()
	co := DefaultColorOrder()
	ax.NewPlot()
	a, b := NewLine(nil, []float64{1, 2}), NewLine(nil, []float64{2, 1})
	ax.Add(a, b)
	if a.Color.Color != co[0] || b.Color.Color != co[1] {
		t.Errorf("colors = %v %v", a.Color, b.Color)
	}
	ax.Title.Text = "t"
	// hold off: a new plot replaces everything and restarts the cycle
	ax.NewPlot()
	c := NewLine(nil, []float64{3, 4})
	ax.Add(c)
	if len(ax.Objects) != 1 || c.Color.Color != co[0] || ax.Title.Text != "" {
		t.Errorf("hold off: %d objects, color %v, title %q", len(ax.Objects), c.Color, ax.Title.Text)
	}
	if !st.Hold(HoldOn) || !st.IsHold() {
		t.Error("hold on failed")
	}
	ax.Title.Text = "kept"
	ax.NewPlot()
	d := NewLine(nil, []float64{5, 6})
	ax.Add(d)
	if len(ax.Objects) != 2 || d.Color.Color != co[1] || ax.Title.Text != "kept" {
		t.Errorf("hold on: %d objects, color %v, title %q", len(ax.Objects), d.Color, ax.Title.Text)
	}
	if st.Hold(HoldToggle) || st.Hold(HoldOff) || !st.Hold(HoldToggle) {
		t.Error("hold toggle / off wrong")
	}
	// the cycle wraps around after seven colours
	w := NewAxes()
	for i := 0; i < 8; i++ {
		w.Add(NewLine(nil, []float64{1}))
	}
	if w.Objects[7].(*Line).Color.Color != co[0] {
		t.Error("colour cycle should wrap")
	}
	// an explicit colour is kept
	e := NewLine(nil, []float64{1})
	e.Color = Solid(Black)
	w.Add(e)
	if e.Color.Color != Black {
		t.Error("explicit colour overwritten")
	}
}

func TestStateSubplotAndClf(t *testing.T) {
	st := NewState()
	a1, err := st.Subplot(2, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	a2, _ := st.Subplot(2, 2, 2)
	a3, _ := st.Subplot(2, 2, 3)
	f := st.Gcf()
	if len(f.Axes) != 3 || st.Gca() != a3 {
		t.Fatalf("%d axes", len(f.Axes))
	}
	if again, _ := st.Subplot(2, 2, 1); again != a1 || st.Gca() != a1 || len(f.Axes) != 3 {
		t.Error("selecting an existing subplot must not create axes")
	}
	// A subplot spanning the top row replaces the two axes it overlaps.
	top, _ := st.Subplot(2, 1, 1)
	if len(f.Axes) != 2 || top == a1 || top == a2 || f.Axes[0] != a3 {
		t.Errorf("overlapping axes not replaced: %d axes", len(f.Axes))
	}
	if _, err := st.Subplot(2, 2, 9); err == nil {
		t.Error("expected an error for a bad index")
	}
	st.Clf()
	if len(f.Axes) != 0 || f.Current != nil {
		t.Error("Clf should remove all axes")
	}
	if st.Gca() == nil || len(f.Axes) != 1 {
		t.Error("Gca after Clf should create axes")
	}
}

func TestStateDirtyAndHandles(t *testing.T) {
	st := NewState()
	if len(st.Dirty()) != 0 {
		t.Fatal("nothing should be dirty")
	}
	ax := st.Gca()
	f2 := st.Figure(2)
	if d := st.Dirty(); len(d) != 2 || d[0].Number != 1 || d[1] != f2 {
		t.Fatalf("Dirty = %v", d)
	}
	st.MarkClean(f2)
	if d := st.Dirty(); len(d) != 1 || d[0].Number != 1 {
		t.Errorf("Dirty after MarkClean(f2) = %v", d)
	}
	st.MarkClean()
	if len(st.Dirty()) != 0 {
		t.Error("MarkClean() should clear everything")
	}
	// read-only accessors do not dirty
	_ = st.Figures()
	_ = st.CurrentFigure()
	_, _ = st.FigureIfOpen(1)
	if len(st.Dirty()) != 0 {
		t.Error("read-only access marked figures dirty")
	}
	ln := NewLine(nil, []float64{1, 2})
	ax.Add(ln)
	h := st.Handle(ln)
	if h >= 0 || st.Handle(ln) != h || st.Handle(ax) == h {
		t.Errorf("handles: %g", h)
	}
	// Non-figure handles are never integers, so data such as -1 cannot be
	// mistaken for a handle.
	if h == math.Trunc(h) || st.Handle(ax) == math.Trunc(st.Handle(ax)) {
		t.Errorf("non-figure handles must be non-integer: %g %g", h, st.Handle(ax))
	}
	if _, ok := st.Lookup(-1); ok {
		t.Error("Lookup(-1) must not resolve to an object")
	}
	if st.Handle(f2) != 2 {
		t.Error("a figure handle is its number")
	}
	obj, ok := st.Lookup(h)
	if !ok || obj != any(ln) {
		t.Fatal("Lookup failed")
	}
	if d := st.Dirty(); len(d) != 1 || d[0].Number != 1 {
		t.Errorf("Lookup should dirty the owner: %v", d)
	}
	if fo, ok := st.Lookup(2); !ok || fo != any(f2) {
		t.Error("Lookup(2) should return figure 2")
	}
	if _, ok := st.Lookup(-999); ok {
		t.Error("unknown handle")
	}
	st.MarkClean()
	f1, _ := st.FigureIfOpen(1)
	st.MarkDirty(f1)
	if len(st.Dirty()) != 1 {
		t.Error("MarkDirty failed")
	}
	st.Close(1)
	if _, ok := st.Lookup(h); ok {
		t.Error("handles of a closed figure must be released")
	}
	if len(st.Dirty()) != 0 {
		t.Error("a closed figure is not dirty")
	}
}

func TestPropertyBag(t *testing.T) {
	ln := NewLine([]float64{1, 2}, []float64{3, 4})
	err := SetAll(ln, "LineWidth", 2, "Color", "r", "MarkerSize", 9.0, "MarkerFaceColor", []float64{0, 1, 0},
		"linestyle", "--", "MARKER", "square", "DisplayName", "data", "visible", "off")
	if err != nil {
		t.Fatal(err)
	}
	if ln.LineWidth != 2 || ln.Color != Solid(RGB(1, 0, 0)) || ln.MarkerSize != 9 || ln.MarkerFaceColor != Solid(RGB(0, 1, 0)) ||
		ln.LineStyle != "--" || ln.Marker != "s" || ln.DisplayName != "data" || !ln.Hidden {
		t.Errorf("line after SetAll: %+v", ln)
	}
	gets := []struct {
		name string
		want any
	}{
		{"linewidth", 2.0}, {"Color", []float64{1, 0, 0}}, {"LineStyle", "--"}, {"marker", "s"},
		{"visible", "off"}, {"markeredgecolor", "auto"}, {"xdata", []float64{1, 2}}, {"displayname", "data"},
	}
	for _, g := range gets {
		got, err := Get(ln, g.name)
		if err != nil || !reflect.DeepEqual(got, g.want) {
			t.Errorf("Get(line, %q) = %v, %v; want %v", g.name, got, err, g.want)
		}
	}

	ax := NewAxes()
	err = SetAll(ax, "XLim", []float64{0, 5}, "ylim", []float64{-1, 1}, "XScale", "log", "yscale", "linear",
		"XTick", []float64{3, 1, 2}, "XTickLabel", []string{"a", "b", "c"}, "ytick", []float64{0},
		"YTickLabel", "lo|hi", "Title", "T", "FontSize", 12, "Position", []float64{0.1, 0.1, 0.8, 0.8},
		"xlabel", "X", "ydir", "reverse", "box", "off", "xgrid", "on")
	if err != nil {
		t.Fatal(err)
	}
	if ax.XAxis.Lim != [2]float64{0, 5} || ax.XAxis.LimMode != Manual || ax.YAxis.Lim != [2]float64{-1, 1} ||
		ax.XAxis.Scale != Log || !reflect.DeepEqual(ax.XAxis.Ticks, []float64{1, 2, 3}) || ax.XAxis.TickMode != Manual ||
		!reflect.DeepEqual(ax.XAxis.TickLabels, []string{"a", "b", "c"}) || !reflect.DeepEqual(ax.YAxis.TickLabels, []string{"lo", "hi"}) ||
		ax.Title.Text != "T" || ax.FontSize != 12 || ax.Position != (Rect{0.1, 0.1, 0.8, 0.8}) || ax.PositionMode != Manual ||
		ax.XAxis.Label.Text != "X" || !ax.YAxis.Reversed || ax.Box || !ax.XAxis.Grid {
		t.Errorf("axes after SetAll: %+v", ax)
	}
	if v, _ := Get(ax, "xscale"); v != "log" {
		t.Errorf("xscale = %v", v)
	}
	if v, _ := Get(ax, "XLim"); !reflect.DeepEqual(v, []float64{0, 5}) {
		t.Errorf("xlim = %v", v)
	}

	fig := NewFigureN(4)
	if err := SetAll(fig, "Name", "My figure", "position", []float64{10, 10, 800, 600}, "color", "w"); err != nil {
		t.Fatal(err)
	}
	if fig.Name != "My figure" || fig.Width != 800 || fig.Height != 600 {
		t.Errorf("figure: %+v", fig)
	}
	if v, _ := Get(fig, "number"); v != 4.0 {
		t.Errorf("number = %v", v)
	}

	tx := NewText(1, 2, "hi")
	if err := SetAll(tx, "String", "there", "FontSize", 14, "HorizontalAlignment", "center", "rotation", 90, "position", []float64{3, 4}); err != nil {
		t.Fatal(err)
	}
	if tx.String != "there" || tx.FontSize != 14 || tx.HAlign != "center" || tx.Rotation != 90 || tx.X != 3 || tx.Y != 4 {
		t.Errorf("text: %+v", tx)
	}
	lg := &ax.Legend
	if err := SetAll(lg, "location", "SouthWest", "box", "off", "string", []string{"a"}); err != nil || lg.Location != "southwest" || lg.Box {
		t.Errorf("legend: %+v, %v", lg, err)
	}

	// errors
	var pe *PropertyError
	err = Set(ln, "NoSuchThing", 1)
	if !errors.Is(err, ErrUnknownProperty) || !errors.As(err, &pe) || pe.Object != "line" || pe.Name != "NoSuchThing" {
		t.Errorf("unknown property error = %v", err)
	}
	if _, err := Get(ax, "bogus"); !errors.Is(err, ErrUnknownProperty) {
		t.Errorf("Get unknown = %v", err)
	}
	bad := []struct {
		obj  any
		name string
		val  any
	}{
		{ln, "linewidth", "thick"}, {ln, "linewidth", -1}, {ln, "color", "nocolor"}, {ln, "linestyle", "~"},
		{ln, "marker", "Q"}, {ln, "visible", "maybe"}, {ax, "xlim", []float64{1}}, {ax, "xlim", []float64{2, 1}},
		{ax, "xscale", "cubic"}, {ax, "position", []float64{0, 0, 0, 1}}, {lg, "location", "middle"},
		{fig, "position", []float64{0, 0, -5, 10}}, {tx, "fontsize", 0},
	}
	for _, b := range bad {
		if err := Set(b.obj, b.name, b.val); !errors.Is(err, ErrBadPropertyValue) {
			t.Errorf("Set(%T, %q, %v) = %v, want a bad value error", b.obj, b.name, b.val, err)
		}
	}
	if ln.LineWidth != 2 {
		t.Error("a failed Set must not change the value")
	}
	if err := Set(fig, "number", 9); !errors.Is(err, ErrReadOnlyProperty) {
		t.Errorf("read-only: %v", err)
	}
	for _, obj := range []any{nil, 42, (*Line)(nil), "x"} {
		if err := Set(obj, "color", "r"); !errors.Is(err, ErrUnknownProperty) {
			t.Errorf("Set(%v): %v", obj, err)
		}
	}
	if err := SetAll(ln, "linewidth"); err == nil {
		t.Error("odd number of arguments should fail")
	}
	if !HasProperty(ln, "LineWidth") || HasProperty(ln, "xlim") || len(Properties(ax)) < 20 || Properties(3) != nil {
		t.Error("HasProperty / Properties wrong")
	}
	// every listed property of every type can be read
	for _, obj := range []any{fig, ax, lg, ln, tx, NewStairs(nil, nil), NewStem(nil, nil), NewErrorBar(nil, nil, nil, nil),
		NewScatter(nil, nil), NewBars(nil, [][]float64{{1}}, BarGrouped, 0, false)[0], NewAreas(nil, [][]float64{{1}}, 0)[0],
		NewPatch(nil, nil), NewXLine(1), NewImage(nil), NewContour(nil, nil, nil)} {
		for _, name := range Properties(obj) {
			if _, err := Get(obj, name); err != nil {
				t.Errorf("Get(%T, %q): %v", obj, name, err)
			}
		}
	}
}

func TestObjects(t *testing.T) {
	// grouped bars: three series side by side inside 0.8 of the spacing
	bars := NewBars(nil, [][]float64{{1, 2}, {3, 4}, {5, 6}}, BarGrouped, 0, false)
	r0, r2 := bars[0].Rects(), bars[2].Rects()
	if !near(r0[0].Pos0, 0.6) || !near(r2[0].Pos1, 1.4) || !near(r0[0].Pos1-r0[0].Pos0, 0.8/3) || r0[1].Val1 != 2 || r0[0].Val0 != 0 {
		t.Errorf("grouped rects: %+v %+v", r0, r2)
	}
	// stacked: positives go up, negatives down
	st := NewBars(nil, [][]float64{{1, -1}, {2, -2}, {-3, 3}}, BarStacked, 0, false)
	s1, s2 := st[1].Rects(), st[2].Rects()
	if s1[0].Val0 != 1 || s1[0].Val1 != 3 || s1[1].Val0 != -1 || s1[1].Val1 != -3 || s2[0].Val0 != 0 || s2[0].Val1 != -3 || s2[1].Val1 != 3 {
		t.Errorf("stacked rects: %+v %+v", s1, s2)
	}
	areas := NewAreas(nil, [][]float64{{1, 2}, {3, 4}}, 0)
	if !nearSlice(areas[1].Bottom, []float64{1, 2}) || !nearSlice(areas[1].Y, []float64{4, 6}) {
		t.Errorf("areas: %+v", areas[1])
	}
	xs, ys := StairsPoints([]float64{1, 2, 3}, []float64{5, 6, 7})
	if !nearSlice(xs, []float64{1, 2, 2, 3, 3}) || !nearSlice(ys, []float64{5, 5, 6, 6, 7}) {
		t.Errorf("StairsPoints = %v %v", xs, ys)
	}
	im := NewImage([][]float64{{1, 2, 3}, {4, 5, 6}})
	if x0, x1, y0, y1 := im.Extent(); x0 != 0.5 || x1 != 3.5 || y0 != 0.5 || y1 != 2.5 {
		t.Errorf("image extent: %g %g %g %g", x0, x1, y0, y1)
	}
	ax := NewAxes()
	ax.Add(im)
	if cl := ax.CLimits(); cl != [2]float64{1, 6} {
		t.Errorf("CLimits = %v", cl)
	}
	// a contour of a plane crosses every cell once
	c := NewContour(nil, nil, [][]float64{{0, 1, 2}, {0, 1, 2}, {0, 1, 2}})
	segs := c.Segments(0.5)
	if len(segs) != 2 {
		t.Fatalf("%d contour segments, want 2", len(segs))
	}
	for _, s := range segs {
		if !near(s[0], 1.5) || !near(s[2], 1.5) {
			t.Errorf("segment %v should lie on x = 1.5", s)
		}
	}
	if lv := c.LevelValues(); len(lv) != 10 || lv[0] <= 0 || lv[9] >= 2 {
		t.Errorf("levels = %v", lv)
	}
	// mismatched lengths are truncated, nil x counts from one
	ln := NewLine([]float64{1, 2, 3}, []float64{1, 2})
	if len(ln.X) != 2 || !nearSlice(NewLine(nil, []float64{7, 8}).X, []float64{1, 2}) {
		t.Error("NewLine length handling")
	}
}

func TestLegendItems(t *testing.T) {
	ax := NewAxes()
	a, b := NewLine(nil, []float64{1}), NewLine(nil, []float64{2})
	a.DisplayName = "first"
	ax.Add(a, NewText(0, 0, "note"), b)
	if ax.LegendItems() != nil {
		t.Error("an invisible legend has no items")
	}
	ax.Legend.Visible = true
	if it := ax.LegendItems(); len(it) != 1 || it[0].Label != "first" || it[0].Object != Object(a) {
		t.Errorf("items by display name = %v", it)
	}
	ax.Legend.Entries = []string{"A", "B", "C"}
	if it := ax.LegendItems(); len(it) != 2 || it[1].Label != "B" || it[1].Object != Object(b) {
		t.Errorf("items by entries = %v", it)
	}
	ax.Legend.Entries = nil
	a.DisplayName = ""
	if it := ax.LegendItems(); len(it) != 2 || it[0].Label != "data1" || it[1].Label != "data2" {
		t.Errorf("default items = %v", it)
	}
}

func TestAxisModes(t *testing.T) {
	ax := NewAxes()
	for _, m := range []string{"equal", "square", "tight", "ij", "off"} {
		if !ax.SetAxisMode(m) {
			t.Errorf("SetAxisMode(%q) not recognised", m)
		}
	}
	if !ax.Equal || !ax.Square || !ax.Tight || !ax.YAxis.Reversed || !ax.Hidden {
		t.Errorf("modes not applied: %+v", ax)
	}
	ax.SetAxisMode("xy")
	ax.SetAxisMode("on")
	ax.SetAxisMode("normal")
	ax.SetAxisMode("auto")
	if ax.Equal || ax.Square || ax.Tight || ax.YAxis.Reversed || ax.Hidden {
		t.Errorf("modes not reset: %+v", ax)
	}
	if ax.SetAxisMode("sideways") {
		t.Error("unknown mode accepted")
	}
	ax.SetGrid(true, true)
	if !ax.XAxis.Grid || !ax.YAxis.MinorGrid {
		t.Error("SetGrid")
	}
}
