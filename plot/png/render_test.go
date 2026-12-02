package png

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	stdpng "image/png"
	"math"
	"testing"
	"time"

	"github.com/gdey/goctave/plot"
)

// diagonal returns a 400x300 figure with one opaque red line from the
// lower left to the upper right corner of the plot box and fixed limits.
func diagonal() (*plot.Figure, *plot.Axes) {
	st := plot.NewState()
	ax := st.Gca()
	ax.NewPlot()
	ln := plot.NewLine([]float64{0, 1}, []float64{0, 1})
	ln.Color = plot.Solid(plot.RGB(1, 0, 0))
	ln.LineWidth = 2
	ln.DisplayName = "diag"
	ax.Add(ln)
	ax.XAxis.SetLim(0, 1)
	ax.YAxis.SetLim(0, 1)
	fig := st.Gcf()
	fig.Width, fig.Height = 400, 300
	return fig, ax
}

// plotBox returns the plot box of the first axes in device pixels.
func plotBox(t *testing.T, fig *plot.Figure, opts Options) image.Rectangle {
	t.Helper()
	fonts, err := newFontSet(&opts)
	if err != nil {
		t.Fatal(err)
	}
	s := opts.Scale
	if s == 0 {
		s = DefaultScale
	}
	c := &canvas{opts: opts, th: themeFor(opts.Theme), fig: fig, w: fig.Width, h: fig.Height, fonts: fonts}
	if opts.Width > 0 {
		c.w, c.h = opts.Width, opts.Height
	}
	p := c.layout()[0].plot
	r := func(v float64) int { return int(math.Round(v * s)) }
	return image.Rect(r(p.x), r(p.y), r(p.right()), r(p.bottom()))
}

func isRed(c color.RGBA) bool   { return c.R > 200 && c.G < 60 && c.B < 60 }
func reddish(c color.RGBA) bool { return int(c.R)-int(c.G) > 40 && int(c.R)-int(c.B) > 40 }

