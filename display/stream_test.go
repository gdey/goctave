package display

import (
	"errors"
	"strings"
	"testing"

	"github.com/gdey/goctave/value"
)

// limitWriter accepts max bytes and then fails, like the interpreter's
// output-limit writer.
type limitWriter struct {
	n, max int
	writes int
}

var errLimit = errors.New("limit")

func (w *limitWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.n+len(p) > w.max {
		w.n = w.max
		return 0, errLimit
	}
	w.n += len(p)
	return len(p), nil
}

// TestDisplayStopsAtWriteError: the text of a huge value is streamed, and
// formatting stops at the first write error.
func TestDisplayStopsAtWriteError(t *testing.T) {
	big, _ := value.Range(1, 1, 2e6)
	frac, _ := value.Binary(value.OpElDiv, big, value.Scalar(7))
	cplx, _ := value.Binary(value.OpElMul, big, value.Complex(1, 1))
	ints, _ := value.Convert(big, value.Int32)
	cells := make([]value.Value, 200000)
	for i := range cells {
		cells[i] = value.Scalar(float64(i))
	}
	vals := map[string]value.Value{
		"range": big, "fractions": frac, "complex": cplx, "int32": ints,
		"cell": value.CellFrom([]int{1, len(cells)}, cells),
	}
	for name, v := range vals {
		for _, disp := range []bool{false, true} {
			w := &limitWriter{max: 100 << 10}
			var err error
			if disp {
				err = Disp(w, v, Options{})
			} else {
				err = Display(w, "x", v, Options{})
			}
			if !errors.Is(err, errLimit) {
				t.Errorf("%s: error = %v, want the writer's", name, err)
			}
			if w.writes > 8 {
				t.Errorf("%s: %d writes after a 100 KiB limit: formatting did not stop", name, w.writes)
			}
		}
	}
}

func TestDisplayPoll(t *testing.T) {
	// A DAG with 2^60 leaves, no output limit: only Poll can end it.
	var x value.Value = value.Scalar(1)
	for i := 0; i < 60; i++ {
		value.Share(x)
		x = value.CellFrom([]int{1, 2}, []value.Value{x, x})
	}
	stop := errors.New("stop")
	polls := 0
	var sb strings.Builder
	err := Display(&sb, "x", x, Options{Poll: func() error {
		polls++
		if polls > 20 {
			return stop
		}
		return nil
	}})
	if !errors.Is(err, stop) {
		t.Errorf("error = %v, want the Poll error", err)
	}
	if sb.Len() > 16<<20 {
		t.Errorf("%d bytes written before the display stopped", sb.Len())
	}
}

func TestDisplayNestingLimit(t *testing.T) {
	var c value.Value = value.Scalar(1)
	for i := 0; i < 100000; i++ {
		c = value.CellFrom([]int{1, 1}, []value.Value{c})
	}
	w := &limitWriter{max: 64 << 20}
	if err := Display(w, "c", c, Options{}); !errors.Is(err, ErrTooDeep) {
		t.Errorf("error = %v, want ErrTooDeep", err)
	}
	// Nesting below the limit prints as before.
	var d value.Value = value.Scalar(1)
	for i := 0; i < 20; i++ {
		d = value.CellFrom([]int{1, 1}, []value.Value{d})
	}
	if s := String("d", d, Options{}); !strings.Contains(s, "[1,1] = 1\n") || strings.Count(s, "{") != 20 {
		t.Errorf("20 levels of nesting printed wrongly:\n%s", s)
	}
}

func TestPrecisionClamps(t *testing.T) {
	if s := FormatG(1.0/3, 1<<30); len(s) > MaxPrecision+10 {
		t.Errorf("FormatG with an absurd precision gave %d bytes", len(s))
	}
	s, err := Mat2Str(value.Scalar(1.0/3), 1<<30)
	if err != nil || len(s) > MaxPrecision+10 {
		t.Errorf("Mat2Str with an absurd precision: %d bytes, %v", len(s), err)
	}
	// A "*" width or precision above the limit is ignored.
	s, err = Sprintf("%*d|%.*f", []value.Value{value.Scalar(1e9), value.Scalar(1), value.Scalar(1e9), value.Scalar(2)})
	if err != nil || len(s) > 64 {
		t.Errorf("Sprintf with absurd * arguments: %d bytes, %v", len(s), err)
	}
	s, err = Sprintf("%99999999d", []value.Value{value.Scalar(1)})
	if err != nil || len(s) > MaxFieldWidth*2 {
		t.Errorf("Sprintf with an absurd literal width: %d bytes, %v", len(s), err)
	}
}
