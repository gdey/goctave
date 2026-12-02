package svg_test

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/gdey/goctave/plot"
	"github.com/gdey/goctave/plot/svg"
)

func linspace(a, b float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = a + (b-a)*float64(i)/float64(n-1)
	}
	return out
}

func mapf(x []float64, f func(float64) float64) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = f(v)
	}
	return out
}

// lcg is a tiny deterministic pseudo random generator for test data.
type lcg uint64

func (g *lcg) float() float64 {
	*g = *g*6364136223846793005 + 1442695040888963407
	return float64(uint64(*g)>>11) / float64(1<<53)
}

// normal returns an approximately normal variate (sum of uniforms).
func (g *lcg) normal() float64 {
	s := 0.0
	for i := 0; i < 12; i++ {
		s += g.float()
	}
	return s - 6
}

type galleryItem struct {
	name string
	opts svg.Options
	fig  *plot.Figure
}

func mustSpec(t testing.TB, s string) plot.LineSpec {
	t.Helper()
	sp, err := plot.ParseLineSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	return sp
}

func addLine(t testing.TB, ax *plot.Axes, x, y []float64, spec string, pairs ...any) *plot.Line {
	t.Helper()
	ln := plot.NewLine(x, y)
	sp := mustSpec(t, spec)
	sp.Apply(&ln.LineProps)
	if sp.HasDisplayName {
		ln.DisplayName = sp.DisplayName
	}
	if err := plot.SetAll(ln, pairs...); err != nil {
		t.Fatal(err)
	}
	ax.Add(ln)
	return ln
}

