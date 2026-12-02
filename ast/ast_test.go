package ast_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/parser"
	"github.com/gdey/goctave/token"
)

func TestDumpHandBuilt(t *testing.T) {
	x := &ast.Ident{Name: "x"}
	one := &ast.Number{Value: 1, Text: "1", IsInt: true, Base: 10}
	tests := []struct {
		n    ast.Node
		want string
	}{
		{x, "x"},
		{one, "1"},
		{&ast.String{Value: "a\tb", DoubleQuoted: true}, `"a\tb"`},
		{&ast.String{Value: "it's"}, `'it's'`},
		{&ast.BinaryExpr{Op: token.Plus, X: x, Y: one}, "(+ x 1)"},
		{&ast.UnaryExpr{Op: token.Minus, X: x}, "(- x)"},
		{&ast.UnaryExpr{Op: token.Inc, X: x}, "(pre++ x)"},
		{&ast.PostfixExpr{Op: token.Transpose, X: x}, "(' x)"},
		{&ast.PostfixExpr{Op: token.Dec, X: x}, "(post-- x)"},
		{&ast.ParenExpr{X: x}, "(paren x)"},
		{&ast.IndexExpr{X: x, Args: []ast.Expr{&ast.MagicColon{}, &ast.EndExpr{}}}, "(index x : end)"},
		{&ast.IndexExpr{X: x, Kind: ast.IndexBrace, Args: []ast.Expr{one}}, "(cellindex x 1)"},
		{&ast.FieldExpr{X: x, Name: "f"}, "(field x f)"},
		{&ast.FieldExpr{X: x, Dyn: one}, "(dynfield x 1)"},
		{&ast.RangeExpr{Start: one, Stop: x}, "(range 1 x)"},
		{&ast.RangeExpr{Start: one, Step: one, Stop: x}, "(range 1 1 x)"},
		{&ast.MatrixExpr{}, "(matrix)"},
		{&ast.CellExpr{Rows: [][]ast.Expr{{one, x}, {x}}}, "(cell (row 1 x) (row x))"},
		{&ast.AnonFunc{Params: []*ast.Param{{Name: "a"}, {Name: "~", Ignored: true}}, Body: x}, "(anon (params a ~) x)"},
		{&ast.FuncHandle{Name: "sin"}, "(handle sin)"},
		{&ast.Placeholder{}, "~"},
		{&ast.BadExpr{}, "(bad)"},
		{&ast.AssignExpr{LHS: []ast.Expr{x}, Op: token.Assign, RHS: one}, "(= x 1)"},
		{&ast.ExprStmt{X: x, Suppressed: true}, "(expr x);"},
		{&ast.AssignStmt{LHS: []ast.Expr{x, &ast.Placeholder{}}, Bracketed: true, Op: token.Assign, RHS: one}, "(assign [x ~] 1)"},
		{&ast.AssignStmt{LHS: []ast.Expr{x}, Op: token.AddAssign, RHS: one, Suppressed: true}, "(assign += x 1);"},
		{&ast.IncDecStmt{X: x, Op: token.Inc, Prefix: true}, "(incdec pre++ x)"},
		{&ast.BreakStmt{}, "(break)"},
		{&ast.ContinueStmt{}, "(continue)"},
		{&ast.ReturnStmt{}, "(return)"},
		{&ast.DeclStmt{Kind: token.KwGlobal, Decls: []*ast.Decl{{Name: x}, {Name: x, Init: one}}}, "(global x (= x 1))"},
		{&ast.CommandStmt{Name: x, Args: []*ast.CommandArg{{Value: "a b", Raw: "'a b'"}}}, `(command x "a b")`},
		{&ast.WhileStmt{Cond: x, Body: []ast.Stmt{&ast.BreakStmt{}}}, "(while x\n  (break))"},
		{&ast.ExprStmt{}, "(expr nil)"},
		{&ast.Comment{Text: "% hi"}, `(comment "% hi")`},
		{&ast.File{Body: []ast.Stmt{&ast.ExprStmt{X: x}, &ast.IfStmt{
			Clauses: []*ast.IfClause{{Cond: x, Body: []ast.Stmt{&ast.ReturnStmt{}}}}, HasElse: true}}},
			"(file\n  (expr x)\n  (if\n    (clause x\n      (return))\n    (else)))"},
		{nil, "nil"},
		{(*ast.Ident)(nil), "nil"},
	}
	for _, tt := range tests {
		if got := ast.Dump(tt.n); got != tt.want {
			t.Errorf("Dump(%T) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

const sample = `x = [1 2; 3 4]';
disp(-(x))
function [a, b] = f(p, ~)
  for i = 1:p
    if i > 2 && a{i}.q(end, :) == 'c', break, elseif i, continue, else, return, end
  end
  while true, do, i--; until i < 0, end
  switch p, case {1, 2}, hold on, otherwise, b = @(t) t + s.(n); end
  try, global g = 1, catch err, persistent k, end
  unwind_protect, k += 1; ++k; unwind_protect_cleanup, h = @sin; end
  parfor (j = 1:2, 4), end
end
classdef C < handle
  properties (Constant)
    v = 3
  end
  methods
    function o = C(), end
  end
  events
    E
  end
  enumeration
    R (1)
  end
end
`

func TestWalkVisitsEveryNodeType(t *testing.T) {
	f, errs := parser.Parse("", []byte(sample))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	seen := map[string]int{}
	depth, maxDepth, closes := 0, 0, 0
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			depth--
			closes++
			return true
		}
		depth++
		if depth > maxDepth {
			maxDepth = depth
		}
		seen[strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")]++
		return true
	})
	if depth != 0 {
		t.Errorf("unbalanced Inspect callbacks: depth %d", depth)
	}
	total := 0
	for _, c := range seen {
		total += c
	}
	if closes != total {
		t.Errorf("%d nodes opened but %d closed", total, closes)
	}
	want := []string{"File", "ExprStmt", "AssignStmt", "IncDecStmt", "IfStmt", "IfClause", "WhileStmt",
		"DoUntilStmt", "ForStmt", "SwitchStmt", "CaseClause", "BreakStmt", "ContinueStmt", "ReturnStmt",
		"DeclStmt", "Decl", "TryStmt", "UnwindProtectStmt", "CommandStmt", "CommandArg", "FunctionDef",
		"Param", "Classdef", "Attr", "PropertiesBlock", "Property", "MethodsBlock", "EventsBlock",
		"EnumBlock", "EnumItem", "Ident", "Number", "String", "BinaryExpr", "PostfixExpr", "IndexExpr",
		"FieldExpr", "UnaryExpr", "ParenExpr", "RangeExpr", "MatrixExpr", "CellExpr", "AnonFunc", "FuncHandle", "MagicColon", "EndExpr"}
	for _, w := range want {
		if seen[w] == 0 {
			t.Errorf("Inspect never visited a %s", w)
		}
	}
	if maxDepth < 8 {
		t.Errorf("max depth %d is implausibly small", maxDepth)
	}
}

func TestInspectPruning(t *testing.T) {
	f, _ := parser.Parse("", []byte("x = f(a, b);\ny = 2;"))
	var names []string
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IndexExpr:
			return false // do not descend into the call
		case *ast.Ident:
			names = append(names, n.Name)
		}
		return true
	})
	if got := strings.Join(names, " "); got != "x y" {
		t.Errorf("visited identifiers %q, want %q", got, "x y")
	}
}

