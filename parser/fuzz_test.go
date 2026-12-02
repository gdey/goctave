package parser

import (
	"os"
	"testing"

	"github.com/gdey/goctave/ast"
)

var fuzzSeeds = []string{
	"", "x = [1 -2; a' b'];", "a(end)'", "hold on % c", "if x, y, end", "for i=1:3 i -1, end",
	"function [a,b]=f(~,x)\na=1;\nfunction g\n", "x = (1 +\ny = 2\nend", "[a, ~] = f(:, end)",
	"try, catch e, end", "switch x case {1,2} otherwise end", "do x++ until x", "@(x) @(y) x{y}.z.(w)'",
	"classdef (A=1) B < C & D\nproperties (X)\n p (1,1) double = 3\nend\nmethods\nfunction f(o)\nend\nr = g(a)\nend\nevents\nE\nend\nenumeration\nR (1)\nend\nend",
	"x = 1 +* 2", "a ++b --c", "global a = 1 b", "unwind_protect a unwind_protect_cleanup b end",
	"x = [1 2\ny = 3", "a = b = c", "while ((l = f()) != -1) end", "x(", "[", "{", "@", "function", "end end end",
	"parfor (i = 1:3, 2) end", "1:2:3:4", "x.('a').b{end}(:)", "a.' .^ b' ** -c", "if\nelseif\nelse\nend",
}

// FuzzParser checks that the parser never panics, always returns a tree,
// keeps every span inside the input, ordered and nested, and that the tree
// can be dumped and walked.
func FuzzParser(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add([]byte(s))
	}
	for _, path := range scripts(f, "../testdata/parse") {
		if src, err := os.ReadFile(path); err == nil {
			f.Add(src)
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		for _, opts := range []Options{{}, {KnownVars: []string{"x", "a", "hold", "i"}}} {
			file, errs := ParseWithOptions("fuzz.m", src, opts)
			if file == nil {
				t.Fatal("Parse returned a nil file")
			}
			checkSpans(t, string(src), file)
			prev := -1
			for _, e := range errs {
				if e == nil {
					t.Fatal("nil error")
				}
				sp := e.Span
				if sp.Start.Offset < 0 || sp.End.Offset > len(src) || sp.Start.Offset > sp.End.Offset {
					t.Fatalf("error span out of range: %v (%v)", sp, e)
				}
				if sp.Start.Line < 1 || sp.Start.Col < 1 {
					t.Fatalf("error has invalid position: %v", e)
				}
				if sp.Start.Offset < prev {
					t.Fatalf("errors are not ordered by position: %v", errs)
				}
				prev = sp.Start.Offset
				_ = e.Error()
			}
			if ast.Dump(file) == "" {
				t.Fatal("empty dump")
			}
			if len(file.Functions) > len(file.Body) {
				t.Fatal("Functions is not a subset of Body")
			}
			// Top-level items are in source order and do not overlap.
			end := 0
			for _, s := range file.Body {
				sp := s.Span()
				if sp.Start.Offset < end {
					t.Fatalf("top-level statements overlap or are out of order at %v", sp)
				}
				end = sp.End.Offset
			}
			prevC := 0
			for _, c := range file.Comments {
				if c.Sp.Start.Offset < prevC {
					t.Fatalf("comments out of order at %v", c.Sp)
				}
				prevC = c.Sp.End.Offset
			}
		}
	})
}
