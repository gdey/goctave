package lexer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdey/goctave/token"
)

var fuzzSeeds = []string{
	"", "x = [1 -2; a' b'];", "a(end)'", "hold on % c", "%{\nb\n%}", "x = 'it''s' + \"a\\tb\"",
	"[1 ...\n 2]", "f(1,\n2)", "1..^2 0x1F 3i 1e", "@(x) x{end}.y.(z)", "classdef A\nproperties\nend\nend",
	"x = (1 +\nend", "a ++b --c", "'", "\"", "[", "{@(", "...", "\\\n", "\r\n\r", "s.end.if", "disp 'a b",
	"x\x00y", "\xff\xfe", "#{\n#{\n#}", "function [a,b]=f(~,x)\n", "a ==1", "x -1\nx=1\nx -1",
}

func addSeeds(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add([]byte(s))
	}
	files, _ := filepath.Glob("../testdata/parse/*.m")
	for _, path := range files {
		if src, err := os.ReadFile(path); err == nil {
			f.Add(src)
		}
	}
}

// FuzzLexer checks that the lexer never panics, that the tokens tile the
// input exactly and that positions are consistent, with and without a
// variable oracle.
func FuzzLexer(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, src []byte) {
		toks, errs := Tokenize(src)
		checkTiling(t, string(src), toks)
		for _, e := range errs {
			if e.Span.Start.Offset < 0 || e.Span.End.Offset > len(src) || e.Span.Start.Offset > e.Span.End.Offset {
				t.Fatalf("error span out of range: %v", e)
			}
		}
		if len(Significant(toks)) > len(toks) {
			t.Fatal("Significant grew the token list")
		}
		// Same properties when every identifier is a variable, and when
		// the state is saved and restored along the way.
		l := New(src)
		l.IsVariable = func(string) bool { return true }
		var all []token.Token
		for i := 0; ; i++ {
			if i%7 == 3 {
				st := l.Save()
				l.Next()
				l.Next()
				l.Restore(st)
			}
			tk := l.Next()
			all = append(all, tk)
			if tk.Kind == token.EOF {
				break
			}
			if len(all) > 4*len(src)+16 {
				t.Fatalf("lexer does not terminate: %d tokens for %d bytes", len(all), len(src))
			}
		}
		checkTiling(t, string(src), all)
		ScanCommandWords(src, token.Pos{Offset: len(src) / 2, Line: 1, Col: 1})
		IsCommandSyntax(src, len(src)/3)
	})
}