type countVisitor struct{ n *int }

func (v countVisitor) Visit(n ast.Node) ast.Visitor {
	if n != nil {
		*v.n++
	}
	return v
}

func TestWalkAndChildren(t *testing.T) {
	f, _ := parser.Parse("", []byte("a = b + c(1);"))
	count := 0
	ast.Walk(countVisitor{&count}, f)
	// File, AssignStmt, a, BinaryExpr, b, IndexExpr, c, 1
	if count != 8 {
		t.Errorf("Walk visited %d nodes, want 8", count)
	}
	ast.Walk(countVisitor{&count}, nil) // must not panic
	var nilStmt *ast.ExprStmt
	ast.Walk(countVisitor{&count}, nilStmt)
	if count != 8 {
		t.Errorf("Walk visited nil nodes")
	}
	as := f.Body[0].(*ast.AssignStmt)
	kids := ast.Children(as)
	if len(kids) != 2 || kids[0] != as.LHS[0] || kids[1] != as.RHS {
		t.Errorf("Children(AssignStmt) = %v", kids)
	}
	// Nil fields are skipped.
	if kids := ast.Children(&ast.RangeExpr{Start: as.RHS, Stop: as.RHS}); len(kids) != 2 {
		t.Errorf("Children(RangeExpr without step) has %d entries", len(kids))
	}
	if kids := ast.Children(&ast.ExprStmt{}); len(kids) != 0 {
		t.Errorf("Children of empty ExprStmt = %v", kids)
	}
}

func TestSpanMethods(t *testing.T) {
	sp := token.Span{Start: token.Pos{Offset: 3, Line: 1, Col: 4}, End: token.Pos{Offset: 5, Line: 1, Col: 6}}
	// Every node type stores its span in a field named Sp and returns it.
	nodes := []ast.Node{
		&ast.File{}, &ast.Comment{}, &ast.ExprStmt{}, &ast.AssignStmt{}, &ast.IncDecStmt{}, &ast.IfStmt{},
		&ast.IfClause{}, &ast.WhileStmt{}, &ast.DoUntilStmt{}, &ast.ForStmt{}, &ast.SwitchStmt{},
		&ast.CaseClause{}, &ast.BreakStmt{}, &ast.ContinueStmt{}, &ast.ReturnStmt{}, &ast.DeclStmt{},
		&ast.Decl{}, &ast.TryStmt{}, &ast.UnwindProtectStmt{}, &ast.CommandStmt{}, &ast.CommandArg{},
		&ast.FunctionDef{}, &ast.Param{}, &ast.Classdef{}, &ast.Attr{}, &ast.PropertiesBlock{},
		&ast.Property{}, &ast.MethodsBlock{}, &ast.EventsBlock{}, &ast.EnumBlock{}, &ast.EnumItem{},
		&ast.Ident{}, &ast.Number{}, &ast.String{}, &ast.BinaryExpr{}, &ast.UnaryExpr{}, &ast.PostfixExpr{},
		&ast.ParenExpr{}, &ast.IndexExpr{}, &ast.FieldExpr{}, &ast.RangeExpr{}, &ast.MatrixExpr{},
		&ast.CellExpr{}, &ast.AnonFunc{}, &ast.FuncHandle{}, &ast.MagicColon{}, &ast.EndExpr{},
		&ast.Placeholder{}, &ast.AssignExpr{}, &ast.BadExpr{},
	}
	for _, n := range nodes {
		reflect.ValueOf(n).Elem().FieldByName("Sp").Set(reflect.ValueOf(sp))
		if n.Span() != sp {
			t.Errorf("%T.Span() = %v", n, n.Span())
		}
		if strings.Contains(ast.Dump(n), "unknown") {
			t.Errorf("Dump(%T) = %q", n, ast.Dump(n))
		}
		_ = ast.Children(n)
	}
}
