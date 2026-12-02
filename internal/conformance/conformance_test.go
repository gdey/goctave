package conformance

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gdey/goctave/ast"
	"github.com/gdey/goctave/builtin"
	"github.com/gdey/goctave/interp"
	"github.com/gdey/goctave/parser"
)

const corpusDir = "../../testdata/conformance"

// dirResolver finds helper function files next to the script being run.
// Helpers start with "_" (other .m files in the directory are test
// scripts, often named after the function they test): a call to _NAME
// loads _NAME.m, and a call to NAME loads _NAME.m when that exists.
type dirResolver struct {
	dir   string
	cache map[string]*ast.File // nil entry: known missing
}

func (r *dirResolver) ResolveFunction(name, callerFile string) (*ast.File, bool) {
	if f, ok := r.cache[name]; ok {
		return f, f != nil
	}
	var found *ast.File
	cands := []string{"_" + name + ".m"}
	if strings.HasPrefix(name, "_") {
		cands = []string{name + ".m"}
	}
	for _, cand := range cands {
		path := filepath.Join(r.dir, cand)
		src, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		f, errs := parser.Parse(cand, src)
		if len(errs) > 0 {
			continue
		}
		found = f
		break
	}
	r.cache[name] = found
	return found, found != nil
}

// runScript executes one script in a fresh interpreter and returns
// everything it printed, with an uncaught error rendered the way Octave
// prints it.
func runScript(path string) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	in := interp.New()
	builtin.RegisterAll(in)
	in.SetStdout(&out)
	in.SetResolver(&dirResolver{dir: filepath.Dir(path), cache: map[string]*ast.File{}})
	in.SetLimits(interp.Limits{MaxSteps: 50_000_000, MaxOutputBytes: 16 << 20, MaxBytes: 512 << 20})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// The script runs under its file name ("foo.m"), so the interpreter
	// names it "foo" in the "called from" traces of warnings and errors,
	// as Octave does for a script file.
	if err := in.EvalString(ctx, filepath.Base(path), string(src)); err != nil {
		var ie *interp.Error
		if errors.As(err, &ie) {
			out.WriteString(ie.Report())
		} else {
			fmt.Fprintf(&out, "%s\n", err.Error())
		}
	}
	return out.String(), nil
}

// normalize strips trailing whitespace at the end of the text only.
func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimRight(s, " \t\n")
}

// traceLine matches one frame of a "called from" trace.
var traceLine = regexp.MustCompile(`^    (\S+)(?: at line \d+ column \d+)?$`)

// ownNames returns the names that may legitimately appear in the traces
// of a script: the script itself, the functions it defines and the helper
// function files of its directory.
// platformDependent marks KNOWN_DIFFS entries whose script matches the golden
// on some architectures and not on others; such an entry may match.
const platformDependent = "platform-dependent:"

func ownNames(path string, src []byte) map[string]bool {
	own := map[string]bool{strings.TrimSuffix(filepath.Base(path), ".m"): true, "@<anonymous>": true}
	if f, _ := parser.Parse(filepath.Base(path), src); f != nil {
		ast.Inspect(f, func(n ast.Node) bool {
			if d, ok := n.(*ast.FunctionDef); ok {
				own[d.Name] = true
			}
			return true
		})
	}
	if ents, err := os.ReadDir(filepath.Dir(path)); err == nil {
		for _, e := range ents {
			if n := e.Name(); strings.HasPrefix(n, "_") && strings.HasSuffix(n, ".m") {
				n = strings.TrimSuffix(n, ".m")
				own[n] = true
				own[strings.TrimPrefix(n, "_")] = true
			}
		}
	}
	return own
}

// stripForeignFrames removes from an output the trace frames of functions
// that are neither the script nor defined by it. In GNU Octave many
// library functions are written in Octave code, so a warning or error
// raised inside one lists a frame such as "    strcat at line 120 column
// 5"; goctave implements those functions natively and has no such frame
// (and must not invent one). The runner therefore compares the traces
// without them, in the golden and in the actual output alike. A "called
// from" header that is left without any frame is removed too.
func stripForeignFrames(s string, own map[string]bool) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if l != "warning: called from" && l != "error: called from" {
			out = append(out, l)
			continue
		}
		var kept []string
		j := i + 1
		for ; j < len(lines); j++ {
			m := traceLine.FindStringSubmatch(lines[j])
			if m == nil {
				break
			}
			if own[m[1]] {
				kept = append(kept, lines[j])
			}
		}
		if len(kept) > 0 {
			out = append(out, l)
			out = append(out, kept...)
		} else if strings.HasPrefix(l, "warning:") && j < len(lines) && lines[j] == "" {
			// The blank line that closes a warning trace goes with it.
			j++
		}
		i = j - 1
	}
	return strings.Join(out, "\n")
}

