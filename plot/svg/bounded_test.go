package svg

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/gdey/goctave/plot"
)

func seq(n int) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = float64(i)
	}
	return x
}

func figWith(objs ...plot.Object) *plot.Figure {
	f := plot.NewFigureN(1)
	f.Gca().Add(objs...)
	return f
}

func TestMaxBytes(t *testing.T) {
	x := seq(200000)
	sc := plot.NewScatter(x, x)
	sc.Sizes = x // per-point sizes: one element per point, no deduplication
	fig := figWith(sc)
	var buf bytes.Buffer
	err := Render(&buf, fig, Options{MaxBytes: 1 << 20})
	var se *SizeError
	if !errors.As(err, &se) || !errors.Is(err, ErrTooLarge) || se.Limit != 1<<20 {
		t.Fatalf("err = %v; want *SizeError with limit 1 MiB", err)
	}
	if buf.Len() > 1<<20 {
		t.Errorf("%d bytes were written, limit 1 MiB", buf.Len())
	}
	if s, err := RenderString(fig, Options{MaxBytes: 1 << 20}); err == nil || s != "" {
		t.Errorf("RenderString over the limit: len %d, err %v", len(s), err)
	}
	// A small figure fits and is complete.
	small := figWith(plot.NewLine(seq(10), seq(10)))
	s, err := RenderString(small, Options{MaxBytes: 1 << 20})
	if err != nil || !strings.HasSuffix(s, "</svg>\n") {
		t.Fatalf("small figure: err %v", err)
	}
	// The limit is exact: one byte less than the document fails.
	if _, err := RenderString(small, Options{MaxBytes: int64(len(s)) - 1}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("limit len-1: err = %v", err)
	}
	if s2, err := RenderString(small, Options{MaxBytes: int64(len(s))}); err != nil || s2 != s {
		t.Errorf("limit len: err = %v", err)
	}
}

func TestRenderContext(t *testing.T) {
	fig := figWith(plot.NewLine(seq(10), seq(10)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RenderContext(ctx, &bytes.Buffer{}, fig, Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: err = %v", err)
	}
	// A big figure stops soon after the deadline.
	x := seq(3_000_000)
	sc := plot.NewScatter(x, x)
	sc.Sizes = x
	big := figWith(sc)
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := RenderContext(ctx, &bytes.Buffer{}, big, Options{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v; want deadline exceeded", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("rendering stopped after %v", d)
	}
}

func TestTextIsClippedAndLinear(t *testing.T) {
	long := strings.Repeat("a", 4_000_000)
	fig := figWith(plot.NewLine(seq(3), seq(3)), plot.NewText(1, 1, long))
	ax := fig.Gca()
	ax.Title.Text = strings.Repeat("{\\bf x}^2_", 400_000)
	ax.XAxis.Label.Text = strings.Repeat("{", 2_000_000)
	ax.YAxis.Label.Text = strings.Repeat("a\n", 1_000_000)
	start := time.Now()
	s, err := RenderString(fig, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("rendering took %v", d)
	}
	if len(s) > 400_000 {
		t.Errorf("document has %d bytes; texts were not clipped", len(s))
	}
	if !strings.Contains(s, "…") {
		t.Error("clipped text carries no ellipsis")
	}
	// The parser itself is linear and its recursion is bounded.
	start = time.Now()
	runs := parseTeX(strings.Repeat("^{", 3000) + "x")
	if d := time.Since(start); d > time.Second {
		t.Errorf("parseTeX took %v", d)
	}
	if len(runs) == 0 {
		t.Error("no runs")
	}
	if got := clipText(strings.Repeat("é", MaxTextLen)); len(got) > MaxTextLen+len("…") || !strings.HasSuffix(got, "…") {
		t.Errorf("clipText cut inside a rune or kept %d bytes", len(got))
	}
}

func TestLargeSeriesAreDecimated(t *testing.T) {
	const n = 1_000_000
	x := seq(n)
	y := make([]float64, n)
	for i := range y {
		y[i] = math.Sin(float64(i) / 1000)
	}
	mk := map[string]func() plot.Object{
		"scatter": func() plot.Object { return plot.NewScatter(x, y) },
		"stem":    func() plot.Object { return plot.NewStem(x, y) },
		"stairs":  func() plot.Object { return plot.NewStairs(x, y) },
		"area":    func() plot.Object { return plot.NewAreas(x, [][]float64{y}, 0)[0] },
		"markers": func() plot.Object { l := plot.NewLine(x, y); l.Marker = "o"; return l },
	}
	for name, f := range mk {
		t.Run(name, func(t *testing.T) {
			s, err := RenderString(figWith(f()), Options{})
			if err != nil {
				t.Fatal(err)
			}
			if len(s) > 12<<20 {
				t.Errorf("%d bytes for %d points: not decimated", len(s), n)
			}
			if !strings.HasSuffix(s, "</svg>\n") {
				t.Error("document is not complete")
			}
		})
	}
}

func TestHugeImageIsSampled(t *testing.T) {
	const rows, cols = 5000, 3000
	c := make([][]float64, rows)
	row := seq(cols)
	for i := range c {
		c[i] = row
	}
	s, err := RenderString(figWith(plot.NewImage(c)), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s, "data:image/png;base64,") {
		t.Fatal("no embedded image")
	}
	if len(s) > 8<<20 {
		t.Errorf("document has %d bytes", len(s))
	}
}
