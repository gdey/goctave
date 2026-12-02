package svg_test

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"image/png"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/gdey/goctave/plot"
	"github.com/gdey/goctave/plot/svg"
)

// node is a parsed SVG element.
type node struct {
	name     string
	attr     map[string]string
	text     string // all character data inside, including nested elements
	parent   *node
	children []*node
}

func (n *node) class() string { return n.attr["class"] }

func (n *node) hasClass(c string) bool {
	for _, f := range strings.Fields(n.class()) {
		if f == c {
			return true
		}
	}
	return false
}

// find returns the descendants matching element name ("" for any) and
// class ("" for any).
func (n *node) find(name, class string) []*node {
	var out []*node
	var walk func(*node)
	walk = func(m *node) {
		for _, c := range m.children {
			if (name == "" || c.name == name) && (class == "" || c.hasClass(class)) {
				out = append(out, c)
			}
			walk(c)
		}
	}
	walk(n)
	return out
}

func texts(nodes []*node) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, n.text)
	}
	return out
}

// parse checks that s is well-formed XML and returns its tree.
func parse(t testing.TB, s string) *node {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(s))
	root := &node{name: "#document"}
	cur := root
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("output is not well-formed XML: %v\n%s", err, head(s))
		}
		switch tk := tok.(type) {
		case xml.StartElement:
			n := &node{name: tk.Name.Local, attr: map[string]string{}, parent: cur}
			for _, a := range tk.Attr {
				n.attr[a.Name.Local] = a.Value
			}
			cur.children = append(cur.children, n)
			cur = n
		case xml.EndElement:
			cur = cur.parent
		case xml.CharData:
			for p := cur; p != nil; p = p.parent {
				p.text += string(tk)
			}
		}
	}
	if cur != root || len(root.children) != 1 || root.children[0].name != "svg" {
		t.Fatalf("expected a single <svg> root element")
	}
	return root.children[0]
}

func head(s string) string {
	if len(s) > 600 {
		return s[:600] + "..."
	}
	return s
}

