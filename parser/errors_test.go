package parser

import (
	"strings"
	"testing"

	"github.com/gdey/goctave/ast"
)

func TestErrorRecovery(t *testing.T) {
	tests := []struct {
		name string
		src  string
		// lines lists the line of each expected error, in order.
		lines []int
		// msgs holds a substring expected in the corresponding error.
		msgs []string
		// want is the expected dump of the (partial) tree.
		want string
	}{
		{
			name:  "missing end",
			src:   "x = 1;\nif x\n  y = 2;\nz = 3;\n",
			lines: []int{5},
			msgs:  []string{"to close 'if' from line 2"},
			want:  "(assign x 1);\n(if\n  (clause x\n    (assign y 2);\n    (assign z 3);))",
		},
		{
			name:  "missing end before next function",
			src:   "function f\n  if x\n    y = 1;\nfunction g\n  z = 2;\n",
			lines: []int{4},
			msgs:  []string{"to close 'if' from line 2"},
			want:  "(function f (outputs) (params)\n  (if\n    (clause x\n      (assign y 1);)))\n(function g (outputs) (params)\n  (assign z 2);)",
		},
		{
			name:  "wrong end keyword",
			src:   "while x\n  y\nendif\nz = 1\n",
			lines: []int{3},
			msgs:  []string{"'endwhile'"},
			want:  "(while x\n  (expr y))\n(assign z 1)",
		},
		{
			name:  "unclosed paren",
			src:   "x = (1 + 2\ny = 3\nz = 4\n",
			lines: []int{2},
			msgs:  []string{"expected ')'"},
			want:  "(assign x (paren (+ 1 2)))\n(assign y 3)\n(assign z 4)",
		},
		{
			name:  "unclosed call",
			src:   "x = f(1, 2;\ny = 3\n",
			lines: []int{1},
			msgs:  []string{"expected ')' but found ';'"},
			want:  "(assign x (index f 1 2));\n(assign y 3)",
		},
		{
			name:  "unclosed matrix",
			src:   "x = [1 2\ny = 3\nz = 4\n",
			lines: []int{2},
			msgs:  []string{"expected ',', ';' or ']'"},
			want:  "(assign x (matrix (row 1 2) (row y)))\n(assign z 4)",
		},
		{
			name:  "unclosed matrix at end of input",
			src:   "y = 1\nx = [1 2",
			lines: []int{2},
			msgs:  []string{"or ']' but found end of input"},
			want:  "(assign y 1)\n(assign x (matrix (row 1 2)))",
		},
		{
			name:  "extra closing paren",
			src:   "x = 1)\ny = 2\n",
			lines: []int{1},
			msgs:  []string{"unexpected ')'"},
			want:  "(assign x 1)\n(assign y 2)",
		},
		{
			name:  "stray end",
			src:   "end\nx = 1\n",
			lines: []int{1},
			msgs:  []string{"unexpected keyword 'end'"},
			want:  "(assign x 1)",
		},
		{
			name:  "bad operator sequence",
			src:   "x = 1 +* 2;\ny = 3;\n",
			lines: []int{1},
			msgs:  []string{"unexpected '*'"},
			want:  "(assign x (+ 1 (* (bad) 2)));\n(assign y 3);",
		},
		{
			name:  "garbage characters",
			src:   "a = 1;\n$ ? `\nb = 2;\n",
			lines: []int{2, 2, 2},
			msgs:  []string{"invalid character \"$\"", "invalid character \"?\"", "invalid character \"`\""},
			want:  "(assign a 1);\n(expr (bad))\n(assign b 2);",
		},
		{
			name:  "unterminated string",
			src:   "x = 'abc\ny = 2;\n",
			lines: []int{1},
			msgs:  []string{"unterminated character string"},
			want:  "(assign x 'abc')\n(assign y 2);",
		},
		{
			name:  "juxtaposed operands",
			src:   "x = 1 2 3\ny = 2",
			lines: []int{1},
			msgs:  []string{"unexpected number 2"},
			want:  "(assign x 1)\n(assign y 2)",
		},
		{
			name:  "invalid targets and placeholders",
			src:   "1 = 2\n[a, 1] = f()\nq = [~, 1]\nw = 3",
			lines: []int{1, 2, 3},
			msgs:  []string{"invalid constant left hand side of assignment", "invalid constant left hand side of assignment", "'~' is only valid"},
			want:  "(assign 1 2)\n(assign [a 1] (index f))\n(assign q (matrix (row ~ 1)))\n(assign w 3)",
		},
		{
			name:  "missing condition",
			src:   "if\nend\ny = 2",
			lines: []int{1},
			msgs:  []string{"unexpected end of line"},
			want:  "(if\n  (clause (bad)))\n(assign y 2)",
		},
		{
			name:  "statement before first case",
			src:   "switch x\n y = 1;\n case 1\n  z\nend\nw = 2",
			lines: []int{2},
			msgs:  []string{"expected 'case' or 'otherwise'"},
			want:  "(switch x\n  (case 1\n    (expr z)))\n(assign w 2)",
		},
		{
			name:  "do without until",
			src:   "do\n x\nend\ny = 2",
			lines: []int{3},
			msgs:  []string{"expected 'until'"},
			want:  "(do\n  (expr x)\n  (until (bad)))\n(assign y 2)",
		},
		{
			name:  "unwind_protect without cleanup",
			src:   "unwind_protect\n x\nend\ny = 2",
			lines: []int{3},
			msgs:  []string{"expected 'unwind_protect_cleanup'"},
			want:  "(unwind_protect\n  (expr x)\n  (cleanup))\n(assign y 2)",
		},
		{
			name:  "dangling handle and field",
			src:   "x = @\ns. = 1\ny = 2",
			lines: []int{1, 2},
			msgs:  []string{"after '@'", "expected field name"},
			want:  "(assign x (bad))\n(assign (dynfield s (bad)) 1)\n(assign y 2)",
		},
		{
			name:  "end outside index",
			src:   "x = [1 end]\ny = 2",
			lines: []int{1},
			msgs:  []string{"only valid inside an index"},
			want:  "(assign x (matrix (row 1 end)))\n(assign y 2)",
		},
		{
			name:  "bad function header",
			src:   "function = f(x)\n y = 1;\nend\nz = 2",
			lines: []int{1},
			msgs:  []string{"expected function name"},
			want:  "(function  (outputs) (params)\n  (assign y 1);)\n(assign z 2)",
		},
		{
			name:  "junk in classdef",
			src:   "classdef A\n  junk here\n  properties\n   p\n  end\nend\ny = 2",
			lines: []int{2},
			msgs:  []string{"in classdef"},
			want:  "(classdef A\n  (properties\n    (prop p)))\n(assign y 2)",
		},
		{
			name:  "unterminated block comment",
			src:   "x = 1\n%{\nnever closed\n",
			lines: []int{2},
			msgs:  []string{"unterminated block comment"},
			want:  "(assign x 1)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, errs := Parse("t.m", []byte(tt.src))
			if f == nil {
				t.Fatal("nil file")
			}
			checkSpans(t, tt.src, f)
			if got := dumpBody(f); got != tt.want {
				t.Errorf("tree:\n got:\n%s\nwant:\n%s", got, tt.want)
			}
			if len(errs) != len(tt.lines) {
				t.Fatalf("got %d errors, want %d: %v", len(errs), len(tt.lines), errs)
			}
			for i, e := range errs {
				if e.Span.Start.Line != tt.lines[i] {
					t.Errorf("error %d on line %d, want %d: %v", i, e.Span.Start.Line, tt.lines[i], e)
				}
				if !strings.Contains(e.Msg, tt.msgs[i]) {
					t.Errorf("error %d = %q, want it to contain %q", i, e.Msg, tt.msgs[i])
				}
				if !strings.HasPrefix(e.Error(), "parse error: t.m:") {
					t.Errorf("error text %q lacks prefix", e.Error())
				}
			}
		})
	}
}

