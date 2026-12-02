package png

import (
	"io"
	"math"
	"testing"

	"github.com/gdey/goctave/plot"
)

// benchFigure is a typical figure: two 200-point lines, grid, labels,
// title and legend at the default 560x420 size.
func benchFigure() *plot.Figure {
	st := plot.NewState()
	ax := st.Gca()
	ax.NewPlot()
	n := 200
	x, s, c := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range x {
		x[i] = 2 * math.Pi * float64(i) / float64(n-1)
		s[i], c[i] = math.Sin(x[i]), math.Cos(x[i])
	}
	a := plot.NewLine(x, s)
	a.DisplayName, a.LineWidth = "sin(x)", 1.5
	b := plot.NewLine(x, c)
	b.DisplayName, b.LineWidth, b.LineStyle = "cos(x)", 1.5, plot.DashedLine
	ax.Add(a, b)
	ax.Title.Text = "Sine and cosine"
	ax.XAxis.Label.Text = "x (rad)"
	ax.YAxis.Label.Text = "amplitude"
	ax.SetGrid(true, false)
	ax.Legend.Visible = true
	return st.Gcf()
}

func benchRender(b *testing.B, scale float64) {
	fig := benchFigure()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := Render(io.Discard, fig, Options{Scale: scale}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderScale1(b *testing.B) { benchRender(b, 1) }
func BenchmarkRenderScale2(b *testing.B) { benchRender(b, 2) }

// BenchmarkImageScale2 measures rasterisation without PNG encoding.
func BenchmarkImageScale2(b *testing.B) {
	fig := benchFigure()
	for i := 0; i < b.N; i++ {
		if _, err := Image(fig, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}
