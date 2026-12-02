package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestScanFixture(t *testing.T) {
	available := map[string]bool{"zeros": true, "size": true, "printf": true, "numel": true, "disp": true, "nargin": true, "hold": true}
	rep, err := scan([]string{"testdata/tree"}, func(name string) string {
		if available[name] {
			return "builtin"
		}
		return "missing"
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Files != 6 || rep.ParseFailed != 1 || len(rep.FirstErrors) != 1 {
		t.Errorf("files = %d, parse failures = %d, errors = %v", rep.Files, rep.ParseFailed, rep.FirstErrors)
	}
	if !strings.Contains(rep.FirstErrors[0], "broken.m") {
		t.Errorf("first error = %q", rep.FirstErrors[0])
	}
	type row struct {
		sites, files int
		status       string
	}
	got := map[string]row{}
	for _, u := range rep.Usages {
		got[u.Name] = row{u.Sites, u.Files, u.Status}
	}
	want := map[string]row{
		"frobnicate": {4, 3, "missing"}, // call, @handle, in a function, in a script-defined function
		"zeros":      {2, 2, "builtin"},
		"size":       {2, 2, "builtin"},
		"nargin":     {2, 1, "builtin"},
		"wobble":     {1, 1, "missing"}, // inside an anonymous function
		"hold":       {1, 1, "builtin"}, // command syntax
		"printf":     {1, 1, "builtin"},
		"numel":      {1, 1, "builtin"},
		"disp":       {1, 1, "builtin"},
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s = %+v, want %+v", name, got[name], w)
		}
	}
	// Variables, parameters, loop variables, anonymous-function parameters,
	// persistent/global names, catch variables, local and tree-defined
	// functions and package names are not calls.
	for _, name := range []string{"x", "y", "f", "g", "k", "z", "t", "n", "v", "r", "a", "count", "shared", "err",
		"twice", "helper", "localsub", "cmdfn", "geo", "area", "broken", "ans"} {
		if _, ok := got[name]; ok {
			t.Errorf("%s reported as an external call: %+v", name, got[name])
		}
	}
	if len(got) != len(want) {
		t.Errorf("unexpected names: %v", got)
	}
	// ranking: most call sites first, then files, then name
	if rep.Usages[0].Name != "frobnicate" || rep.Usages[1].Name != "size" || rep.Usages[2].Name != "zeros" || rep.Usages[3].Name != "nargin" {
		t.Errorf("ranking = %v", rep.Usages[:4])
	}
}

func TestRunCLI(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"testdata/tree"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	text := out.String()
	for _, want := range []string{"NAME", "CALLS", "STATUS", "frobnicate  4      3      missing", "files parsed:            6",
		"files with parse errors: 1", "first parse errors:", "broken.m", "call sites covered:"} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
	// goctave's own function table decides the status
	if !strings.Contains(text, "zeros       2      2      builtin") {
		t.Errorf("zeros should be a builtin:\n%s", text)
	}

	out.Reset()
	if code := run([]string{"--missing", "--top", "1", "testdata/tree"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d", code)
	}
	table := strings.SplitN(out.String(), "\n\n", 2)[0]
	if lines := strings.Split(strings.TrimSpace(table), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[1], "frobnicate") {
		t.Errorf("--missing --top 1 table:\n%s", table)
	}

	// --path makes functions found there available
	out.Reset()
	if code := run([]string{"--path", "testdata/pathlib", "testdata/tree"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "frobnicate  4      3      path") {
		t.Errorf("--path not honoured:\n%s", out.String())
	}

	if code := run(nil, &out, &errb); code != 2 {
		t.Errorf("no arguments: exit %d", code)
	}
	if code := run([]string{"testdata/does-not-exist"}, &out, &errb); code != 1 {
		t.Errorf("missing directory: exit %d", code)
	}
	if code := run([]string{"--path", "testdata/does-not-exist", "testdata/tree"}, &out, &errb); code != 2 {
		t.Errorf("missing --path: exit %d", code)
	}
}
