// Command usage ranks the functions a collection of Octave .m files calls
// but does not define, and says which of them goctave already provides.
// It is the project's tool for deciding which built-ins to implement next:
// run it over a copy of Octave's own scripts directory or over a user's
// script collection.
//
//	go run ./tools/usage [--path dir]... [--missing] [--top N] dir...
//
// Every .m file under the given directories is parsed. An identifier
// counts as a call when it is used in a scope (script or function) that
// never assigns it and where it is not a parameter, output, loop variable
// or global/persistent name; command-syntax statements and @name handles
// count too. Calls to functions defined in the scanned files (by file name,
// subfunction or script-defined function) or found on --path are left out.
// The analysis is syntactic, so a variable created only by eval or load is
// reported as a call.
package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/gdey/goctave"
	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/parser"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(s string) error { *m = append(*m, s); return nil }

// usage is the aggregated count for one called name.
type usage struct {
	Name   string
	Sites  int
	Files  int
	Status string // "builtin", "path" or "missing"
}

// report is the result of scanning a set of directories.
type report struct {
	Files       int      // .m files read
	ParseFailed int      // files with syntax errors
	FirstErrors []string // the first few syntax errors
	Defined     int      // functions defined by the scanned files
	Usages      []usage  // ranked: most call sites first
}

// fileCalls holds the names one file calls, with the number of sites.
type fileCalls map[string]int

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("usage", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var paths multiFlag
	fl.Var(&paths, "path", "directory of .m files to treat as available (searched recursively; repeatable)")
	missingOnly := fl.Bool("missing", false, "list only the functions goctave does not provide")
	top := fl.Int("top", 0, "print at most N rows (0: all)")
	fl.Usage = func() {
		fmt.Fprintln(stderr, "usage: usage [--path dir]... [--missing] [--top N] dir...")
		fl.PrintDefaults()
	}
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() == 0 {
		fl.Usage()
		return 2
	}
	in := goctave.New(goctave.WithLoadPathRecursive(paths...))
	if err := in.PathError(); err != nil {
		fmt.Fprintln(stderr, "usage:", err)
		return 2
	}
	onPath := map[string]bool{}
	for _, n := range in.Resolver().Names() {
		onPath[n] = true
	}
	rep, err := scan(fl.Args(), func(name string) string {
		switch {
		case onPath[name]:
			return "path"
		case in.HasFunction(name):
			return "builtin"
		}
		return "missing"
	})
	if err != nil {
		fmt.Fprintln(stderr, "usage:", err)
		return 1
	}
	printReport(stdout, rep, *missingOnly, *top)
	return 0
}

// scan parses every .m file under dirs and aggregates the calls to
// functions the files do not define themselves. status classifies a name.
func scan(dirs []string, status func(name string) string) (*report, error) {
	rep := &report{}
	defined := map[string]bool{}
	var perFile []fileCalls
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".m") {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rep.Files++
			f, errs := parser.Parse(p, src)
			if len(errs) > 0 {
				rep.ParseFailed++
				if len(rep.FirstErrors) < 10 {
					rep.FirstErrors = append(rep.FirstErrors, errs[0].Error())
				}
			}
			base := strings.TrimSuffix(d.Name(), ".m")
			// A file in a +pkg directory defines pkg.name; code calls it
			// through the identifier "pkg".
			for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(p)), "/") {
				if strings.HasPrefix(part, "+") && len(part) > 1 {
					defined[part[1:]] = true
				}
			}
			defined[base] = true
			calls, local := analyse(f)
			if len(f.Functions) > 0 && !startsWithFunction(f) {
				// functions of a script file become command-line functions
				for n := range local {
					defined[n] = true
				}
			}
			perFile = append(perFile, calls)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	rep.Defined = len(defined)
	agg := map[string]*usage{}
	for _, calls := range perFile {
		for name, n := range calls {
			if defined[name] {
				continue
			}
			u := agg[name]
			if u == nil {
				u = &usage{Name: name}
				agg[name] = u
			}
			u.Sites += n
			u.Files++
		}
	}
	for _, u := range agg {
		u.Status = status(u.Name)
		rep.Usages = append(rep.Usages, *u)
	}
	sort.Slice(rep.Usages, func(i, j int) bool {
		a, b := rep.Usages[i], rep.Usages[j]
		if a.Sites != b.Sites {
			return a.Sites > b.Sites
		}
		if a.Files != b.Files {
			return a.Files > b.Files
		}
		return a.Name < b.Name
	})
	return rep, nil
}

func startsWithFunction(f *ast.File) bool {
	if len(f.Body) == 0 {
		return false
	}
	_, ok := f.Body[0].(*ast.FunctionDef)
	return ok
}

// analyse returns the external names a file calls (with site counts) and
// the names of the functions it defines.
func analyse(f *ast.File) (calls fileCalls, local map[string]bool) {
	calls = fileCalls{}
	local = map[string]bool{}
	var collectDefs func(n ast.Node)
	collectDefs = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			if fd, ok := n.(*ast.FunctionDef); ok {
				local[fd.Name] = true
			}
			return true
		})
	}
	collectDefs(f)

	// Script scope: the top-level statements that are not definitions.
	var top []ast.Node
	for _, s := range f.Body {
		switch d := s.(type) {
		case *ast.FunctionDef:
			analyseFunction(d, nil, local, calls)
		case *ast.Classdef:
			// not analysed
		default:
			top = append(top, s)
		}
	}
	sc := &scope{vars: map[string]bool{"ans": true}, local: local, calls: calls}
	for _, n := range top {
		sc.collectVars(n)
	}
	for _, n := range top {
		sc.visit(n, nil)
	}
	return calls, local
}