func TestErrorFormat(t *testing.T) {
	_, errs := Parse("", []byte("x = 1;\n  y = )"))
	if len(errs) != 1 {
		t.Fatalf("errors = %v", errs)
	}
	if got, want := errs[0].Error(), "parse error: 2:7: unexpected ')'"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	_, errs = Parse("dir/f.m", []byte("x = )"))
	if got, want := errs[0].Error(), "parse error: dir/f.m:1:5: unexpected ')'"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestDeepNesting(t *testing.T) {
	for _, src := range []string{
		strings.Repeat("(", 100000),
		strings.Repeat("[", 100000),
		strings.Repeat("{", 50000) + "1",
		strings.Repeat("-", 100000) + "1",
		strings.Repeat("if 1\n", 50000),
		strings.Repeat("a(", 50000),
		"x = " + strings.Repeat("a = ", 50000) + "1",
		"x = 2" + strings.Repeat("^-", 50000) + "1",
		strings.Repeat("@() ", 50000) + "1",
	} {
		f, errs := Parse("", []byte(src))
		if f == nil || len(errs) == 0 {
			t.Errorf("deeply nested input (%.10q...) should parse to a tree with errors", src)
		}
	}
	// Reasonable nesting is fine.
	src := strings.Repeat("(", 200) + "1" + strings.Repeat(")", 200)
	if _, errs := Parse("", []byte(src)); len(errs) != 0 {
		t.Errorf("200 nested parentheses: %v", errs)
	}
	// Long flat inputs do not hit the nesting limit.
	src = "x = 1" + strings.Repeat(" + 1", 20000) + ";\ny = [" + strings.Repeat("1, ", 20000) + "1];\n"
	f, errs := Parse("", []byte(src))
	if len(errs) != 0 || len(f.Body) != 2 {
		t.Errorf("long flat expression: %d errors", len(errs))
	}
	_ = ast.Dump(f)
}

// TestChainLimits: left-associative chains are parsed iteratively but make
// a tree as deep as they are long; the parser bounds them so that no
// consumer of the tree has to recurse without limit.
func TestChainLimits(t *testing.T) {
	ok := []string{
		"x = 1" + strings.Repeat(" + 1", 90000) + ";",
		"x = a" + strings.Repeat("'", 9000) + ";",
		"x = f" + strings.Repeat("(1)", 9000) + ";",
		"x = s" + strings.Repeat(".a", 9000) + ";",
		// Chains in separate statements or operands do not add up.
		strings.Repeat("x = a + b * c - d.e(1)';\n", 20000),
		"x = [" + strings.Repeat("a.b.c(1) + 2 * 3, ", 20000) + "1];",
	}
	for _, src := range ok {
		if _, errs := Parse("", []byte(src)); len(errs) != 0 {
			t.Errorf("%.30q...: unexpected error %v", src, errs[0])
		}
	}
	tooLong := []string{
		"x = 1" + strings.Repeat(" + 1", 2000000) + ";",
		"x = 1" + strings.Repeat(" * 2", 150000) + ";",
		"x = 1" + strings.Repeat(" & 1", 150000) + ";",
		"x = 1" + strings.Repeat(":1", 300000) + ";",
		"x = 2" + strings.Repeat("^2", 20000) + ";",
		"x = a" + strings.Repeat("'", 5000000) + ";",
		"x = f" + strings.Repeat("(1)", 2000000) + ";",
		"x = c" + strings.Repeat("{1}", 20000) + ";",
		"x = s" + strings.Repeat(".a", 20000) + ";",
		"x = a" + strings.Repeat("++", 20000) + ";",
	}
	for _, src := range tooLong {
		f, errs := Parse("", []byte(src))
		if f == nil || len(errs) == 0 {
			t.Errorf("%.30q...: no error for an over-long chain", src)
			continue
		}
		if !strings.Contains(errs[0].Msg, "expression too long") {
			t.Errorf("%.30q...: error %q", src, errs[0].Msg)
		}
	}
}
