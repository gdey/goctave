package interp_test

import (
	"context"
	"testing"

	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/parser"
	"github.com/gdey/goctave/value"
)

func TestUnparse(t *testing.T) {
	cases := []struct{ src, want string }{
		{"@(x)x+1", "@(x) x + 1"},
		{"@(x,y)x.*y-z'", "@(x, y) x .* y - z'"},
		{"@()disp('it''s')", "@() disp ('it's')"},
		{`@(s)[s,"a\n"]`, `@(s) [s, "a\n"]`},
		{"@(v)v(end:-1:1)", "@(v) v (end:-1:1)"},
		{"@(c)c{2}.f", "@(c) c {2}.f"},
		{"@(a)!a&&(a||~a)", "@(a) !a && (a || !a)"},
		{"@(m)[1,2;3,4]*m", "@(m) ([1, 2; 3, 4]) * m"},
		{"@(x)[x,1;2,3]", "@(x) [x, 1; 2, 3]"},
		{"@(s)s.(\"dyn\")", "@(s) s.((\"dyn\"))"},
		{"@(x)[]", "@(x) {}"},
		{"@(x)x~=1", "@(x) x != 1"},
		{"@(x){x,@(y)y}", "@(x) {x, @(y)y}"},
		{"@(varargin)numel(varargin)", "@(varargin) numel (varargin)"},
		{"@(x)x(:,1)", "@(x) x (:, 1)"},
		{"@(x)1e3*x+0x1F", "@(x) 1e3 * x + 1F"},
		{"@sin", "@sin"},
	}
	for _, tc := range cases {
		f, errs := parser.Parse("t", []byte("f = "+tc.src+";"))
		if len(errs) > 0 {
			t.Fatalf("%s: %v", tc.src, errs[0])
		}
		rhs := f.Body[0].(*ast.AssignStmt).RHS
		if got := interp.Unparse(rhs); got != tc.want {
			t.Errorf("Unparse(%s) = %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestErrorValueRoundTrip(t *testing.T) {
	e := interp.Errorf("Pkg:id", "message %d", 7)
	e.Stack = []interp.Frame{{Name: "inner", File: "f.m", Line: 3, Column: 5}, {Name: "", Line: 9, Column: 1}}
	v := interp.ErrorValue(e)
	st, ok := v.(*value.Struct)
	if !ok {
		t.Fatalf("ErrorValue returned %T", v)
	}
	for _, f := range []string{"message", "identifier", "stack"} {
		if !st.Has(f) {
			t.Errorf("missing field %q", f)
		}
	}
	back, ok := interp.ErrorFromValue(v)
	if !ok {
		t.Fatal("ErrorFromValue failed")
	}
	if back.Message != "message 7" || back.Identifier != "Pkg:id" {
		t.Errorf("round trip: %+v", back)
	}
	// The base-workspace frame is not part of the script-visible stack.
	if len(back.Stack) != 1 || back.Stack[0].Name != "inner" || back.Stack[0].Line != 3 || back.Stack[0].Column != 5 {
		t.Errorf("stack round trip: %+v", back.Stack)
	}
	if _, ok := interp.ErrorFromValue(value.Scalar(1)); ok {
		t.Errorf("ErrorFromValue accepted a number")
	}
	if got := interp.AsError(&value.Error{ID: "Octave:some-id", Msg: "from value"}); got.Identifier != "Octave:some-id" || got.Message != "from value" {
		t.Errorf("AsError(value.Error) = %+v", got)
	}
	if interp.AsError(nil) != nil {
		t.Errorf("AsError(nil) != nil")
	}
}

func TestCallHelpers(t *testing.T) {
	in, _ := newInterp()
	var dims [][]int
	in.Register("probe", func(c *interp.Call) ([]value.Value, error) {
		if err := c.NArgs(0, 4); err != nil {
			return nil, err
		}
		rest, cls, err := c.TrailingClass(value.Double)
		if err != nil {
			return nil, err
		}
		d, err := c.DimsOf(rest)
		if err != nil {
			return nil, err
		}
		dims = append(dims, d)
		return []value.Value{value.Str(cls.String())}, nil
	})
	in.Register("getters", func(c *interp.Call) ([]value.Value, error) {
		f, err := c.Float(0)
		if err != nil {
			return nil, err
		}
		n, err := c.Int(1)
		if err != nil {
			return nil, err
		}
		s, err := c.String(2)
		if err != nil {
			return nil, err
		}
		return []value.Value{value.Scalar(f + float64(n) + float64(len(s)))}, nil
	})
	ctx := context.Background()
	src := "a = probe(); b = probe(3); c = probe(2, 5); d = probe([4 6 2]); e = probe(2, 'int16'); f = probe(-3, 2);" +
		"g = getters(1.5, 2, 'abc');"
	if err := in.EvalString(ctx, "t", src); err != nil {
		t.Fatal(err)
	}
	want := [][]int{{1, 1}, {3, 3}, {2, 5}, {4, 6, 2}, {2, 2}, {0, 2}}
	if len(dims) != len(want) {
		t.Fatalf("got %d dims results", len(dims))
	}
	for i := range want {
		if len(dims[i]) != len(want[i]) {
			t.Errorf("case %d: dims %v, want %v", i, dims[i], want[i])
			continue
		}
		for k := range want[i] {
			if dims[i][k] != want[i][k] {
				t.Errorf("case %d: dims %v, want %v", i, dims[i], want[i])
			}
		}
	}
	if !holds(t, in, "isequal(e, 'int16') && isequal(a, 'double') && g == 6.5") {
		t.Errorf("TrailingClass / getters results wrong")
	}
	for src, want := range map[string]string{
		"probe(1, 2, 3, 4, 5)":   "Invalid call to probe",
		"probe(1.5)":             "conversion of 1.5 to octave_idx_type value failed",
		"probe(2, 'nope')":       "invalid data type specified",
		"getters([1 2], 1, 'a')": "getters: argument 1 must be a real scalar",
		"getters(1, 1.5, 'a')":   "getters: argument 2 must be an integer",
		"getters(1, 1, 5)":       "getters: argument 3 must be a string",
		"getters(1)":             "Invalid call to getters",
	} {
		err := in.EvalString(ctx, "t", src)
		e, ok := err.(*interp.Error)
		if !ok {
			t.Errorf("%s: got %v", src, err)
			continue
		}
		if e.Message != want {
			t.Errorf("%s: message %q, want %q", src, e.Message, want)
		}
	}
}

func TestNumberLiteralClasses(t *testing.T) {
	// UNVERIFIED: Octave 7+ types hexadecimal and binary literals as the
	// smallest fitting unsigned integer class.
	runChecks(t, []checkCase{
		{"hex", "a = 0xFF; b = 0x1FF; c = 0b101;", []string{"a == 255", "b == 511", "c == 5",
			"isa(a, 'uint8')", "isa(b, 'uint16')", "isa(c, 'uint8')"}},
		{"decimal stays double", "a = 255; b = 1e3;", []string{"isa(a, 'double')", "isa(b, 'double')"}},
	})
}

func TestScriptViaResolverRunsInCallerScope(t *testing.T) {
	in, _ := newInterp()
	in.SetResolver(newMapResolver(t, map[string]string{"bump": "counter = counter + 1;\n"}))
	if err := in.EvalString(context.Background(), "t", "counter = 0; bump; bump\nfunction r = f(), counter = 10; bump; r = counter; end\nx = f();"); err != nil {
		t.Fatal(err)
	}
	if !holds(t, in, "counter == 2 && x == 11") {
		t.Errorf("script did not run in the caller's scope")
	}
}
