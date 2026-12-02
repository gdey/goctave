package display

import (
	"strings"
	"testing"

	"github.com/gdey/goctave/value"
)

// The named form is the one of the Octave 11.3 golden
// builtins2/containers_map_forms. UNVERIFIED: disp and the form nested in a
// cell.
func TestDisplayMap(t *testing.T) {
	m, err := value.NewMapFrom(value.CellRow(value.Str("a"), value.Str("b")), value.CellRow(value.Scalar(1), value.Str("x")), true)
	if err != nil {
		t.Fatal(err)
	}
	const body = "  containers.Map object with properties:\n\n    Count     : 2\n    KeyType   : char\n    ValueType : any\n\n"
	var sb strings.Builder
	if err := Display(&sb, "m", m, Options{}); err != nil {
		t.Fatal(err)
	}
	if got, want := sb.String(), "m =\n\n"+body+"\n"; got != want {
		t.Errorf("Display:\n%q\nwant\n%q", got, want)
	}
	sb.Reset()
	if err := Disp(&sb, m, Options{}); err != nil {
		t.Fatal(err)
	}
	if got := sb.String(); got != body {
		t.Errorf("Disp:\n%q\nwant\n%q", got, body)
	}
	sb.Reset()
	if err := Display(&sb, "c", value.CellRow(m), Options{}); err != nil {
		t.Fatal(err)
	}
	want := "c =\n{\n  [1,1] =\n\n    containers.Map object with properties:\n\n      Count     : 2\n      KeyType   : char\n      ValueType : any\n\n\n}\n\n"
	if got := sb.String(); got != want {
		t.Errorf("in a cell:\n%q\nwant\n%q", got, want)
	}
}