func countIn(img *image.RGBA, r image.Rectangle, pred func(color.RGBA) bool) int {
	n := 0
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if pred(img.RGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

func TestRenderStructure(t *testing.T) {
	fig, _ := diagonal()
	for _, scale := range []float64{1, 2, 3} {
		opts := Options{Scale: scale}
		var buf bytes.Buffer
		if err := Render(&buf, fig, opts); err != nil {
			t.Fatal(err)
		}
		dec, err := stdpng.Decode(&buf)
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		if got, want := dec.Bounds().Size(), image.Pt(int(400*scale), int(300*scale)); got != want {
			t.Fatalf("scale %v: size = %v, want %v", scale, got, want)
		}
		img, err := Image(fig, opts)
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		for _, q := range []image.Point{{0, 0}, {b.Max.X - 1, 0}, {0, b.Max.Y - 1}, {b.Max.X - 1, b.Max.Y - 1}} {
			if got := img.RGBAAt(q.X, q.Y); got != (color.RGBA{255, 255, 255, 255}) {
				t.Errorf("scale %v: corner %v = %v, want white", scale, q, got)
			}
		}
		box := plotBox(t, fig, opts)
		// the diagonal passes through these fractions of the plot box
		for _, f := range []float64{0.1, 0.25, 0.5, 0.75, 0.9} {
			x := box.Min.X + int(f*float64(box.Dx()))
			y := box.Max.Y - int(f*float64(box.Dy()))
			if countIn(img, image.Rect(x-1, y-1, x+2, y+2), isRed) == 0 {
				t.Errorf("scale %v: pixel (%d,%d) on the diagonal = %v, want red", scale, x, y, img.RGBAAt(x, y))
			}
			// well off the line the background shows
			if got := img.RGBAAt(x, y-int(40*scale)); reddish(got) {
				t.Errorf("scale %v: pixel above the diagonal is %v", scale, got)
			}
		}
		// the line is about 2pt*1.25+0.4 = 2.9 px wide: measure along a column
		x := box.Min.X + box.Dx()/2
		cover := 0.0
		for y := box.Min.Y + int(3*scale); y < box.Max.Y-int(3*scale); y++ { // without the frame
			c := img.RGBAAt(x, y)
			cover += float64(255-c.G) / 255
		}
		wantV := 2.9 * scale * math.Hypot(float64(box.Dx()), float64(box.Dy())) / float64(box.Dx())
		if math.Abs(cover-wantV) > 0.12*wantV+0.5 {
			t.Errorf("scale %v: vertical line coverage = %.2f px, want about %.2f", scale, cover, wantV)
		}
		// frame: the box edges are dark
		mid := box.Min.Y + box.Dy()/4
		if n := countIn(img, image.Rect(box.Min.X-2, mid, box.Min.X+2, mid+1), func(c color.RGBA) bool { return c.R < 80 }); n != int(scale) {
			t.Errorf("scale %v: left axis line is %d pixels wide, want %d", scale, n, int(scale))
		}
	}
}

func TestClipping(t *testing.T) {
	// A fat red line and red markers far beyond the limits must not leave
	// the plot box (plus the 0.75 px clip margin).
	st := plot.NewState()
	ax := st.Gca()
	ax.NewPlot()
	ln := plot.NewLine([]float64{-5, 0.5, 6, 0.5, -1e12, 1e300}, []float64{-5, 0.5, 7, -30, 0.2, 0.3})
	ln.Color = plot.Solid(plot.RGB(1, 0, 0))
	ln.LineWidth = 6
	ln.Marker = "o"
	ln.MarkerFaceColor = plot.Solid(plot.RGB(1, 0, 0))
	ax.Add(ln)
	p := plot.NewPatch([]float64{-3, 3, 3, -3}, []float64{0.4, 0.4, 0.6, 0.6})
	p.FaceColor = plot.Solid(plot.RGB(1, 0, 0))
	p.EdgeColor = plot.Solid(plot.RGB(1, 0, 0))
	ax.Add(p)
	ax.XAxis.SetLim(0, 1)
	ax.YAxis.SetLim(0, 1)
	fig := st.Gcf()
	fig.Width, fig.Height = 400, 300
	for _, scale := range []float64{1, 2} {
		opts := Options{Scale: scale}
		img, err := Image(fig, opts)
		if err != nil {
			t.Fatal(err)
		}
		box := plotBox(t, fig, opts)
		inside := countIn(img, box, isRed)
		if inside < box.Dx()*box.Dy()/10 {
			t.Errorf("scale %v: only %d red pixels inside the box", scale, inside)
		}
		grown := box.Inset(-int(math.Ceil(scale)) - 1)
		total := countIn(img, img.Bounds(), reddish)
		in := countIn(img, grown, reddish)
		if total != in {
			t.Errorf("scale %v: %d series pixels outside the plot box", scale, total-in)
		}
	}
}

func TestLegendAndThemes(t *testing.T) {
	fig, ax := diagonal()
	ax.Legend.Visible = true
	ax.Legend.Location = "northwest"
	ax.Title.Text = "Title"
	opts := Options{}
	img, err := Image(fig, opts)
	if err != nil {
		t.Fatal(err)
	}
	fonts, _ := newFontSet(&opts)
	c := &canvas{th: themeFor(ThemeLight), fig: fig, w: 400, h: 300, fonts: fonts}
	l := c.layout()[0]
	if len(l.items) != 1 {
		t.Fatalf("legend items = %d", len(l.items))
	}
	x, y := l.legendOrigin()
	leg := image.Rect(int(x*2), int(y*2), int((x+l.legW)*2), int((y+l.legH)*2))
	if n := countIn(img, leg.Inset(4), isRed); n < 40 {
		t.Errorf("legend swatch: %d red pixels", n)
	}
	dark := func(c color.RGBA) bool { return c.R < 110 && c.G < 110 && c.B < 110 }
	if n := countIn(img, leg.Inset(4), dark); n < 30 {
		t.Errorf("legend label: %d dark pixels", n)
	}
	// title text above the plot box
	box := plotBox(t, fig, opts)
	if n := countIn(img, image.Rect(box.Min.X, 0, box.Max.X, box.Min.Y-2), dark); n < 50 {
		t.Errorf("title: %d dark pixels", n)
	}

	d, err := Image(fig, Options{Theme: ThemeDark})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.RGBAAt(0, 0); got != (color.RGBA{0x1b, 0x1d, 0x23, 255}) {
		t.Errorf("dark background = %v", got)
	}
	if got := d.RGBAAt(box.Min.X+box.Dx()/4, box.Min.Y+box.Dy()*7/8); got != (color.RGBA{0x20, 0x23, 0x2a, 255}) {
		t.Errorf("dark plot background = %v", got)
	}
	tr, err := Image(fig, Options{Transparent: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := tr.RGBAAt(0, 0); got.A != 0 {
		t.Errorf("transparent corner = %v", got)
	}
	if got := tr.RGBAAt(box.Min.X+box.Dx()/4, box.Min.Y+box.Dy()*7/8); got.A != 0 {
		t.Errorf("transparent plot background = %v", got)
	}
	if n := countIn(tr, box, isRed); n == 0 {
		t.Error("transparent: no line")
	}
}

func TestDeterministic(t *testing.T) {
	build := func() *plot.Figure {
		fig, ax := diagonal()
		ax.Legend.Visible = true
		ax.Title.Text = `\alpha_1 + x^{2}`
		s := plot.NewScatter([]float64{0.2, 0.4, 0.8}, []float64{0.7, 0.1, 0.3})
		s.CData = []float64{1, 2, 3}
		s.Filled = true
		ax.Add(s)
		ax.Colorbar.Visible = true
		ax.SetGrid(true, true)
		return fig
	}
	a, err := RenderBytes(build(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		b, err := RenderBytes(build(), Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a, b) {
			t.Fatal("output differs between runs")
		}
	}
}

func TestTextMetrics(t *testing.T) {
	fs, err := newFontSet(&Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := func(s string, size float64, bold bool) float64 { return fs.labelWidth(s, "tex", size, bold) }
	if got := w("", 12, false); got != 0 {
		t.Errorf("empty width = %v", got)
	}
	a, ab := w("abc", 12, false), w("abcabc", 12, false)
	if !(a > 12 && a < 30) {
		t.Errorf(`width("abc", 12) = %v`, a)
	}
	if math.Abs(ab-2*a) > 1e-9 {
		t.Errorf("width is not additive: %v vs 2*%v", ab, a)
	}
	if got := w("abc", 24, false); math.Abs(got-2*a) > 1e-9 {
		t.Errorf("width does not scale with size: %v vs %v", got, 2*a)
	}
	if !(w("abc", 12, true) > a) {
		t.Error("bold is not wider than regular")
	}
	if !(w("iii", 12, false) < w("mmm", 12, false)) {
		t.Error("iii is not narrower than mmm")
	}
	if got, want := w("x^2", 12, false), w("x", 12, false)+scriptScale*w("2", 12, false); math.Abs(got-want) > 1e-9 {
		t.Errorf("superscript width = %v, want %v", got, want)
	}
	if got, want := w(`\alpha`, 12, false), w("α", 12, false); got != want || got <= 0 {
		t.Errorf("alpha width = %v, want %v", got, want)
	}
	if got, want := w("ab\nabcd", 12, false), w("abcd", 12, false); got != want {
		t.Errorf("multi-line width = %v, want %v", got, want)
	}
	if got := fs.labelWidth("x^2", "none", 12, false); !(got > w("x^2", 12, false)) {
		t.Errorf("interpreter none must keep the caret: %v", got)
	}
	// symbols the Go fonts lack get a stand-in instead of an empty box
	for _, r := range "αβγπσμΩ∞±×·≤≥≠≈∂∑∫√°←→∘∇∀∃" {
		if g := fs.regular.glyph(r); g.missing || len(g.segs) == 0 {
			t.Errorf("no glyph for %q", r)
		}
	}
	// drawn text covers the measured width
	st := plot.NewState()
	fig := st.Gcf()
	fig.Width, fig.Height = 300, 60
	img := image.NewRGBA(image.Rect(0, 0, 300, 60))
	c := &canvas{th: themeFor(ThemeLight), fig: fig, w: 300, h: 60, fonts: fs, p: &painter{img: img, s: 1}}
	const label = "Hamburgefons 0123"
	c.text(20, 40, label, textOpt{size: 20, fill: plot.RGB(0, 0, 0)})
	minX, maxX, minY, maxY := 300, 0, 60, 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 300; x++ {
			if img.RGBAAt(x, y).A > 40 {
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	want := fs.labelWidth(label, "tex", 20, false)
	if got := float64(maxX - minX + 1); math.Abs(got-want) > 4 {
		t.Errorf("drawn width = %v, measured %v", got, want)
	}
	if minX < 19 || minX > 23 {
		t.Errorf("text starts at x=%d, want about 20", minX)
	}
	if minY < 40-20 || maxY > 40+7 || maxY < 40 {
		t.Errorf("text spans y=%d..%d around baseline 40", minY, maxY)
	}
	// rotated by 90 degrees the same text runs upwards
	img2 := image.NewRGBA(image.Rect(0, 0, 60, 300))
	c.p = &painter{img: img2, s: 1}
	c.text(40, 280, label, textOpt{size: 20, rotate: 90, fill: plot.RGB(0, 0, 0)})
	minY, maxY = 300, 0
	for y := 0; y < 300; y++ {
		for x := 0; x < 60; x++ {
			if img2.RGBAAt(x, y).A > 40 {
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	if got := float64(maxY - minY + 1); math.Abs(got-want) > 4 || maxY > 282 {
		t.Errorf("rotated text spans y=%d..%d, want length %v ending at 280", minY, maxY, want)
	}
}

func TestLimits(t *testing.T) {
	fig, _ := diagonal()
	var se *SizeError
	_, err := Image(fig, Options{Width: 20000, Height: 20000})
	if !errors.As(err, &se) {
		t.Fatalf("big figure: err = %v, want *SizeError", err)
	}
	if se.Width != 40000 || se.Height != 40000 || se.MaxPixels != DefaultMaxPixels {
		t.Errorf("SizeError = %+v", se)
	}
	if _, err := Image(fig, Options{MaxPixels: 1000}); !errors.As(err, &se) {
		t.Errorf("MaxPixels: err = %v", err)
	}
	if _, err := Image(fig, Options{Scale: 1e9}); !errors.As(err, &se) {
		t.Errorf("huge scale: err = %v", err)
	}
	if _, err := Image(fig, Options{Width: math.Inf(1), Scale: math.NaN()}); err != nil {
		t.Errorf("invalid size/scale must fall back to defaults: %v", err)
	}
	if _, err := Image(nil, Options{}); err == nil {
		t.Error("nil figure: no error")
	}
	var fe *FontError
	if _, err := Image(fig, Options{FontRegular: []byte("junk")}); !errors.As(err, &fe) {
		t.Errorf("bad font: err = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RenderContext(ctx, &bytes.Buffer{}, fig, Options{}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: err = %v", err)
	}
}

// TestHostile renders figures with extreme data quickly and without
// panicking.
func TestHostile(t *testing.T) {
	st := plot.NewState()
	ax := st.Gca()
	ax.NewPlot()
	n := 300000
	x, y := make([]float64, n), make([]float64, n)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.Sin(float64(i) * 0.37)
	}
	y[10], y[20], x[30] = math.NaN(), math.Inf(1), math.Inf(-1)
	ln := plot.NewLine(x, y)
	ln.LineStyle = plot.DottedLine
	ln.Marker = "*"
	ax.Add(ln)
	far := plot.NewLine([]float64{-1e300, 1e300, 5, 1e18}, []float64{-1e300, 1e300, -1e18, 3})
	far.LineStyle = plot.DashDotLine
	far.LineWidth = 1e9
	ax.Add(far)
	tx := plot.NewText(100, 0, "big")
	tx.FontSize = 1e9
	tx.Rotation = 33
	ax.Add(tx)
	sc := plot.NewScatter([]float64{1, 2, 3}, []float64{0, 0.5, -0.5})
	sc.Sizes = []float64{1e30, math.NaN(), -4}
	ax.Add(sc)
	ax.XAxis.SetLim(0, 1000) // zoomed in: most of the data is far outside
	fig := st.Gcf()
	start := time.Now()
	if _, err := Image(fig, Options{Scale: 1}); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 20*time.Second {
		t.Errorf("hostile figure took %v", d)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond)
	if _, err := ImageContext(ctx, fig, Options{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("deadline: err = %v", err)
	}
}

func TestChain(t *testing.T) {
	a, b, c, d, e := pt{0, 0}, pt{1, 0}, pt{1, 1}, pt{0, 1}, pt{5, 5}
	tests := []struct {
		name string
		segs [][2]pt
		want [][]pt
	}{
		{"empty", nil, nil},
		{"open, out of order", [][2]pt{{b, c}, {a, b}, {d, c}}, [][]pt{{a, b, c, d}}},
		{"closed", [][2]pt{{a, b}, {b, c}, {c, d}, {d, a}}, [][]pt{{a, b, c, d, a}}},
		{"two pieces", [][2]pt{{a, b}, {d, e}}, [][]pt{{a, b}, {d, e}}},
	}
	for _, tc := range tests {
		got := chain(tc.segs)
		if len(got) != len(tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
			continue
		}
		for i := range got {
			if len(got[i]) != len(tc.want[i]) {
				t.Errorf("%s: line %d = %v, want %v", tc.name, i, got[i], tc.want[i])
				continue
			}
			for j := range got[i] {
				if got[i][j] != tc.want[i][j] {
					t.Errorf("%s: line %d = %v, want %v", tc.name, i, got[i], tc.want[i])
					break
				}
			}
		}
	}
}

func TestDashes(t *testing.T) {
	// A dashed horizontal line alternates between ink and gaps with the
	// period of the SVG dash pattern (6u + 3.5u, u = line width).
	img := image.NewRGBA(image.Rect(0, 0, 400, 20))
	p := &painter{img: img, s: 1}
	if !p.beginAll() {
		t.Fatal("begin")
	}
	p.strokeStyled([]pt{{0, 10}, {400, 10}}, 2, plot.DashedLine, false)
	p.fill(plot.RGB(0, 0, 0))
	runs, on := 0, false
	ink := 0
	for x := 0; x < 400; x++ {
		v := img.RGBAAt(x, 10).A > 128
		if v {
			ink++
		}
		if v && !on {
			runs++
		}
		on = v
	}
	if want := int(math.Ceil(400 / 19.0)); runs != want {
		t.Errorf("dashes = %d, want %d", runs, want)
	}
	if want := 400 * 12.0 / 19; math.Abs(float64(ink)-want) > 8 {
		t.Errorf("ink = %d px, want about %.0f", ink, want)
	}
	if dashes(plot.SolidLine, 2) != nil || len(dashes(plot.DashDotLine, 1)) != 4 || len(dashes(plot.DottedLine, 1)) != 2 {
		t.Error("dash patterns")
	}
}
