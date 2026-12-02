package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/gdey/goctave"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// memWriter collects the figure files a run writes.
type memWriter map[string][]byte

func (m memWriter) WriteFile(name string, data []byte) error {
	m[filepath.ToSlash(name)] = append([]byte(nil), data...)
	return nil
}

func runSample(t *testing.T, doc string) (string, memWriter, int) {
	t.Helper()
	files := memWriter{}
	out, failed, err := process(doc, "sample.md.assets", goctave.FigureSVG, files)
	if err != nil {
		t.Fatal(err)
	}
	return out, files, failed
}

// TestGolden runs the sample notebook and compares the written document
// and its figure files with the golden copies, byte for byte. Refresh them
// with: go test ./examples/notebook -update
func TestGolden(t *testing.T) {
	src, err := os.ReadFile("testdata/sample.md")
	if err != nil {
		t.Fatal(err)
	}
	out, files, failed := runSample(t, string(src))
	if failed != 1 {
		t.Errorf("%d failed blocks, want 1 (the block named broken)", failed)
	}
	const golden = "testdata/sample.golden.md"
	if *update {
		if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			p := filepath.Join("testdata", strings.Replace(name, "sample.md.assets", "sample.golden.md.assets", 1))
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p, data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Errorf("document differs from %s (run with -update after an intended change):\n%s", golden, out)
	}
	var names []string
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	if strings.Join(names, " ") != "sample.md.assets/plot-fig1.svg" {
		t.Errorf("figure files: %v", names)
	}
	for _, name := range names {
		p := filepath.Join("testdata", strings.Replace(name, "sample.md.assets", "sample.golden.md.assets", 1))
		wantFig, err := os.ReadFile(p)
		if err != nil {
			t.Error(err)
			continue
		}
		if !bytes.Equal(files[name], wantFig) {
			t.Errorf("%s differs from %s (run with -update after an intended change)", name, p)
		}
	}

	// Determinism: a second run in a fresh interpreter is byte-identical.
	out2, files2, _ := runSample(t, string(src))
	if out2 != out || !bytes.Equal(files2["sample.md.assets/plot-fig1.svg"], files["sample.md.assets/plot-fig1.svg"]) {
		t.Error("two runs of the same notebook differ")
	}
	// Idempotence: running the written document replaces the stored
	// output instead of adding to it.
	out3, _, _ := runSample(t, out)
	if out3 != out {
		t.Errorf("re-running the output changed it:\n%s", out3)
	}
}

func TestProcessDetails(t *testing.T) {
	// stale output of every kind is replaced; unrelated fences stay
	doc := "```octave {#a}\nx = 2\n```\n\n```output {for=a}\nstale\n```\n\n<!-- goctave:figures for=a -->\n![old](old.svg)\n<!-- /goctave:figures -->\n\n" +
		"```sh\necho untouched\n```\n\n```output\nnot ours\n```\n"
	out, _, failed := runSample(t, doc)
	want := "```octave {#a}\nx = 2\n```\n\n```output {for=a}\nx = 2\n```\n\n" +
		"```sh\necho untouched\n```\n\n```output\nnot ours\n```\n"
	if out != want || failed != 0 {
		t.Errorf("got:\n%s\nwant:\n%s", out, want)
	}
	// error lines are document lines; output containing a fence gets a longer one
	doc = "intro\n\n```octave\ndisp('```')\nerror('boom at %d', 5)\n```\n"
	out, _, failed = runSample(t, doc)
	if failed != 1 || !strings.Contains(out, "````output {for=block-1}\n```\nerror: boom at 5\n````") {
		t.Errorf("got:\n%s", out)
	}
	in := goctave.New()
	br, _ := in.RunBlock(t.Context(), "disp(1)\nerror('x')", goctave.BlockOptions{FirstLine: 4})
	if br.Err == nil || br.Err.Line != 5 {
		t.Errorf("line = %+v", br.Err)
	}
	// timeout attribute
	doc = "```octave {#slow timeout=50ms}\nwhile true, end\n```\n\n```octave {#after}\ndisp('still running')\n```\n"
	out, _, failed = runSample(t, doc)
	if failed != 1 || !strings.Contains(out, "```output {for=slow}\nerror: ") || !strings.Contains(out, "```output {for=after}\nstill running\n```") {
		t.Errorf("got:\n%s", out)
	}
	// an unclosed block is an error, not a silent truncation
	if _, _, err := process("```octave\nx = 1\n", "a", goctave.FigureSVG, memWriter{}); err == nil {
		t.Error("unclosed block accepted")
	}
}
