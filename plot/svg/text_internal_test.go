package svg

import (
	"math"
	"strings"
	"testing"
)

func TestParseTeX(t *testing.T) {
	join := func(rs []run) string {
		var b strings.Builder
		for _, r := range rs {
			switch {
			case r.shift > 0 && r.off < 0:
				b.WriteString("<sup:" + r.s + ">")
			case r.shift > 0:
				b.WriteString("<sub:" + r.s + ">")
			case r.bold:
				b.WriteString("<b:" + r.s + ">")
			case r.italic:
				b.WriteString("<i:" + r.s + ">")
			default:
				b.WriteString(r.s)
			}
		}
		return b.String()
	}
	tests := []struct{ in, want string }{
		{"plain text", "plain text"},
		{`\alpha + \beta = \pi`, "α + β = π"},
		{`\theta\mu\sigma\omega\Delta\Omega`, "θμσωΔΩ"},
		{"x^2", "x<sup:2>"},
		{"x_{i}", "x<sub:i>"},
		{"x_{ij}^2 + 1", "x<sub:ij><sup:2> + 1"},
		{`e^{-\lambda t}`, "e<sup:-λ t>"},
		{`10^{-3}`, "10<sup:-3>"},
		{`x^\alpha`, "x<sup:α>"},
		{`a\_b \^ \{c\} \\ d`, `a_b ^ {c} \ d`},
		{`{\bf bold} normal`, "<b:bold> normal"},
		{`{\it slanted}`, "<i:slanted>"},
		{`\unknowncmd x`, `\unknowncmd x`},
		{`\fontsize{12}big \color{red}red`, "big red"},
		{"trailing^", "trailing^"},
		{"a}b", "a}b"},
		{"{unclosed", "unclosed"},
		{`50\%`, "50%"},
		{`\`, `\`},
	}
	for _, tc := range tests {
		if got := join(parseTeX(tc.in)); got != tc.want {
			t.Errorf("parseTeX(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// nested scripts get smaller and higher
	rs := parseTeX("e^{x^2}")
	if len(rs) != 3 || rs[2].shift != 2 || !(rs[2].off < rs[1].off) || !(rs[2].scale() < rs[1].scale()) {
		t.Errorf("nested superscript runs = %+v", rs)
	}
	if got := join(markup(`\alpha^2`, "none")); got != `\alpha^2` {
		t.Errorf("interpreter none = %q", got)
	}
}

func TestTextWidth(t *testing.T) {
	if TextWidth("", 12) != 0 {
		t.Error("empty string has no width")
	}
	if !(TextWidth("iiii", 12) < TextWidth("0000", 12)) || !(TextWidth("0000", 12) < TextWidth("MMMM", 12)) {
		t.Error("narrow < digit < wide expected")
	}
	if w10, w20 := TextWidth("Hello, world", 10), TextWidth("Hello, world", 20); math.Abs(w20-2*w10) > 1e-9 {
		t.Error("width must scale with the font size")
	}
	// "0.5" at 12px is roughly 17px wide in Helvetica
	if w := TextWidth("0.5", 12); w < 14 || w > 20 {
		t.Errorf("TextWidth(0.5) = %g", w)
	}
	if !(labelWidth("x^{22}", "tex", 10) < TextWidth("x22", 10)) {
		t.Error("scripts should be narrower than normal text")
	}
}

func TestNumAndEscape(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 1: "1", 1.5: "1.5", 1.005: "1", 2.999: "3", -0.001: "0",
		123.456: "123.46", -7.10: "-7.1", math.NaN(): "0", math.Inf(1): "10000000"} {
		if got := num(in); got != want {
			t.Errorf("num(%g) = %q, want %q", in, got, want)
		}
	}
	if got := escape(`a<b & "c" > 'd'` + "\x01\n"); got != "a&lt;b &amp; &quot;c&quot; &gt; &#39;d&#39; " {
		t.Errorf("escape = %q", got)
	}
}

func TestDecimate(t *testing.T) {
	n := 100000
	px, py := make([]float64, n), make([]float64, n)
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range px {
		px[i] = float64(i) * 500 / float64(n)
		py[i] = 100 * math.Sin(float64(i)*0.37)
		lo, hi = math.Min(lo, py[i]), math.Max(hi, py[i])
	}
	dx, dy := decimate(px, py)
	if len(dx) > 4*500 || len(dx) < 500 {
		t.Errorf("decimated to %d points", len(dx))
	}
	dlo, dhi := math.Inf(1), math.Inf(-1)
	for i := range dx {
		dlo, dhi = math.Min(dlo, dy[i]), math.Max(dhi, dy[i])
		if i > 0 && dx[i] < dx[i-1] {
			t.Fatal("decimation must keep the point order")
		}
	}
	if dlo != lo || dhi != hi || dx[0] != px[0] || dx[len(dx)-1] != px[n-1] {
		t.Error("decimation must keep the extremes and the end points")
	}
	// every pixel column keeps its own minimum and maximum
	colMin := map[float64]float64{}
	for i := range px {
		c := math.Floor(px[i])
		if v, ok := colMin[c]; !ok || py[i] < v {
			colMin[c] = py[i]
		}
	}
	got := map[float64]float64{}
	for i := range dx {
		c := math.Floor(dx[i])
		if v, ok := got[c]; !ok || dy[i] < v {
			got[c] = dy[i]
		}
	}
	for c, v := range colMin {
		if got[c] != v {
			t.Fatalf("column %g: min %g, want %g", c, got[c], v)
		}
	}
}