func render(t testing.TB, fig *plot.Figure, opts svg.Options) (string, *node) {
	t.Helper()
	s, err := svg.RenderString(fig, opts)
	if err != nil {
		t.Fatal(err)
	}
	return s, parse(t, s)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestGalleryWellFormedAndDeterministic(t *testing.T) {
	for _, it := range gallery(t) {
		a, root := render(t, it.fig, it.opts)
		b, _ := svg.RenderString(it.fig, it.opts)
		if a != b {
			t.Errorf("%s: rendering twice gave different output", it.name)
		}
		if root.attr["viewBox"] != "0 0 560 420" || root.attr["width"] != "560" || root.attr["height"] != "420" {
			t.Errorf("%s: size attributes %v", it.name, root.attr)
		}
		if len(root.find("g", "axes")) != len(it.fig.Axes) {
			t.Errorf("%s: %d axes groups, want %d", it.name, len(root.find("g", "axes")), len(it.fig.Axes))
		}
		// self-contained: no scripts, no external references
		if len(root.find("script", "")) > 0 || strings.Contains(a, "http://") && strings.Count(a, "http://") != 2 {
			t.Errorf("%s: output must be self-contained", it.name)
		}
		// every clip-path reference resolves, ids are unique
		ids := map[string]bool{}
		for _, n := range append(root.find("", ""), root) {
			if id := n.attr["id"]; id != "" {
				if ids[id] {
					t.Errorf("%s: duplicate id %q", it.name, id)
				}
				ids[id] = true
			}
		}
		for _, n := range root.find("", "") {
			if cp := n.attr["clip-path"]; cp != "" {
				id := strings.TrimSuffix(strings.TrimPrefix(cp, "url(#"), ")")
				if !ids[id] {
					t.Errorf("%s: clip-path %q does not resolve", it.name, cp)
				}
			}
		}
		// pixel coordinates carry at most two decimals
		for _, n := range root.find("path", "line") {
			for _, f := range strings.FieldsFunc(n.attr["d"], func(r rune) bool { return r == ' ' || r == 'M' || r == 'L' }) {
				if i := strings.IndexByte(f, '.'); i >= 0 && len(f)-i-1 > 2 {
					t.Fatalf("%s: coordinate %q has more than two decimals", it.name, f)
				}
			}
		}
	}
}

func sincos(t testing.TB) *plot.Figure {
	st := plot.NewState()
	ax := st.Gca()
	ax.NewPlot()
	x := linspace(0, 10, 101)
	addLine(t, ax, x, mapf(x, math.Sin), "-;sin;")
	addLine(t, ax, x, mapf(x, math.Cos), "r--o;cos;")
	ax.Title.Text = "Trig"
	ax.XAxis.Label.Text = "time"
	ax.YAxis.Label.Text = "value"
	ax.Legend.Visible = true
	ax.SetGrid(true, false)
	return st.Gcf()
}

func TestLineStructure(t *testing.T) {
	_, root := render(t, sincos(t), svg.Options{})
	series := root.find("g", "series")
	if len(series) != 2 || !series[0].hasClass("line") {
		t.Fatalf("%d series groups", len(series))
	}
	if series[0].attr["data-name"] != "sin" || series[1].attr["data-name"] != "cos" || series[1].attr["data-index"] != "1" {
		t.Errorf("series attributes: %v %v", series[0].attr, series[1].attr)
	}
	l0, l1 := series[0].find("path", "line"), series[1].find("path", "line")
	if len(l0) != 1 || len(l1) != 1 {
		t.Fatalf("each line series needs exactly one line path, got %d and %d", len(l0), len(l1))
	}
	if l0[0].attr["stroke"] != "#0072bd" || l0[0].attr["stroke-dasharray"] != "" || l0[0].attr["fill"] != "none" {
		t.Errorf("first line attributes: %v", l0[0].attr)
	}
	if l1[0].attr["stroke"] != "#ff0000" || l1[0].attr["stroke-dasharray"] == "" {
		t.Errorf("second line attributes: %v", l1[0].attr)
	}
	if n := strings.Count(l0[0].attr["d"], "M"); n != 1 {
		t.Errorf("a line without gaps should be one sub-path, got %d", n)
	}
	// clipping: the line is clipped to the axes box, the clip path exists
	if l0[0].attr["clip-path"] != "url(#fig1-ax1-clip)" {
		t.Errorf("clip-path = %q", l0[0].attr["clip-path"])
	}
	cps := root.find("clipPath", "")
	if len(cps) != 1 || cps[0].attr["id"] != "fig1-ax1-clip" || len(cps[0].find("rect", "")) != 1 {
		t.Errorf("clipPath elements: %v", cps)
	}
	// markers are shapes in one path, not glyphs: 101 circles of two arcs
	mk := series[1].find("path", "markers")
	if len(mk) != 1 || strings.Count(mk[0].attr["d"], "a") != 2*101 {
		t.Errorf("markers path wrong")
	}
	if len(series[0].find("path", "markers")) != 0 {
		t.Error("a line without marker must not draw markers")
	}
	// title, labels
	if got := texts(root.find("text", "title")); len(got) != 1 || got[0] != "Trig" {
		t.Errorf("title = %v", got)
	}
	if got := texts(root.find("text", "xlabel")); len(got) != 1 || got[0] != "time" {
		t.Errorf("xlabel = %v", got)
	}
	yl := root.find("text", "ylabel")
	if len(yl) != 1 || yl[0].text != "value" || !strings.HasPrefix(yl[0].attr["transform"], "rotate(-90 ") {
		t.Errorf("ylabel = %v", yl)
	}
	// tick labels: x 0:2:10, y -1:0.5:1
	xa, ya := root.find("g", "x-axis"), root.find("g", "y-axis")
	if len(xa) != 1 || len(ya) != 1 {
		t.Fatal("axis groups missing")
	}
	if got := strings.Join(texts(xa[0].find("text", "tick-label")), " "); got != "0 2 4 6 8 10" {
		t.Errorf("x tick labels = %q", got)
	}
	if got := strings.Join(texts(ya[0].find("text", "tick-label")), " "); got != "-1 -0.5 0 0.5 1" {
		t.Errorf("y tick labels = %q", got)
	}
	// legend
	lg := root.find("g", "legend")
	if len(lg) != 1 || len(lg[0].find("rect", "legend-box")) != 1 {
		t.Fatal("legend missing")
	}
	if got := strings.Join(texts(lg[0].find("text", "legend-label")), ","); got != "sin,cos" {
		t.Errorf("legend labels = %q", got)
	}
	entries := lg[0].find("g", "legend-entry")
	if len(entries) != 2 || len(entries[0].find("path", "line")) != 1 || len(entries[1].find("path", "markers")) != 1 {
		t.Error("legend entries need a line sample, and a marker sample for the second")
	}
	// legend sits in the top right corner of the plot box by default
	box := lg[0].find("rect", "legend-box")[0]
	frame := root.find("rect", "axes-box")[0]
	if num(box, "x")+num(box, "width") > num(frame, "x")+num(frame, "width") || num(box, "x") < num(frame, "x")+num(frame, "width")/2 ||
		num(box, "y") < num(frame, "y") || num(box, "y") > num(frame, "y")+num(frame, "height")/2 {
		t.Error("legend is not in the north-east corner")
	}
	// grid
	if g := root.find("path", "grid-major"); len(g) != 1 || strings.Count(g[0].attr["d"], "M") != 4+3 {
		t.Errorf("grid lines wrong")
	}
	// accessibility titles
	if tt := root.find("title", ""); len(tt) != 3 || tt[0].text != "Figure 1" {
		t.Errorf("title elements = %v", texts(tt))
	}
}

func num(n *node, attr string) float64 {
	var v float64
	var frac, div float64 = 0, 1
	neg, dot := false, false
	for _, r := range n.attr[attr] {
		switch {
		case r == '-':
			neg = true
		case r == '.':
			dot = true
		case dot:
			div *= 10
			frac += float64(r-'0') / div
		default:
			v = v*10 + float64(r-'0')
		}
	}
	v += frac
	if neg {
		v = -v
	}
	return v
}

func TestLegendLocations(t *testing.T) {
	for _, loc := range plot.LegendLocations() {
		fig := sincos(t)
		fig.Axes[0].Legend.Location = loc
		_, root := render(t, fig, svg.Options{})
		box := root.find("rect", "legend-box")[0]
		frame := root.find("rect", "axes-box")[0]
		bx, by, bw, bh := num(box, "x"), num(box, "y"), num(box, "width"), num(box, "height")
		fx, fy, fw, fh := num(frame, "x"), num(frame, "y"), num(frame, "width"), num(frame, "height")
		if bx < 0 || by < 0 || bx+bw > 560 || by+bh > 420 {
			t.Errorf("%s: legend outside the figure", loc)
		}
		insideBox := bx >= fx && bx+bw <= fx+fw && by >= fy && by+bh <= fy+fh
		overlaps := bx < fx+fw && fx < bx+bw && by < fy+fh && fy < by+bh
		if strings.HasSuffix(loc, "outside") {
			if overlaps {
				t.Errorf("%s: legend overlaps the plot box", loc)
			}
			continue
		}
		if !insideBox {
			t.Errorf("%s: legend not inside the plot box", loc)
		}
		cx, cy := bx+bw/2-(fx+fw/2), by+bh/2-(fy+fh/2)
		if strings.Contains(loc, "west") && cx >= 0 || strings.Contains(loc, "east") && cx <= 0 ||
			strings.Contains(loc, "north") && cy >= 0 || strings.Contains(loc, "south") && cy <= 0 {
			t.Errorf("%s: legend on the wrong side (%g, %g)", loc, cx, cy)
		}
	}
}

func TestNaNGaps(t *testing.T) {
	nan := math.NaN()
	fig := plot.NewFigureN(1)
	ax := fig.Gca()
	ax.Add(plot.NewLine(nil, []float64{1, 2, nan, 4, 5, 6, math.Inf(1), 8, 9, nan, 11}))
	_, root := render(t, fig, svg.Options{})
	lines := root.find("path", "line")
	if len(lines) != 1 {
		t.Fatalf("%d line paths", len(lines))
	}
	// three runs of two or more points; the lone last point draws nothing
	if n := strings.Count(lines[0].attr["d"], "M"); n != 3 {
		t.Errorf("NaN / Inf should split the line into 3 segments, got %d: %s", n, lines[0].attr["d"])
	}
	// non-positive values are gaps on a log axis
	ax.Objects = nil
	ax.YAxis.Scale = plot.Log
	ax.Add(plot.NewLine(nil, []float64{1, 10, 0, 100, 1000, -5, 10, 1}))
	_, root = render(t, fig, svg.Options{})
	if n := strings.Count(root.find("path", "line")[0].attr["d"], "M"); n != 3 {
		t.Errorf("log axis: got %d segments, want 3", n)
	}
	if tl := root.find("g", "y-axis")[0].find("tspan", ""); len(tl) == 0 {
		t.Error("log tick labels should use superscript tspans")
	}
}

func TestTextEscaping(t *testing.T) {
	fig := plot.NewFigureN(1)
	fig.Name = `<script>alert("x")</script>`
	ax := fig.Gca()
	ln := plot.NewLine(nil, []float64{1, 2})
	ln.DisplayName = `a < b & "c"`
	ln.Tag = `t&g`
	ax.Add(ln, plot.NewText(1.5, 1.5, "1 < 2 && 3 > 2 ]]> <!--"))
	ax.Title.Text = "x < y & y > z"
	ax.XAxis.Label.Text = "R&D <b>bold</b>"
	ax.Legend.Visible = true
	ax.XAxis.SetTicks([]float64{1, 2})
	ax.XAxis.SetTickLabels([]string{"<lo>", "&hi;"})
	s, root := render(t, fig, svg.Options{FontFamily: `"My <Font>", serif`, IDPrefix: `bad id"<>`})
	if strings.Contains(s, "<script") || strings.Contains(s, "<b>") {
		t.Error("markup from text leaked into the document")
	}
	if got := root.find("text", "title")[0].text; got != "x < y & y > z" {
		t.Errorf("title round trip = %q", got)
	}
	if got := root.find("text", "xlabel")[0].text; got != "R&D <b>bold</b>" {
		t.Errorf("xlabel round trip = %q", got)
	}
	if got := root.find("text", "legend-label")[0].text; got != `a < b & "c"` {
		t.Errorf("legend round trip = %q", got)
	}
	if sr := root.find("g", "series")[0]; sr.attr["data-name"] != `a < b & "c"` || sr.attr["data-tag"] != "t&g" {
		t.Errorf("data attributes: %v", sr.attr)
	}
	if got := strings.Join(texts(root.find("text", "tick-label")[:2]), " "); got != "<lo> &hi;" {
		t.Errorf("tick labels = %q", got)
	}
	if root.attr["font-family"] != `"My <Font>", serif` || root.attr["id"] != "badid" {
		t.Errorf("root attributes: %v", root.attr)
	}
	if !contains(texts(root.find("text", "")), "1 < 2 && 3 > 2 ]]> <!--") {
		t.Error("text object not found")
	}
}

func TestEmptyAndDegenerate(t *testing.T) {
	if _, err := svg.RenderString(nil, svg.Options{}); err == nil {
		t.Error("nil figure should be an error")
	}
	// empty figure
	_, root := render(t, plot.NewFigureN(7), svg.Options{})
	if len(root.find("g", "axes")) != 0 || len(root.find("rect", "figure-background")) != 1 || root.attr["id"] != "fig7" {
		t.Error("empty figure should only have a background")
	}
	// empty axes: box and 0..1 ticks
	fig := plot.NewFigureN(1)
	fig.Gca()
	_, root = render(t, fig, svg.Options{})
	if got := strings.Join(texts(root.find("g", "x-axis")[0].find("text", "")), " "); got != "0 0.2 0.4 0.6 0.8 1" {
		t.Errorf("empty axes x ticks = %q", got)
	}
	// degenerate inputs must not panic or produce NaN
	nan, inf := math.NaN(), math.Inf(1)
	cases := map[string]func(ax *plot.Axes){
		"all nan":      func(ax *plot.Axes) { ax.Add(plot.NewLine([]float64{nan, nan}, []float64{nan, nan})) },
		"single point": func(ax *plot.Axes) { ax.Add(plot.NewLine([]float64{3}, []float64{3})) },
		"constant":     func(ax *plot.Axes) { ax.Add(plot.NewLine(nil, []float64{5, 5, 5})) },
		"inf":          func(ax *plot.Axes) { ax.Add(plot.NewLine([]float64{0, inf}, []float64{-inf, 1})) },
		"huge":         func(ax *plot.Axes) { ax.Add(plot.NewLine(nil, []float64{1e300, -1e300})) },
		"tiny":         func(ax *plot.Axes) { ax.Add(plot.NewLine(nil, []float64{1e-300, 2e-300})) },
		"log negative": func(ax *plot.Axes) { ax.YAxis.Scale = plot.Log; ax.Add(plot.NewLine(nil, []float64{-1, -2})) },
		"bad limits":   func(ax *plot.Axes) { ax.XAxis.SetLim(5, 5); ax.YAxis.SetLim(nan, nan) },
		"empty series": func(ax *plot.Axes) {
			ax.Add(plot.NewLine(nil, nil), plot.NewScatter(nil, nil), plot.NewStem(nil, nil), plot.NewStairs(nil, nil),
				plot.NewPatch(nil, nil), plot.NewErrorBar(nil, nil, nil, nil), plot.NewImage(nil), plot.NewContour(nil, nil, nil))
			for _, b := range plot.NewBars(nil, nil, plot.BarGrouped, 0, false) {
				ax.Add(b)
			}
			ax.Legend.Visible, ax.Colorbar.Visible = true, true
		},
		"zero size": func(ax *plot.Axes) { ax.Position = plot.Rect{}; ax.PositionMode = plot.Manual; ax.FontSize = 0 },
		"ragged":    func(ax *plot.Axes) { ax.Add(plot.NewImage([][]float64{{1, 2, 3}, {4}, {}})) },
		"nan bars": func(ax *plot.Axes) {
			ax.Add(plot.NewBars(nil, [][]float64{{nan, 1, inf}}, plot.BarGrouped, 0, false)[0])
		},
		"equal empty": func(ax *plot.Axes) { ax.Equal, ax.Square, ax.Hidden = true, true, true },
		"nil object":  func(ax *plot.Axes) { ax.Objects = append(ax.Objects, nil); ax.Add(nil) },
	}
	for name, build := range cases {
		fig := plot.NewFigureN(1)
		build(fig.Gca())
		s, _ := render(t, fig, svg.Options{})
		if strings.Contains(s, "NaN") || strings.Contains(s, "Inf") {
			t.Errorf("%s: output contains NaN or Inf", name)
		}
	}
	bad := plot.NewFigureN(1)
	bad.Width, bad.Height = math.NaN(), -3
	bad.Axes = append(bad.Axes, nil)
	if _, root := render(t, bad, svg.Options{}); root.attr["width"] != "560" || root.attr["height"] != "420" {
		t.Error("an invalid figure size should fall back to the default")
	}
}

func TestOptions(t *testing.T) {
	fig := sincos(t)
	black := addLine(t, fig.Axes[0], []float64{0, 1}, []float64{0, 1}, "k")
	_ = black
	light, lroot := render(t, fig, svg.Options{})
	_, droot := render(t, fig, svg.Options{Theme: svg.ThemeDark})
	lbg, dbg := lroot.find("rect", "figure-background")[0].attr["fill"], droot.find("rect", "figure-background")[0].attr["fill"]
	if lbg != "#ffffff" || dbg == lbg {
		t.Errorf("backgrounds: light %q dark %q", lbg, dbg)
	}
	lt, dt := lroot.find("text", "title")[0].attr["fill"], droot.find("text", "title")[0].attr["fill"]
	if lt == dt {
		t.Error("the dark theme must change the text colour")
	}
	// series colours are kept, except black which would vanish
	ll, dl := lroot.find("path", "line"), droot.find("path", "line")
	if ll[0].attr["stroke"] != dl[0].attr["stroke"] {
		t.Error("the dark theme should keep ordinary series colours")
	}
	if ll[2].attr["stroke"] != "#000000" || dl[2].attr["stroke"] == "#000000" {
		t.Errorf("black series: light %q dark %q", ll[2].attr["stroke"], dl[2].attr["stroke"])
	}
	// transparent background
	_, troot := render(t, fig, svg.Options{Transparent: true})
	if len(troot.find("rect", "figure-background")) != 0 || len(troot.find("rect", "axes-background")) != 0 {
		t.Error("transparent output must not draw backgrounds")
	}
	// size override recomputes the layout
	_, big := render(t, fig, svg.Options{Width: 1000, Height: 500})
	if big.attr["viewBox"] != "0 0 1000 500" || big.attr["width"] != "1000" {
		t.Errorf("size override: %v", big.attr)
	}
	if w := num(big.find("rect", "axes-box")[0], "width"); w < 800 {
		t.Errorf("plot box did not grow: %g", w)
	}
	_, wide := render(t, fig, svg.Options{Width: 280})
	if wide.attr["viewBox"] != "0 0 280 210" {
		t.Errorf("width-only override keeps the aspect ratio: %v", wide.attr["viewBox"])
	}
	// font family, id prefix, titles
	s, froot := render(t, fig, svg.Options{FontFamily: "Inter, sans-serif", IDPrefix: "plotA", OmitTitles: true})
	if froot.attr["font-family"] != "Inter, sans-serif" || froot.attr["id"] != "plotA" || len(froot.find("title", "")) != 0 {
		t.Errorf("options not applied: %v", froot.attr)
	}
	if !strings.Contains(s, `url(#plotA-ax1-clip)`) || strings.Contains(light, "plotA") {
		t.Error("id prefix not used for clip paths")
	}
	if lroot.attr["font-family"] != svg.DefaultFontFamily || strings.Contains(light, "@font-face") || strings.Contains(light, "<style") {
		t.Error("default output should use the generic font stack without embedded fonts")
	}
}

func TestBars(t *testing.T) {
	fig := plot.NewFigureN(1)
	ax := fig.Gca()
	for _, b := range plot.NewBars(nil, [][]float64{{3, 5, -2, 4, 6}, {2, -1, 4, 3, 5}, {1, 2, 3, -3, 2}}, plot.BarGrouped, 0, false) {
		ax.Add(b)
	}
	_, root := render(t, fig, svg.Options{})
	series := root.find("g", "bar")
	if len(series) != 3 {
		t.Fatalf("%d bar series", len(series))
	}
	zero := 0.0 // pixel y of the baseline: bottom of a positive bar
	for si, s := range series {
		rects := s.find("rect", "")
		if len(rects) != 5 {
			t.Fatalf("series %d: %d rects, want 5", si, len(rects))
		}
		if s.find("rect", "")[0].attr["clip-path"] == "" {
			t.Error("bars must be clipped")
		}
		if si == 0 {
			zero = num(rects[0], "y") + num(rects[0], "height")
			// a negative bar hangs below the baseline
			if math.Abs(num(rects[2], "y")-zero) > 0.02 {
				t.Errorf("negative bar starts at %g, baseline at %g", num(rects[2], "y"), zero)
			}
			// heights are proportional to the values 3 and 5
			if r := num(rects[1], "height") / num(rects[0], "height"); math.Abs(r-5.0/3) > 0.01 {
				t.Errorf("height ratio = %g", r)
			}
		} else {
			// grouped: series are side by side, touching
			prev := series[si-1].find("rect", "")[0]
			if math.Abs(num(prev, "x")+num(prev, "width")-num(rects[0], "x")) > 0.02 {
				t.Error("grouped bars should touch")
			}
		}
	}
	if series[0].find("rect", "")[0].attr["fill"] != "#0072bd" || series[1].find("rect", "")[0].attr["fill"] != "#d95319" {
		t.Error("bar series should cycle the colour order")
	}
	// stacked: second series sits on top of the first
	fig = plot.NewFigureN(1)
	ax = fig.Gca()
	for _, b := range plot.NewBars(nil, [][]float64{{1, 2}, {3, 1}}, plot.BarStacked, 0, false) {
		ax.Add(b)
	}
	_, root = render(t, fig, svg.Options{})
	series = root.find("g", "bar")
	lower, upper := series[0].find("rect", "")[0], series[1].find("rect", "")[0]
	if math.Abs(num(upper, "y")+num(upper, "height")-num(lower, "y")) > 0.02 || num(upper, "x") != num(lower, "x") {
		t.Error("stacked bars should sit on top of each other")
	}
	if r := num(upper, "height") / num(lower, "height"); math.Abs(r-3) > 0.02 {
		t.Errorf("stacked height ratio = %g", r)
	}
}

func TestSeriesKinds(t *testing.T) {
	fig := plot.NewFigureN(1)
	ax := fig.Gca()
	x := []float64{1, 2, 3, 4}
	y := []float64{2, 4, 3, 5}
	sc := plot.NewScatter(x, y)
	sc.CData = []float64{1, 2, 3, 4}
	st := plot.NewStem(x, y)
	eb := plot.NewErrorBar(x, y, []float64{0.5, 0.5, 0.5, 0.5}, []float64{1, 1, 1, 1})
	p := plot.NewPatch([]float64{1, 2, 1}, []float64{1, 1, 2})
	p.FaceAlpha = 0.5
	tx := plot.NewText(2, 2, `\alpha_1^2`)
	ax.Add(sc, st, plot.NewStairs(x, y), eb, p, tx, plot.NewYLine(3))
	for _, a := range plot.NewAreas(x, [][]float64{y, y}, 0) {
		ax.Add(a)
	}
	_, root := render(t, fig, svg.Options{})
	count := func(class string) int { return len(root.find("g", class)) }
	for class, want := range map[string]int{"scatter": 1, "stem": 1, "stairs": 1, "errorbar": 1, "patch": 1, "text": 1, "refline": 1, "area": 2} {
		if got := count(class); got != want {
			t.Errorf("%d %q series, want %d", got, class, want)
		}
	}
	if n := len(root.find("g", "scatter")[0].find("path", "marker")); n != 4 {
		t.Errorf("scatter with colour data: %d markers, want 4", n)
	}
	stem := root.find("g", "stem")[0]
	if n := strings.Count(stem.find("path", "stems")[0].attr["d"], "M"); n != 4 || len(stem.find("path", "baseline")) != 1 || len(stem.find("path", "markers")) != 1 {
		t.Errorf("stem structure wrong (%d stems)", n)
	}
	// stairs: 2n-1 vertices
	if d := root.find("g", "stairs")[0].find("path", "line")[0].attr["d"]; len(strings.Fields(strings.NewReplacer("M", "", "L", " ").Replace(d))) != 2*7 {
		t.Errorf("stairs path = %q", d)
	}
	// error bar: per point one bar and two caps
	if n := strings.Count(root.find("g", "errorbar")[0].find("path", "errorbars")[0].attr["d"], "M"); n != 12 {
		t.Errorf("error bar strokes = %d, want 12", n)
	}
	if pa := root.find("path", "patch")[0]; pa.attr["fill-opacity"] != "0.5" || !strings.HasSuffix(pa.attr["d"], "Z") {
		t.Errorf("patch attributes: %v", pa.attr)
	}
	txt := root.find("g", "text")[0].find("text", "")[0]
	if txt.text != "α12" || len(txt.find("tspan", "")) != 3 {
		t.Errorf("TeX text = %q with %d tspans", txt.text, len(txt.find("tspan", "")))
	}
	// hidden objects are not drawn
	st.Hidden = true
	_, root = render(t, fig, svg.Options{})
	if len(root.find("g", "stem")) != 0 {
		t.Error("hidden series drawn")
	}
}

func TestImageAndColorbar(t *testing.T) {
	fig := plot.NewFigureN(1)
	ax := fig.Gca()
	ax.Add(plot.NewImage([][]float64{{1, 2, 3}, {4, 5, math.NaN()}}))
	ax.SetAxisMode("ij")
	ax.SetAxisMode("tight")
	ax.Colorbar.Visible = true
	_, root := render(t, fig, svg.Options{})
	imgs := root.find("image", "")
	if len(imgs) != 1 {
		t.Fatalf("%d image elements", len(imgs))
	}
	href := imgs[0].attr["href"]
	const pre = "data:image/png;base64,"
	if !strings.HasPrefix(href, pre) {
		t.Fatalf("href = %q", head(href))
	}
	raw, err := base64.StdEncoding.DecodeString(href[len(pre):])
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	b := im.Bounds()
	if b.Dx()%3 != 0 || b.Dy()%2 != 0 || b.Dx()/3 != b.Dy()/2 {
		t.Errorf("bitmap %dx%d is not a multiple of the 3x2 matrix", b.Dx(), b.Dy())
	}
	k := b.Dx() / 3
	cm := plot.DefaultColormap()
	// ij axes: row 0 on top; smallest value maps to the first colormap entry
	r, g, bl, a := im.At(k/2, k/2).RGBA()
	if a != 0xffff || int(r>>8) != int(math.Round(cm[0].R*255)) || int(g>>8) != int(math.Round(cm[0].G*255)) || int(bl>>8) != int(math.Round(cm[0].B*255)) {
		t.Errorf("top-left cell colour = %d %d %d", r>>8, g>>8, bl>>8)
	}
	if _, _, _, a := im.At(2*k+k/2, k+k/2).RGBA(); a != 0 {
		t.Error("NaN cells should be transparent")
	}
	// the image fills the plot box exactly (tight limits)
	frame := root.find("rect", "axes-box")[0]
	for _, at := range []string{"x", "y", "width", "height"} {
		if math.Abs(num(imgs[0], at)-num(frame, at)) > 0.02 {
			t.Errorf("image %s = %s, frame %s", at, imgs[0].attr[at], frame.attr[at])
		}
	}
	// reversed y axis: first row label on top
	yt := root.find("g", "y-axis")[0].find("text", "tick-label")
	if len(yt) < 2 || !(num(yt[0], "y") < num(yt[len(yt)-1], "y")) {
		t.Error("ij axes should put small y values on top")
	}
	cb := root.find("g", "colorbar")
	if len(cb) != 1 || len(cb[0].find("stop", "")) != len(cm) || len(cb[0].find("text", "tick-label")) < 2 {
		t.Fatal("colorbar missing or incomplete")
	}
	if cbx := num(cb[0].find("rect", "")[0], "x"); cbx < num(frame, "x")+num(frame, "width") {
		t.Error("colorbar should be right of the plot box")
	}
}

func TestSubplotLayout(t *testing.T) {
	st := plot.NewState()
	for i := 1; i <= 4; i++ {
		ax, _ := st.Subplot(2, 2, i)
		ax.Add(plot.NewLine(nil, []float64{0, float64(i) * 1000}))
		ax.Title.Text = "T"
		ax.XAxis.Label.Text = "x"
		ax.YAxis.Label.Text = "y"
	}
	_, root := render(t, st.Gcf(), svg.Options{})
	frames := root.find("rect", "axes-box")
	if len(frames) != 4 {
		t.Fatalf("%d axes", len(frames))
	}
	type r struct{ x, y, w, h float64 }
	var rs []r
	for _, f := range frames {
		rs = append(rs, r{num(f, "x"), num(f, "y"), num(f, "width"), num(f, "height")})
	}
	// columns and rows are aligned and equally sized
	if rs[0].x != rs[2].x || rs[1].x != rs[3].x || rs[0].y != rs[1].y || rs[2].y != rs[3].y || rs[0].w != rs[2].w || rs[0].h != rs[1].h {
		t.Errorf("subplot boxes are not aligned: %v", rs)
	}
	// plot boxes leave room for labels: no overlap, inside their quadrant
	if rs[0].x+rs[0].w+30 > rs[1].x || rs[0].y+rs[0].h+40 > rs[2].y {
		t.Errorf("not enough space between subplots: %v", rs)
	}
	for i, q := range rs {
		if q.x < 30 || q.y < 15 || q.x+q.w > 560 || q.y+q.h > 420-25 || q.w < 120 || q.h < 80 {
			t.Errorf("subplot %d box %v", i+1, q)
		}
	}
	// x labels stay inside the figure and below their box
	for i, xl := range root.find("text", "xlabel") {
		if y := num(xl, "y"); y > 420 || y < rs[i].y+rs[i].h {
			t.Errorf("xlabel %d at y = %g", i+1, y)
		}
	}
	if len(root.find("clipPath", "")) != 4 {
		t.Error("each axes needs its own clip path")
	}
}

func TestAxisEqual(t *testing.T) {
	fig := plot.NewFigureN(1)
	ax := fig.Gca()
	th := linspace(0, 2*math.Pi, 73)
	ax.Add(plot.NewLine(mapf(th, math.Cos), mapf(th, math.Sin)))
	ax.SetAxisMode("equal")
	_, root := render(t, fig, svg.Options{})
	d := root.find("path", "line")[0].attr["d"]
	fs := strings.Fields(strings.NewReplacer("M", "", "L", " ").Replace(d))
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for i := 0; i+1 < len(fs); i += 2 {
		n := &node{attr: map[string]string{"x": fs[i], "y": fs[i+1]}}
		minX, maxX = math.Min(minX, num(n, "x")), math.Max(maxX, num(n, "x"))
		minY, maxY = math.Min(minY, num(n, "y")), math.Max(maxY, num(n, "y"))
	}
	if w, h := maxX-minX, maxY-minY; math.Abs(w-h) > 0.5 || w < 100 {
		t.Errorf("circle drawn %g x %g pixels", w, h)
	}
}

func TestLargeSeriesDecimation(t *testing.T) {
	n := 1000000
	x, y := make([]float64, n), make([]float64, n)
	g := lcg(1)
	for i := range x {
		x[i] = float64(i)
		y[i] = math.Sin(float64(i)/5e4) + 0.2*g.float()
	}
	fig := plot.NewFigureN(1)
	fig.Gca().Add(plot.NewLine(x, y))
	s, root := render(t, fig, svg.Options{})
	if len(s) > 100000 {
		t.Errorf("1e6 points produced %d bytes of SVG", len(s))
	}
	d := root.find("path", "line")[0].attr["d"]
	if pts := strings.Count(d, " ") / 2; pts < 400 || pts > 4*560 {
		t.Errorf("decimated line has about %d points", pts)
	}
	// below the threshold, or with decimation disabled, every point is kept
	small := plot.NewFigureN(1)
	small.Gca().Add(plot.NewLine(x[:3000], y[:3000]))
	_, root = render(t, small, svg.Options{})
	if got := len(strings.Fields(strings.NewReplacer("M", "", "L", " ").Replace(root.find("path", "line")[0].attr["d"]))); got != 6000 {
		t.Errorf("small series: %d coordinates, want 6000", got)
	}
	big := plot.NewFigureN(1)
	big.Gca().Add(plot.NewLine(x[:6000], y[:6000]))
	_, root = render(t, big, svg.Options{DecimateThreshold: -1})
	if got := len(strings.Fields(strings.NewReplacer("M", "", "L", " ").Replace(root.find("path", "line")[0].attr["d"]))); got != 12000 {
		t.Errorf("decimation disabled: %d coordinates, want 12000", got)
	}
}

func TestCommonExponentAndManualPosition(t *testing.T) {
	fig := plot.NewFigureN(1)
	ax := fig.Gca()
	ax.Add(plot.NewLine(nil, []float64{0, 3e6}))
	if err := plot.Set(ax, "position", []float64{0.25, 0.25, 0.5, 0.5}); err != nil {
		t.Fatal(err)
	}
	_, root := render(t, fig, svg.Options{})
	ya := root.find("g", "y-axis")[0]
	if got := strings.Join(texts(ya.find("text", "tick-label")), " "); got != "0 0.5 1 1.5 2 2.5 3" && got != "0 1 2 3" {
		t.Errorf("scaled y labels = %q", got)
	}
	if e := ya.find("text", "tick-exponent"); len(e) != 1 || e[0].text != "×106" {
		t.Errorf("exponent label = %v", texts(e))
	}
	f := root.find("rect", "axes-box")[0]
	if num(f, "x") != 140 || num(f, "y") != 105 || num(f, "width") != 280 || num(f, "height") != 210 {
		t.Errorf("manual position not honoured: %v", f.attr)
	}
	// axis off: no frame, no tick labels, series still drawn
	ax.SetAxisMode("off")
	_, root = render(t, fig, svg.Options{})
	if len(root.find("rect", "axes-box")) != 0 || len(root.find("text", "tick-label")) != 0 || len(root.find("path", "line")) != 1 {
		t.Error("axis off should hide the decoration only")
	}
}
