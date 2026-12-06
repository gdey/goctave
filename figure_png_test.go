//go:build !goctave_nopng

package goctave

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	stdpng "image/png"
	"testing"

	"github.com/gdey/goctave/plot"
)

func pngTestFigure() *Figure {
	st := plot.NewState()
	ax := st.Gca()
	ax.NewPlot()
	ax.Add(plot.NewLine([]float64{0, 1, 2, 3}, []float64{0, 1, 4, 9}))
	ax.Title.Text = "squares"
	fig := st.Gcf()
	fig.Width, fig.Height = 300, 200
	return &Figure{Number: 1, model: fig}
}

func decodePNG(t *testing.T, b []byte) image.Image {
	t.Helper()
	img, err := stdpng.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return img
}

func TestFigurePNG(t *testing.T) {
	f := pngTestFigure()
	tests := []struct {
		name   string
		opts   []PNGOption
		w, h   int
		corner color.NRGBA
	}{
		{"default", nil, 600, 400, color.NRGBA{255, 255, 255, 255}},
		{"scale1", []PNGOption{PNGScale(1)}, 300, 200, color.NRGBA{255, 255, 255, 255}},
		{"size", []PNGOption{PNGSize(400, 100), PNGScale(1.5)}, 600, 150, color.NRGBA{255, 255, 255, 255}},
		{"dark", []PNGOption{PNGTheme(ThemeDark), PNGScale(1)}, 300, 200, color.NRGBA{0x1b, 0x1d, 0x23, 255}},
		{"transparent", []PNGOption{PNGTransparent(), PNGScale(1)}, 300, 200, color.NRGBA{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b, err := f.PNG(tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			img := decodePNG(t, b)
			if got := img.Bounds().Size(); got.X != tc.w || got.Y != tc.h {
				t.Fatalf("size = %v, want %dx%d", got, tc.w, tc.h)
			}
			if got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); got != tc.corner {
				t.Errorf("corner = %v, want %v", got, tc.corner)
			}
			var buf bytes.Buffer
			if err := f.WritePNG(&buf, tc.opts...); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), b) {
				t.Error("WritePNG and PNG differ")
			}
		})
	}
}

func TestFigurePNGLimits(t *testing.T) {
	f := pngTestFigure()
	if _, err := f.PNG(PNGMaxPixels(1000)); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("MaxPixels: err = %v, want ErrFigureTooLarge", err)
	}
	if _, err := f.PNG(PNGMaxBytes(100)); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("MaxBytes: err = %v, want ErrFigureTooLarge", err)
	}
	if _, err := renderPNG(context.Background(), f, ThemeDark, 0); err != nil {
		t.Errorf("renderPNG: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.PNGContext(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: err = %v", err)
	}
	var nilFig *Figure
	if _, err := nilFig.PNG(); err == nil {
		t.Error("nil figure: no error")
	}
	if _, err := f.PNG(PNGFonts([]byte("not a font"), nil)); err == nil {
		t.Error("bad font: no error")
	}
}