// knownDiffs reads KNOWN_DIFFS.txt: "<area>/<name> : reason" lines naming
// scripts whose output is known to differ from the golden for a reason
// that is not a defect of the interpreter worth emulating. They are run
// (they must not crash) and reported as known differences, not failures;
// an entry whose script matches its golden again is an error, so the list
// cannot go stale.
func knownDiffs(t *testing.T) map[string]string {
	known := map[string]string{}
	data, err := os.ReadFile(filepath.Join(corpusDir, "KNOWN_DIFFS.txt"))
	if err != nil {
		return known
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, reason, ok := strings.Cut(line, " : ")
		if !ok || strings.TrimSpace(reason) == "" {
			t.Errorf("KNOWN_DIFFS.txt: malformed line %q (want \"<area>/<name> : reason\")", line)
			continue
		}
		known[strings.TrimSpace(name)] = strings.TrimSpace(reason)
	}
	return known
}

// diff renders a readable line diff around the first difference.
func diff(want, got string) string {
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	first := 0
	for first < len(wl) && first < len(gl) && wl[first] == gl[first] {
		first++
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "first difference at line %d (want %d lines, got %d lines)\n", first+1, len(wl), len(gl))
	from := max(0, first-3)
	show := func(label string, lines []string) {
		fmt.Fprintf(&sb, "--- %s\n", label)
		for i := from; i < min(len(lines), first+8); i++ {
			mark := "  "
			if i >= first {
				mark = "> "
			}
			fmt.Fprintf(&sb, "%s%4d | %q\n", mark, i+1, lines[i])
		}
		if first >= len(lines) {
			fmt.Fprintf(&sb, "> (end of output)\n")
		}
	}
	show("want (golden)", wl)
	show("got", gl)
	return sb.String()
}

// firstUndefined returns the function name when the first differing line
// of the output is an "'NAME' undefined" error, which usually means a
// built-in that is not implemented yet.
func firstUndefined(want, got string) string {
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	i := 0
	for i < len(wl) && i < len(gl) && wl[i] == gl[i] {
		i++
	}
	if i >= len(gl) {
		return ""
	}
	line := gl[i]
	if j := strings.Index(line, "'"); j >= 0 && strings.HasSuffix(line, "' undefined") {
		return line[j+1 : len(line)-len("' undefined")]
	}
	return ""
}

// TestConformance runs every testdata/conformance/<area>/<name>.m whose
// name does not start with "_" and compares its output with <name>.golden.
// Run one script with: go test -run 'TestConformance/<area>/<name>'.
func TestConformance(t *testing.T) {
	var scripts []string
	err := filepath.WalkDir(corpusDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".m") || strings.HasPrefix(d.Name(), "_") {
			return nil
		}
		scripts = append(scripts, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walking corpus: %v", err)
	}
	sort.Strings(scripts)
	if len(scripts) == 0 {
		t.Skip("no conformance scripts found")
	}
	known := knownDiffs(t)
	seenKnown := map[string]bool{}
	var passed, failed, skipped, knownDiff int
	missing := map[string]int{} // first undefined function -> scripts blocked by it
	defer func() {
		t.Logf("conformance: %d passed, %d failed, %d known diff, %d skipped (no golden)", passed, failed, knownDiff, skipped)
		for name := range known {
			if !seenKnown[name] {
				t.Errorf("KNOWN_DIFFS.txt lists %s, which is not a script of the corpus", name)
			}
		}
		if len(missing) > 0 {
			names := make([]string, 0, len(missing))
			for n := range missing {
				names = append(names, fmt.Sprintf("%s(%d)", n, missing[n]))
			}
			sort.Strings(names)
			t.Logf("failures whose first difference is an undefined function: %s", strings.Join(names, " "))
		}
	}()
	for _, path := range scripts {
		rel, _ := filepath.Rel(corpusDir, path)
		name := strings.TrimSuffix(filepath.ToSlash(rel), ".m")
		t.Run(name, func(t *testing.T) {
			golden, err := os.ReadFile(strings.TrimSuffix(path, ".m") + ".golden")
			if err != nil {
				skipped++
				t.Skipf("no golden file for %s", name)
			}
			got, err := runScript(path)
			if err != nil {
				t.Fatalf("running %s: %v", name, err)
			}
			if dir := os.Getenv("CONFORMANCE_OUT"); dir != "" {
				// Debugging aid: keep the full actual output for diffing.
				_ = os.WriteFile(filepath.Join(dir, strings.ReplaceAll(name, "/", ".")+".out"), []byte(got), 0o644)
			}
			src, _ := os.ReadFile(path)
			own := ownNames(path, src)
			w := normalize(stripForeignFrames(normalize(string(golden)), own))
			g := normalize(stripForeignFrames(normalize(got), own))
			reason, isKnown := known[name]
			seenKnown[name] = true
			if w == g {
				if isKnown && strings.HasPrefix(reason, platformDependent) {
					// Last-bit floating-point results differ between CPU
					// architectures, so this entry may match on some.
					passed++
					return
				}
				if isKnown {
					failed++
					t.Errorf("%s matches its golden but is listed in KNOWN_DIFFS.txt (%s): remove the entry", name, reason)
					return
				}
				passed++
				return
			}
			if isKnown {
				knownDiff++
				t.Logf("known diff: %s: %s", name, reason)
				return
			}
			failed++
			if fn := firstUndefined(w, g); fn != "" {
				missing[fn]++
			}
			t.Errorf("output mismatch for %s\n%s", name, diff(w, g))
		})
	}
}
