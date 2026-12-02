package interp_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/value"
)

// containers.Map is the only reference type: these cases pin down that the
// interpreter's copy-on-write and in-place machinery never copies it.
func TestMapReferenceSemantics(t *testing.T) {
	runChecks(t, []checkCase{
		{"alias sees insert", "m = containers.Map(); m2 = m; m2('x') = 1;",
			[]string{"m.Count == 1", "m('x') == 1", "isequal(m, m2)"}},
		{"alias sees update and removal", "m = containers.Map({'a', 'b'}, [1 2]); n = m; n('a') = 10; remove(n, 'b');",
			[]string{"m('a') == 10", "m.Count == 1", "!isKey(m, 'b')"}},
		{"function argument is the same map", "function fill(mm, n), for i = 1:n, mm(sprintf('k%d', i)) = i; end, end\nm = containers.Map(); fill(m, 3);",
			[]string{"m.Count == 3", "m('k2') == 2"}},
		{"returned map is the same map", "function r = pass(mm), mm('in') = 1; r = mm; end\nm = containers.Map(); r = pass(m); r('out') = 2;",
			[]string{"m.Count == 2", "m.isKey('out')"}},
		{"clear leaves other references", "m = containers.Map(); m('a') = 1; n = m; clear m; n('b') = 2;",
			[]string{"n.Count == 2", "!exist('m')"}},
		{"reassigning the name does not touch the map", "m = containers.Map(); n = m; m = 5; n('a') = 1;",
			[]string{"m == 5", "n.Count == 1"}},
		{"cell element aliases", "m = containers.Map(); c = {m, m}; c{1}('a') = 1; d = c; d{2}('b') = 2;",
			[]string{"m.Count == 2", "c{2}.Count == 2", "numel(c) == 2"}},
		{"struct field aliases", "m = containers.Map(); s.m = m; t = s; t.m('a') = 1; s.m('b') = 2;",
			[]string{"m.Count == 2", "isfield(s, 'm')", "t.m.isKey('b')"}},
		{"struct array field", "m = containers.Map(); s(2).m = m; s(2).m('a') = 1;",
			[]string{"m.Count == 1"}},
		{"closure captures the map", "m = containers.Map(); f = @() m.Count; m('a') = 1; m('b') = 2;",
			[]string{"f() == 2"}},
		{"global map", "function bump(), global G; G('n') = G('n') + 1; end\nglobal G; G = containers.Map(); G('n') = 0; bump(); bump();",
			[]string{"G('n') == 2"}},
		{"loop inserts", "m = containers.Map('KeyType', 'double', 'ValueType', 'any'); for i = 1:50, m(i) = i^2; end\nn = m;",
			[]string{"m.Count == 50", "m(7) == 49", "n(50) == 2500"}},
		{"stored values keep value semantics", "v = [1 2 3]; m = containers.Map(); m('v') = v; v(1) = 9; w = m('v'); w(2) = 9;",
			[]string{"isequal(m('v'), [1 2 3])"}},
		{"nested update writes back", "m = containers.Map(); n = m; m('s') = struct('a', 1); m('s').a = 5; m('s').b = 'x'; m('c') = {}; m('c'){2} = 7;",
			[]string{"n('s').a == 5", "strcmp(n('s').b, 'x')", "isequal(n('c'), {[], 7})"}},
		{"compound assignment", "m = containers.Map(); n = m; m('k') = 1; m('k') += 2; m('k') *= 5;",
			[]string{"n('k') == 15"}},
		{"properties and methods", "m = containers.Map({'b', 'a'}, {1, 'x'});",
			[]string{"m.Count == 2", "strcmp(m.KeyType, 'char')", "strcmp(m.ValueType, 'any')",
				"isequal(m.keys(), {'a', 'b'})", "isequal(m.keys, {'a', 'b'})", "isequal(m.values(), {'x', 1})",
				"isequal(m.values({'b'}), {1})", "m.isKey('a')", "m.length() == 2", "numel(m) == 1", "length(m) == 2",
				"!isempty(m)", "isequal(size(m), [2 1])", "strcmp(class(m), 'containers.Map')"}},
		{"vertcat makes a new map", "a = containers.Map({'x'}, {1}); b = containers.Map({'y'}, {2}); c = [a; b]; c('z') = 3;",
			[]string{"a.Count == 1", "b.Count == 1", "c.Count == 3"}},
		{"map variable shadows nothing after delete of value", "m = containers.Map(); m('a') = [];",
			[]string{"m.Count == 1", "isempty(m('a'))"}},
	})
}

func TestMapErrorsInterp(t *testing.T) {
	tests := []struct {
		name, src, id, msg string
	}{
		{"missing key", "m = containers.Map(); m('q')", value.IDOutOfBounds, fmt.Sprintf(value.MapErrMissingKey, "q")},
		{"wrong key kind", "m = containers.Map(); m(1)", value.IDMapKeyType, value.MapErrKeyType},
		{"brace", "m = containers.Map(); m{1}", "", value.MapErrIndex},
		{"brace assign", "m = containers.Map(); m{1} = 2;", "", value.MapErrIndex},
		{"property assign", "m = containers.Map(); m.Count = 2;", "", value.MapErrIndex},
		{"no key", "m = containers.Map(); m()", "", value.MapErrIndex},
		{"unknown method", "m = containers.Map(); m.bogus()", "", "invalid use of a containers.Map object: unknown property or method 'bogus'"},
		{"unknown property", "m = containers.Map(); x = m.bogus;", "", "invalid use of a containers.Map object: unknown property or method 'bogus'"},
		{"method arguments", "m = containers.Map(); m.isKey()", "Octave:invalid-fun-call", "Invalid call to isKey"},
		{"arithmetic", "m = containers.Map(); m + 1", "", "binary operator '+' not implemented for 'object' by 'scalar' operations"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := run(tc.src)
			e := interp.AsError(err)
			if e == nil {
				t.Fatalf("no error")
			}
			if e.Identifier != tc.id || e.Message != tc.msg {
				t.Errorf("got (%q, %q), want (%q, %q)", e.Identifier, e.Message, tc.id, tc.msg)
			}
		})
	}
}

// The Go API sees the same object the script mutates.
func TestMapThroughGoAPI(t *testing.T) {
	in, out := newInterp()
	ctx := context.Background()
	m, err := value.NewMap("", "")
	if err != nil {
		t.Fatal(err)
	}
	in.SetVar("m", m)
	if err := in.EvalString(ctx, "test", "m('a') = 1; n = m; n('b') = 'two'; m"); err != nil {
		t.Fatal(err)
	}
	if m.Count() != 2 {
		t.Errorf("host map has %d keys, want 2", m.Count())
	}
	if !strings.Contains(out.String(), "    Count     : 2\n    KeyType   : char\n    ValueType : any\n") {
		t.Errorf("display = %q", out.String())
	}
	v, err := interp.MapMethod(m, "keys", nil)
	if err != nil || !value.Equal(v, value.CellRow(value.Str("a"), value.Str("b"))) {
		t.Errorf("MapMethod keys = %v, %v", v, err)
	}
	if !interp.IsMapMethod("isKey") || !interp.IsMapMethod("Count") || interp.IsMapMethod("bogus") {
		t.Errorf("IsMapMethod is wrong")
	}
}
