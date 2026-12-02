package parser

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/lexer"
	"github.com/gdey/goctave/token"
)

// scripts returns the .m files below the given testdata directories.
func scripts(t testing.TB, dirs ...string) []string {
	t.Helper()
	var files []string
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".m") {
				files = append(files, path)
			}
			return nil
		})
	}
	return files
}

// TestParseScripts is the M1 exit test: every script under testdata/parse
// and testdata/conformance parses with no diagnostics.
func TestParseScripts(t *testing.T) {
	own := scripts(t, "../testdata/parse")
	if len(own) < 25 {
		t.Fatalf("found %d scripts in testdata/parse, want at least 25", len(own))
	}
	for _, path := range append(own, scripts(t, "../testdata/conformance")...) {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		f, errs := Parse(path, src)
		for _, e := range errs {
			t.Errorf("%v", e)
		}
		if len(f.Body) == 0 {
			t.Errorf("%s: no statements parsed", path)
		}
		checkSpans(t, string(src), f)
		// No error placeholders may remain in a clean parse.
		ast.Inspect(f, func(n ast.Node) bool {
			if _, bad := n.(*ast.BadExpr); bad {
				t.Errorf("%s: BadExpr at %v", path, n.Span())
			}
			return true
		})
		// The standalone lexer agrees that the file is clean and tiles it.
		toks, lerrs := lexer.Tokenize(src)
		for _, e := range lerrs {
			t.Errorf("%s: lexer: %v", path, e)
		}
		var b strings.Builder
		for _, tk := range toks {
			if tk.Kind == token.Illegal {
				t.Errorf("%s: illegal token at %v", path, tk.Span.Start)
			}
			b.WriteString(tk.Text)
		}
		if b.String() != string(src) {
			t.Errorf("%s: tokens do not reproduce the source", path)
		}
	}
}

// TestScriptStructure spot-checks the trees of a few testdata scripts.
func TestScriptStructure(t *testing.T) {
	parse := func(name string) *ast.File {
		src, err := os.ReadFile(filepath.Join("../testdata/parse", name))
		if err != nil {
			t.Fatal(err)
		}
		f, _ := Parse(name, src)
		return f
	}
	names := func(f *ast.File) string {
		var out []string
		for _, fn := range f.Functions {
			out = append(out, fn.Name)
		}
		return strings.Join(out, " ")
	}
	if got := names(parse("14_old_style.m")); got != "old_style helper_one helper_two" {
		t.Errorf("14_old_style functions = %q", got)
	}
	if got := names(parse("13_recursion.m")); got != "fact fib containers_init hanoi gcd_rec" {
		t.Errorf("13_recursion functions = %q", got)
	}
	f := parse("25_nested_functions.m")
	if got := names(f); got != "nested_functions_demo make_counter" {
		t.Errorf("25_nested_functions functions = %q", got)
	}
	nested := 0
	for _, s := range f.Functions[0].Body {
		if _, ok := s.(*ast.FunctionDef); ok {
			nested++
		}
	}
	if nested != 2 {
		t.Errorf("nested function count = %d, want 2", nested)
	}
	f = parse("08_classdef.m")
	cd, ok := f.Body[0].(*ast.Classdef)
	if !ok || cd.Name != "Stack" || len(cd.Properties) != 3 || len(cd.Methods) != 2 || len(cd.Events) != 1 {
		t.Errorf("08_classdef structure wrong: %s", ast.Dump(f.Body[0]))
	}
	// Count command statements in the plotting script.
	cmds := map[string]int{}
	ast.Inspect(parse("05_plotting.m"), func(n ast.Node) bool {
		if c, ok := n.(*ast.CommandStmt); ok {
			cmds[c.Name.Name]++
		}
		return true
	})
	for name, want := range map[string]int{"hold": 2, "close": 1, "print": 1, "format": 2, "pkg": 1, "grid": 1, "axis": 1, "figure": 1} {
		if cmds[name] != want {
			t.Errorf("05_plotting: %d %q commands, want %d", cmds[name], name, want)
		}
	}
	want := map[string]string{
		"a -1":   "(expr (- a 1))",
		"a +1;":  "(expr (+ a 1));",
		"a (1)":  "(expr (index a 1))",
		"a ++":   "(incdec ++ a)",
		"ls -la": `(command ls "-la")`,
		"cd ..":  `(command cd "..")`,
		"a'":     "(expr (' a))",
	}
	src, _ := os.ReadFile("../testdata/parse/23_command_mix.m")
	f, _ = Parse("", src)
	for _, s := range f.Body {
		sp := s.Span()
		text := string(src[sp.Start.Offset:sp.End.Offset])
		for _, key := range []string{text, text + ";"} {
			if w, ok := want[key]; ok && ast.Dump(s) == w {
				delete(want, key)
			}
		}
	}
	for k, w := range want {
		t.Errorf("23_command_mix: statement %q should parse as %s", k, w)
	}
}