// gallery builds the example figures through the public API, the way the
// Octave built-ins will.
func gallery(t testing.TB) []galleryItem {
	var items []galleryItem
	add := func(name string, opts svg.Options, build func(st *plot.State)) {
		st := plot.NewState()
		build(st)
		items = append(items, galleryItem{name: name, opts: opts, fig: st.Gcf()})
	}
	x := linspace(0, 2*math.Pi, 200)

	add("01_sincos_legend", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		addLine(t, ax, x, mapf(x, math.Sin), "-;sin(x);", "linewidth", 1.5)
		addLine(t, ax, x, mapf(x, math.Cos), "--;cos(x);", "linewidth", 1.5)
		ax.Title.Text = "Sine and cosine"
		ax.XAxis.Label.Text = "x (rad)"
		ax.YAxis.Label.Text = "amplitude"
		ax.SetGrid(true, false)
		ax.Legend.Visible = true
	})

	add("02_markers_linestyles", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		xs := linspace(0, 10, 11)
		specs := []string{"r-o", "g--s", "b:d", "m-.^", "kx", "c*", "-v", "p-", "h--", "+", "."}
		for i, sp := range specs {
			k := float64(i)
			ln := addLine(t, ax, xs, mapf(xs, func(v float64) float64 { return k + 0.5*math.Sin(v+k) }), sp)
			ln.DisplayName = sp
		}
		_ = plot.Set(ax.Objects[0], "MarkerFaceColor", "r")
		_ = plot.Set(ax.Objects[1], "MarkerFaceColor", []float64{0.7, 1, 0.7})
		ax.Title.Text = "Markers and line styles"
		ax.Legend.Visible = true
		ax.Legend.Location = "northeastoutside"
	})

	add("03_scatter", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		g := lcg(7)
		n := 150
		sx, sy, sz, sc := make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)
		for i := 0; i < n; i++ {
			sx[i] = g.normal()
			sy[i] = 0.6*sx[i] + 0.6*g.normal()
			sz[i] = 15 + 120*g.float()
			sc[i] = math.Hypot(sx[i], sy[i])
		}
		s := plot.NewScatter(sx, sy)
		s.Sizes, s.CData, s.Filled = sz, sc, true
		ax.Add(s)
		ax.Colorbar.Visible = true
		ax.Title.Text = "Scatter with sizes and colours"
		ax.XAxis.Label.Text = "x"
		ax.YAxis.Label.Text = "y"
		ax.SetGrid(true, false)
	})

	add("04_bar_grouped", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		bars := plot.NewBars(nil, [][]float64{{3, 5, -2, 4, 6}, {2, -1, 4, 3, 5}, {1, 2, 3, -3, 2}}, plot.BarGrouped, 0, false)
		for i, b := range bars {
			b.DisplayName = []string{"alpha", "beta", "gamma"}[i]
			ax.Add(b)
		}
		ax.XAxis.SetTicks([]float64{1, 2, 3, 4, 5})
		ax.XAxis.SetTickLabels([]string{"Mon", "Tue", "Wed", "Thu", "Fri"})
		ax.Title.Text = "Grouped bars with negative values"
		ax.Legend.Visible = true
		ax.Legend.Location = "southwest"
		ax.YAxis.Grid = true
	})

	add("05_bar_stacked", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		bars := plot.NewBars([]float64{2018, 2019, 2020, 2021, 2022, 2023}, [][]float64{{3, 5, 2, 4, 6, 5}, {2, 1, 4, 3, 5, 4}, {1, 2, 3, 3, 2, 4}}, plot.BarStacked, 0, false)
		for i, b := range bars {
			b.DisplayName = []string{"coal", "gas", "wind"}[i]
			ax.Add(b)
		}
		ax.Title.Text = "Stacked bars"
		ax.YAxis.Label.Text = "TWh"
		ax.Legend.Visible = true
		ax.Legend.Location = "northwest"
	})

	add("06_histogram", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		g := lcg(42)
		data := make([]float64, 2000)
		for i := range data {
			data[i] = 5 + 2*g.normal()
		}
		counts, centers := plot.Histogram(data, 25)
		bars := plot.NewBars(centers, [][]float64{counts}, plot.BarGrouped, 1, false)
		ax.Add(bars[0])
		ax.Title.Text = "Histogram of 2000 samples"
		ax.XAxis.Label.Text = "value"
		ax.YAxis.Label.Text = "count"
	})

	add("07_subplots", svg.Options{}, func(st *plot.State) {
		funcs := []struct {
			name string
			f    func(float64) float64
		}{
			{"sin(x)", math.Sin}, {"cos(2x)", func(v float64) float64 { return math.Cos(2 * v) }},
			{"x^2", func(v float64) float64 { return v * v }}, {"1000 e^{-x}", func(v float64) float64 { return 1000 * math.Exp(-v) }},
		}
		for i, fn := range funcs {
			ax, err := st.Subplot(2, 2, i+1)
			if err != nil {
				t.Fatal(err)
			}
			ax.NewPlot()
			addLine(t, ax, x, mapf(x, fn.f), "-", "linewidth", 1.2)
			ax.Title.Text = fn.name
			ax.XAxis.Label.Text = "x"
			ax.YAxis.Label.Text = "y"
			ax.SetGrid(true, false)
		}
	})

	add("08_semilogy", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		xs := linspace(0, 10, 60)
		addLine(t, ax, xs, mapf(xs, func(v float64) float64 { return math.Exp(v) }), "-;e^x;", "linewidth", 1.5)
		addLine(t, ax, xs, mapf(xs, func(v float64) float64 { return math.Exp(-v) * 100 }), "--;100 e^{-x};", "linewidth", 1.5)
		ax.YAxis.Scale = plot.Log
		ax.SetGrid(true, false)
		ax.Title.Text = "semilogy"
		ax.XAxis.Label.Text = "x"
		ax.Legend.Visible = true
		ax.Legend.Location = "north"
	})

	add("09_loglog", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		f := make([]float64, 80)
		for i := range f {
			f[i] = math.Pow(10, -1+4*float64(i)/79)
		}
		addLine(t, ax, f, mapf(f, func(v float64) float64 { return 1 / math.Sqrt(1+v*v) }), "-;|H(f)|;", "linewidth", 1.5)
		addLine(t, ax, f, mapf(f, func(v float64) float64 { return 1 / (1 + v*v) }), "-.;|H(f)|^2;", "linewidth", 1.5)
		ax.XAxis.Scale, ax.YAxis.Scale = plot.Log, plot.Log
		ax.SetGrid(true, false)
		ax.Title.Text = "Low-pass filter response"
		ax.XAxis.Label.Text = "f / f_c"
		ax.YAxis.Label.Text = "gain"
		ax.Legend.Visible = true
		ax.Legend.Location = "southwest"
	})

	add("10_errorbar", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		xs := linspace(1, 10, 10)
		ys := mapf(xs, func(v float64) float64 { return 2 + math.Sqrt(v) })
		g := lcg(3)
		e := mapf(xs, func(float64) float64 { return 0.15 + 0.4*g.float() })
		eb := plot.NewErrorBar(xs, ys, e, e)
		eb.Marker = "o"
		eb.MarkerFaceColor = plot.Solid(plot.White)
		eb.LineWidth = 1
		eb.DisplayName = "measurement"
		ax.Add(eb)
		eb2 := plot.NewErrorBar(xs, mapf(ys, func(v float64) float64 { return v - 1.5 }), mapf(e, func(v float64) float64 { return v / 2 }), e)
		eb2.XNeg, eb2.XPos = mapf(xs, func(float64) float64 { return 0.25 }), mapf(xs, func(float64) float64 { return 0.25 })
		eb2.LineStyle = plot.NoLine
		eb2.Marker = "s"
		eb2.DisplayName = "x and y errors"
		ax.Add(eb2)
		ax.Title.Text = "Error bars"
		ax.Legend.Visible = true
		ax.Legend.Location = "northwest"
	})

	add("11_area", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		xs := linspace(0, 10, 50)
		areas := plot.NewAreas(xs, [][]float64{
			mapf(xs, func(v float64) float64 { return 1 + 0.5*math.Sin(v) }),
			mapf(xs, func(v float64) float64 { return 1.5 + 0.5*math.Cos(v/2) }),
			mapf(xs, func(v float64) float64 { return 0.8 + 0.08*v }),
		}, 0)
		for i, a := range areas {
			a.DisplayName = []string{"first", "second", "third"}[i]
			ax.Add(a)
		}
		ax.Tight = true
		ax.Title.Text = "Stacked area"
		ax.Legend.Visible = true
		ax.Legend.Location = "northwest"
	})

	add("12_stairs_stem", svg.Options{}, func(st *plot.State) {
		xs := linspace(0, 2*math.Pi, 25)
		ax, _ := st.Subplot(2, 1, 1)
		ax.NewPlot()
		s := plot.NewStairs(xs, mapf(xs, math.Sin))
		s.LineWidth = 1.2
		ax.Add(s)
		ax.Title.Text = "stairs"
		ax, _ = st.Subplot(2, 1, 2)
		ax.NewPlot()
		sm := plot.NewStem(xs, mapf(xs, math.Cos))
		ax.Add(sm)
		sm.MarkerFaceColor = sm.Color // filled markers in the line colour
		ax.Title.Text = "stem"
	})

	add("13_imagesc_colorbar", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		n := 40
		z := make([][]float64, n)
		for r := range z {
			z[r] = make([]float64, n)
			for q := range z[r] {
				u, v := float64(q-n/2)/6, float64(r-n/2)/6
				z[r][q] = math.Sin(u)*math.Cos(v) + 0.3*u
			}
		}
		ax.Add(plot.NewImage(z))
		ax.SetAxisMode("ij")
		ax.SetAxisMode("tight")
		ax.Colorbar.Visible = true
		ax.Title.Text = "imagesc with colorbar"
	})

	add("14_text_tex", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		xs := linspace(-3, 3, 200)
		addLine(t, ax, xs, mapf(xs, func(v float64) float64 { return math.Exp(-v * v / 2) }), "-", "linewidth", 1.5)
		ax.Title.Text = `Gaussian: f(x) = e^{-x^2 / 2\sigma^2}, \sigma = 1`
		ax.XAxis.Label.Text = `x / \sigma`
		ax.YAxis.Label.Text = `f(x) \cdot \surd{2\pi}`
		tx := plot.NewText(0.1, 0.96, `\leftarrow maximum at \mu = 0`)
		ax.Add(tx)
		t2 := plot.NewText(1, math.Exp(-0.5), `  inflection (x = \pm\sigma)`)
		ax.Add(t2)
		mk := plot.NewLine([]float64{-1, 1}, []float64{math.Exp(-0.5), math.Exp(-0.5)})
		sp := mustSpec(t, "ro")
		sp.Apply(&mk.LineProps)
		mk.MarkerFaceColor = plot.Solid(plot.RGB(1, 0, 0))
		ax.Add(mk)
		t3 := plot.NewText(-2.9, 0.9, "A_1 & B_{22} < C^{n+1}\n{\\bf bold} and {\\it italic} text")
		ax.Add(t3)
		t4 := plot.NewText(-2, 0.3, "rotated 45\\circ")
		t4.Rotation = 45
		t4.Color = plot.Solid(plot.RGB(0, 0.5, 0))
		ax.Add(t4)
		rl := plot.NewYLine(0.5)
		rl.LineStyle = plot.DottedLine
		rl.Label = "half maximum"
		ax.Add(rl)
	})

	add("15_axis_equal_circle", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		th := linspace(0, 2*math.Pi, 181)
		addLine(t, ax, mapf(th, math.Cos), mapf(th, math.Sin), "-", "linewidth", 1.5)
		p := plot.NewPatch(mapf(th, func(a float64) float64 { return 0.5 * math.Cos(a) }), mapf(th, func(a float64) float64 { return 0.5 * math.Sin(a) }))
		p.FaceColor = plot.Solid(plot.RGB(0.93, 0.69, 0.13))
		p.FaceAlpha = 0.5
		ax.Add(p)
		ax.SetAxisMode("equal")
		ax.SetGrid(true, false)
		ax.Title.Text = "axis equal: a circle stays round"
	})

	add("16_dark_theme", svg.Options{Theme: svg.ThemeDark}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		addLine(t, ax, x, mapf(x, math.Sin), "-;sin;", "linewidth", 1.5)
		addLine(t, ax, x, mapf(x, math.Cos), "-;cos;", "linewidth", 1.5)
		addLine(t, ax, x, mapf(x, func(v float64) float64 { return math.Sin(2*v) / 2 }), "k--;black spec;", "linewidth", 1.5)
		addLine(t, ax, x, mapf(x, func(v float64) float64 { return math.Cos(3*v) / 3 }), "b:;blue spec;", "linewidth", 1.5)
		ax.Title.Text = "Dark theme"
		ax.XAxis.Label.Text = "x"
		ax.YAxis.Label.Text = "y"
		ax.SetGrid(true, false)
		ax.Legend.Visible = true
		ax.Legend.Location = "southwest"
	})

	add("17_contour", svg.Options{}, func(st *plot.State) {
		ax := st.Gca()
		ax.NewPlot()
		gx := linspace(-2, 2, 60)
		gy := linspace(-2, 2, 60)
		z := make([][]float64, len(gy))
		for r, yv := range gy {
			z[r] = make([]float64, len(gx))
			for q, xv := range gx {
				z[r][q] = xv * math.Exp(-xv*xv-yv*yv)
			}
		}
		ax.Add(plot.NewContour(gx, gy, z))
		ax.Colorbar.Visible = true
		ax.Title.Text = "contour of x e^{-x^2-y^2}"
	})

	add("18_large_values_barh", svg.Options{}, func(st *plot.State) {
		ax, _ := st.Subplot(1, 2, 1)
		ax.NewPlot()
		xs := linspace(0, 1, 50)
		addLine(t, ax, xs, mapf(xs, func(v float64) float64 { return 3.2e6 * v * v }), "-")
		ax.Title.Text = "common exponent"
		ax, _ = st.Subplot(1, 2, 2)
		ax.NewPlot()
		for _, b := range plot.NewBars(nil, [][]float64{{3, 7, 5, 2}}, plot.BarGrouped, 0, true) {
			ax.Add(b)
		}
		ax.YAxis.SetTicks([]float64{1, 2, 3, 4})
		ax.YAxis.SetTickLabels([]string{"north", "east", "south", "west"})
		ax.Title.Text = "barh"
	})
	return items
}

// TestGallery writes the example figures as SVG files into the directory
// named by GOCTAVE_GALLERY_DIR; it is skipped when the variable is unset.
func TestGallery(t *testing.T) {
	dir := os.Getenv("GOCTAVE_GALLERY_DIR")
	if dir == "" {
		t.Skip("GOCTAVE_GALLERY_DIR not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, it := range gallery(t) {
		s, err := svg.RenderString(it.fig, it.opts)
		if err != nil {
			t.Fatalf("%s: %v", it.name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, it.name+".svg"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