func analyseFunction(fd *ast.FunctionDef, parent map[string]bool, local map[string]bool, calls fileCalls) {
	sc := &scope{vars: map[string]bool{"ans": true, "varargin": true, "varargout": true}, local: local, calls: calls}
	for v := range parent { // a nested function shares its parent's variables
		sc.vars[v] = true
	}
	for _, o := range fd.Outputs {
		sc.vars[o.Name] = true
	}
	for _, p := range fd.Params {
		if !p.Ignored {
			sc.vars[p.Name] = true
		}
	}
	for _, s := range fd.Body {
		sc.collectVars(s)
	}
	for _, s := range fd.Body {
		if nested, ok := s.(*ast.FunctionDef); ok {
			analyseFunction(nested, sc.vars, local, calls)
			continue
		}
		sc.visit(s, nil)
	}
}

type scope struct {
	vars  map[string]bool
	local map[string]bool
	calls fileCalls
}

// baseIdent returns the variable an assignment target modifies.
func baseIdent(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.IndexExpr:
			e = x.X
		case *ast.FieldExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// collectVars records every name the scope assigns, declares or loops
// over. It does not descend into nested function definitions.
func (sc *scope) collectVars(n ast.Node) {
	ast.Inspect(n, func(n ast.Node) bool {
		mark := func(e ast.Expr) {
			if id := baseIdent(e); id != nil {
				sc.vars[id.Name] = true
			}
		}
		switch x := n.(type) {
		case *ast.FunctionDef:
			return false
		case *ast.AssignStmt:
			for _, l := range x.LHS {
				mark(l)
			}
		case *ast.AssignExpr:
			for _, l := range x.LHS {
				mark(l)
			}
		case *ast.ForStmt:
			for _, v := range x.Vars {
				mark(v)
			}
		case *ast.IncDecStmt:
			mark(x.X)
		case *ast.Decl:
			if x.Name != nil {
				sc.vars[x.Name.Name] = true
			}
		case *ast.TryStmt:
			if x.Ident != nil {
				sc.vars[x.Ident.Name] = true
			}
		}
		return true
	})
}

func (sc *scope) call(name string) {
	if name == "" || sc.vars[name] || sc.local[name] {
		return
	}
	sc.calls[name]++
}

// visit counts the calls below n. anon holds the parameters of the
// enclosing anonymous functions.
func (sc *scope) visit(n ast.Node, anon map[string]bool) {
	switch x := n.(type) {
	case nil:
		return
	case *ast.FunctionDef:
		return // handled as its own scope
	case *ast.Ident:
		if !anon[x.Name] {
			sc.call(x.Name)
		}
		return
	case *ast.FuncHandle:
		name := x.Name
		if i := strings.IndexByte(name, '.'); i >= 0 {
			name = name[:i]
		}
		if !anon[name] {
			sc.call(name)
		}
		return
	case *ast.AnonFunc:
		inner := make(map[string]bool, len(anon)+len(x.Params))
		for k := range anon {
			inner[k] = true
		}
		for _, p := range x.Params {
			inner[p.Name] = true
		}
		sc.visit(x.Body, inner)
		return
	}
	for _, c := range ast.Children(n) {
		sc.visit(c, anon)
	}
}

func printReport(w io.Writer, rep *report, missingOnly bool, top int) {
	var sitesAll, sitesHave, namesHave, namesMissing int
	for _, u := range rep.Usages {
		sitesAll += u.Sites
		if u.Status == "missing" {
			namesMissing++
		} else {
			namesHave++
			sitesHave += u.Sites
		}
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tCALLS\tFILES\tSTATUS")
	rows := 0
	for _, u := range rep.Usages {
		if missingOnly && u.Status != "missing" {
			continue
		}
		if top > 0 && rows >= top {
			break
		}
		fmt.Fprintf(tw, "%s\t%d\t%d\t%s\n", u.Name, u.Sites, u.Files, u.Status)
		rows++
	}
	tw.Flush()
	fmt.Fprintln(w)
	fmt.Fprintf(w, "files parsed:            %d\n", rep.Files)
	fmt.Fprintf(w, "files with parse errors: %d\n", rep.ParseFailed)
	fmt.Fprintf(w, "functions defined:       %d\n", rep.Defined)
	fmt.Fprintf(w, "external names called:   %d (%d available, %d missing)\n", len(rep.Usages), namesHave, namesMissing)
	if sitesAll > 0 {
		fmt.Fprintf(w, "call sites covered:      %d of %d (%.1f%%)\n", sitesHave, sitesAll, 100*float64(sitesHave)/float64(sitesAll))
	}
	if len(rep.FirstErrors) > 0 {
		fmt.Fprintln(w, "\nfirst parse errors:")
		for _, e := range rep.FirstErrors {
			fmt.Fprintln(w, "  "+e)
		}
	}
}
