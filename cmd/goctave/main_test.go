package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdey/goctave"
)

// cli runs the program and returns its exit status and output streams.
func cli(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func writeFile(t *testing.T, dir, name, src string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunScripts(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.m", "x = 20;\nprintf('a: %d\\n', x + 1);\n")
	b := writeFile(t, dir, "b.m", "printf('b sees x = %d\\n', x);\n")
	code, out, errs := cli(t, "", a, b)
	if code != 0 || out != "a: 21\nb sees x = 20\n" || errs != "" {
		t.Errorf("code %d, out %q, err %q", code, out, errs)
	}

	bad := writeFile(t, dir, "bad.m", "disp('one')\nfunction boom(v)\n  error('Demo:x', 'bad %d', v);\nend\nboom(3)\ndisp('two')\n")
	code, out, errs = cli(t, "", bad, a)
	if code != 1 || out != "one\n" {
		t.Errorf("code %d, out %q", code, out)
	}
	for _, want := range []string{"error: bad 3\n", "error: called from\n", "    boom at line 3 column 3\n", "near line 5, column 1 of " + bad} {
		if !strings.Contains(errs, want) {
			t.Errorf("stderr lacks %q:\n%s", want, errs)
		}
	}

	syn := writeFile(t, dir, "syn.m", "disp('never')\ny = (1 + ;\n")
	code, out, errs = cli(t, "", syn)
	if code != 1 || out != "" || !strings.Contains(errs, "parse error: "+syn+":2:10: ") {
		t.Errorf("code %d, out %q, err %q", code, out, errs)
	}

	quit := writeFile(t, dir, "quit.m", "disp('bye')\nexit(7)\ndisp('not shown')\n")
	if code, out, _ = cli(t, "", quit, a); code != 7 || out != "bye\n" {
		t.Errorf("exit: code %d, out %q", code, out)
	}
	if code, _, errs = cli(t, "", filepath.Join(dir, "missing.m")); code != 2 || !strings.Contains(errs, "missing.m") {
		t.Errorf("missing file: code %d, err %q", code, errs)
	}
	// warnings go to stderr
	w := writeFile(t, dir, "w.m", "warning('watch out'); disp('ok')\n")
	if code, out, errs = cli(t, "", w); code != 0 || out != "ok\n" || errs != "warning: watch out\nwarning: called from\n    w at line 1 column 1\n\n" {
		t.Errorf("warning: code %d, out %q, err %q", code, out, errs)
	}
}

func TestEvalFlag(t *testing.T) {
	code, out, errs := cli(t, "", "-e", "x = 6 * 7", "-e", "disp(x + 1)")
	if code != 0 || out != "x = 42\n43\n" || errs != "" {
		t.Errorf("code %d, out %q, err %q", code, out, errs)
	}
	if code, _, errs = cli(t, "", "-e", "error('nope')"); code != 1 || errs != "error: nope\n" {
		t.Errorf("code %d, err %q", code, errs)
	}
	if code, _, _ = cli(t, "", "-e", "x = 1", "file.m"); code != 2 {
		t.Errorf("-e with file: code %d", code)
	}
}

func TestLimitsFlags(t *testing.T) {
	code, _, errs := cli(t, "", "--max-steps", "500", "-e", "while true, end")
	if code != 1 || !strings.Contains(errs, "error: ") {
		t.Errorf("max-steps: code %d, err %q", code, errs)
	}
	code, _, errs = cli(t, "", "--timeout", "50ms", "-e", "while true, end")
	if code != 1 || !strings.Contains(errs, "error: ") {
		t.Errorf("timeout: code %d, err %q", code, errs)
	}
	if code, _, _ = cli(t, "", "--timeout", "soon", "-e", "1"); code != 2 {
		t.Errorf("bad duration: code %d", code)
	}
	if code, _, _ = cli(t, "", "--no-such-flag"); code != 2 {
		t.Errorf("unknown flag: code %d", code)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := cli(t, "", "--version")
	if code != 0 || out != "goctave "+goctave.Version+"\n" {
		t.Errorf("code %d, out %q", code, out)
	}
}

func TestLoadPath(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "lib/triple.m", "function y = triple(x)\n  y = 3 * x;\nend\n")
	writeFile(t, dir, "lib/nested/quad.m", "function y = quad(x)\n  y = 4 * x;\nend\n")
	writeFile(t, dir, "env/fromenv.m", "function y = fromenv()\n  y = 5;\nend\n")
	lib := filepath.Join(dir, "lib")

	code, out, errs := cli(t, "", "--path", lib, "-e", "disp(triple(2))")
	if code != 0 || out != "6\n" {
		t.Errorf("--path: code %d, out %q, err %q", code, out, errs)
	}
	if code, _, _ = cli(t, "", "--path", lib, "-e", "quad(1)"); code != 1 {
		t.Errorf("--path must not be recursive: code %d", code)
	}
	if code, out, _ = cli(t, "", "--rpath", lib, "-e", "disp(triple(1) + quad(1))"); code != 0 || out != "7\n" {
		t.Errorf("--rpath: code %d, out %q", code, out)
	}
	if code, _, _ = cli(t, "", "-e", "triple(2)"); code != 1 {
		t.Errorf("without --path: code %d", code)
	}
	t.Setenv("GOCTAVE_PATH", filepath.Join(dir, "env")+string(os.PathListSeparator)+lib)
	if code, out, _ = cli(t, "", "-e", "disp(fromenv() + triple(1))"); code != 0 || out != "8\n" {
		t.Errorf("GOCTAVE_PATH: code %d, out %q", code, out)
	}
	// a missing directory is a warning, not a failure
	code, out, errs = cli(t, "", "--path", filepath.Join(dir, "nope"), "-e", "disp(1)")
	if code != 0 || out != "1\n" || !strings.Contains(errs, "load path") {
		t.Errorf("missing path: code %d, out %q, err %q", code, out, errs)
	}
	// scripts may extend the path themselves
	if code, out, _ = cli(t, "", "-e", "addpath('"+filepath.Join(lib, "nested")+"'); disp(quad(2))"); code != 0 || out != "8\n" {
		t.Errorf("addpath: code %d, out %q", code, out)
	}
}

func TestREPL(t *testing.T) {
	input := strings.Join([]string{
		"x = 3",
		"if x > 2",
		"  disp('big')",
		"end",
		"function r = dbl(a)",
		"  r = 2 * a;",
		"end",
		"dbl(x)",
		"m = [1 2",
		"3 4];",
		"disp(m(2, 1))",
		"oops_undefined",
		"y = (1 + ;",
		"disp('still alive')",
		"x -1",
		"",
	}, "\n")
	code, out, errs := cli(t, input)
	if code != 0 {
		t.Errorf("code %d", code)
	}
	wantOut := []string{
		">> x = 3\n",
		">> .. .. big\n",
		">> .. .. >> ans = 6\n",
		">> .. >> 3\n",
		"still alive\n",
		">> ans = 2\n", // x is a variable: "x -1" is a subtraction
	}
	pos := 0
	for _, w := range wantOut {
		i := strings.Index(out[pos:], w)
		if i < 0 {
			t.Fatalf("stdout lacks %q after offset %d:\n%s", w, pos, out)
		}
		pos += i + len(w)
	}
	if !strings.HasPrefix(out, "goctave ") {
		t.Errorf("no banner: %q", out)
	}
	if !strings.Contains(errs, "error: 'oops_undefined' undefined\n") || !strings.Contains(errs, "parse error: 1:10: ") {
		t.Errorf("stderr = %q", errs)
	}

	// exit leaves with the given status; input after it is not read
	code, out, _ = cli(t, "disp(1)\nexit(5)\ndisp(2)\n")
	if code != 5 || strings.Contains(out, "2\n") || !strings.Contains(out, ">> 1\n") {
		t.Errorf("exit: code %d, out %q", code, out)
	}
	// end of input inside an open block reports the syntax error
	code, _, errs = cli(t, "while true\n  x = 1;\n")
	if code != 0 || !strings.Contains(errs, "parse error") {
		t.Errorf("unterminated: code %d, err %q", code, errs)
	}
}

func TestHighlightCommand(t *testing.T) {
	dir := t.TempDir()
	f := writeFile(t, dir, "h.m", "x = zeros(2); % c\n")
	code, out, _ := cli(t, "", "highlight", "--html", f)
	if code != 0 || !strings.Contains(out, `<pre class="oct-code">`) || !strings.Contains(out, `<span class="oct-function">zeros</span>`) ||
		!strings.Contains(out, `<span class="oct-comment">% c</span>`) {
		t.Errorf("html: code %d, out %q", code, out)
	}
	code, out, _ = cli(t, "", "highlight", f)
	if code != 0 || !strings.Contains(out, "\x1b[") || !strings.Contains(out, "zeros") {
		t.Errorf("ansi: code %d, out %q", code, out)
	}
	// standard input
	code, out, _ = cli(t, "y = 1;\n", "highlight", "--html")
	if code != 0 || !strings.Contains(out, `<span class="oct-identifier">y</span>`) {
		t.Errorf("stdin: code %d, out %q", code, out)
	}
	code, out, _ = cli(t, "", "highlight", "--css")
	if code != 0 || !strings.Contains(out, ".oct-keyword") {
		t.Errorf("css: code %d", code)
	}
	if code, _, _ = cli(t, "", "highlight", filepath.Join(dir, "missing.m")); code != 2 {
		t.Errorf("missing: code %d", code)
	}
}

func TestCheckCommand(t *testing.T) {
	dir := t.TempDir()
	good := writeFile(t, dir, "good.m", "for i = 1:3\n  disp(i)\nend\n")
	bad := writeFile(t, dir, "bad.m", "x = 1;\nif x\n  y = [1 2;\n")
	code, out, errs := cli(t, "", "check", good)
	if code != 0 || out != "" || errs != "" {
		t.Errorf("good: code %d, out %q, err %q", code, out, errs)
	}
	code, out, _ = cli(t, "", "check", good, bad)
	if code != 1 || !strings.HasPrefix(out, bad+":") || strings.Contains(out, good) {
		t.Errorf("bad: code %d, out %q", code, out)
	}
	// nothing is executed
	run := writeFile(t, dir, "run.m", "disp('executed')\n")
	if code, out, _ = cli(t, "", "check", run); code != 0 || out != "" {
		t.Errorf("check executed code: %q", out)
	}
	if code, _, _ = cli(t, "", "check"); code != 2 {
		t.Errorf("no files: code %d", code)
	}
	if code, out, _ = cli(t, "x = (", "check", "-"); code != 1 || !strings.HasPrefix(out, "-:1:") {
		t.Errorf("stdin: code %d, out %q", code, out)
	}
}

func TestFigures(t *testing.T) {
	if !goctave.New().HasFunction("plot") {
		t.Fatal("the plot built-in is missing")
	}
	dir := t.TempDir()
	script := writeFile(t, dir, "pic.m", "plot([1 2 3], [1 4 9]);\nfigure(3); plot([1 2], [2 1]);\ndisp('drawn')\n")
	// without --svg-dir: only a note on stderr
	code, out, errs := cli(t, "", script)
	if code != 0 || out != "drawn\n" || !strings.Contains(errs, "2 figures produced; use --svg-dir") {
		t.Errorf("code %d, out %q, err %q", code, out, errs)
	}
	svgDir := filepath.Join(dir, "out", "svg")
	code, _, errs = cli(t, "", "--svg-dir", svgDir, "--dark", script)
	if code != 0 {
		t.Fatalf("code %d, err %q", code, errs)
	}
	for _, name := range []string{"pic-fig1.svg", "pic-fig3.svg"} {
		data, err := os.ReadFile(filepath.Join(svgDir, name))
		if err != nil || !bytes.HasPrefix(data, []byte("<svg")) {
			t.Errorf("%s: %v", name, err)
		}
		if !strings.Contains(errs, name) {
			t.Errorf("stderr does not mention %s: %q", name, errs)
		}
	}
}

func TestMemoryAndFigureFlags(t *testing.T) {
	// the default budget turns a runaway allocation into an Octave error
	code, _, errs := cli(t, "", "-e", "x = zeros(1e5);")
	if code != 1 || !strings.Contains(errs, "out of memory") {
		t.Errorf("default memory limit: code %d, err %q", code, errs)
	}
	code, out, errs := cli(t, "", "--max-memory", "4M", "-e", "x = zeros(1000); disp('big')")
	if code != 1 || out != "" || !strings.Contains(errs, "out of memory") {
		t.Errorf("--max-memory 4M: code %d, out %q, err %q", code, out, errs)
	}
	code, out, errs = cli(t, "", "--max-memory", "64M", "-e", "x = zeros(1000); disp('fits')")
	if code != 0 || out != "fits\n" {
		t.Errorf("--max-memory 64M: code %d, out %q, err %q", code, out, errs)
	}
	// flags may follow the code / file names
	code, _, errs = cli(t, "", "-e", "x = zeros(1000);", "--max-memory=1048576")
	if code != 1 || !strings.Contains(errs, "out of memory") {
		t.Errorf("flag after -e: code %d, err %q", code, errs)
	}
	for _, bad := range []string{"lots", "-5", "12X", "99999999999G"} {
		if code, _, _ := cli(t, "", "--max-memory", bad, "-e", "1;"); code != 2 {
			t.Errorf("--max-memory %s: code %d, want 2", bad, code)
		}
	}
	var s sizeFlag
	for in, want := range map[string]int64{"0": 0, "1024": 1024, "2k": 2048, "3M": 3 << 20, "1G": 1 << 30, "5MB": 5 << 20, "1GiB": 1 << 30} {
		if err := s.Set(in); err != nil || int64(s) != want {
			t.Errorf("sizeFlag(%q) = %d, %v; want %d", in, int64(s), err, want)
		}
	}

	code, _, errs = cli(t, "", "--max-figures", "2", "-e", "for i = 1:5, figure; end")
	if code != 1 || !strings.Contains(errs, "too many") {
		t.Errorf("--max-figures: code %d, err %q", code, errs)
	}
	// --seed makes random numbers reproducible; the default is not
	_, a, _ := cli(t, "", "--seed", "7", "-e", "disp(rand())")
	_, b, _ := cli(t, "", "--seed", "7", "-e", "disp(rand())")
	_, c, _ := cli(t, "", "-e", "disp(rand())")
	_, d, _ := cli(t, "", "-e", "disp(rand())")
	if a != b || a == "" || c == d {
		t.Errorf("seeds: %q %q / %q %q", a, b, c, d)
	}
}

func TestScriptPathAccess(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	writeFile(t, dir, "lib/helper.m", "function y = helper()\n  y = 5;\nend\n")
	writeFile(t, other, "secret.m", "disp('secret')\n")
	script := writeFile(t, dir, "main.m", "addpath([here '/lib']);\ndisp(helper())\n")
	// a script may add directories next to itself ...
	pre := writeFile(t, dir, "pre.m", "here = '"+dir+"';\n")
	code, out, errs := cli(t, "", pre, script)
	if code != 0 || out != "5\n" {
		t.Errorf("addpath next to the script: code %d, out %q, err %q", code, out, errs)
	}
	// ... but not elsewhere, unless --allow-path says so
	esc := writeFile(t, dir, "esc.m", "source('"+filepath.Join(other, "secret.m")+"');\n")
	code, out, errs = cli(t, "", esc)
	if code != 1 || strings.Contains(out, "secret") || !strings.Contains(errs, "not allowed") {
		t.Errorf("source outside the allowed roots: code %d, out %q, err %q", code, out, errs)
	}
	code, out, errs = cli(t, "", "--allow-path", other, esc)
	if code != 0 || out != "secret\n" {
		t.Errorf("--allow-path: code %d, out %q, err %q", code, out, errs)
	}
}

func TestPNGDir(t *testing.T) {
	dir := t.TempDir()
	script := writeFile(t, dir, "pic.m", "plot([1 2 3], [1 4 9]);\ndisp('drawn')\n")
	pngDir := filepath.Join(dir, "png")
	svgDir := filepath.Join(dir, "svg")
	code, out, errs := cli(t, "", script, "--png-dir", pngDir, "--svg-dir", svgDir)
	if code != 0 || out != "drawn\n" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	data, err := os.ReadFile(filepath.Join(pngDir, "pic-fig1.png"))
	if err != nil || !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("PNG file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(svgDir, "pic-fig1.svg")); err != nil {
		t.Errorf("SVG file: %v", err)
	}
	if strings.Contains(errs, "figure produced") {
		t.Errorf("unexpected summary: %q", errs)
	}
}

func TestMarkdownMode(t *testing.T) {
	dir := t.TempDir()
	script := writeFile(t, dir, "report.m", "A = [1 2; 3 4.5]\ndisp('note')\nplot(1:3); title('Line');\n")
	code, out, errs := cli(t, "", "--markdown", "--svg-dir", filepath.Join(dir, "fig"), script)
	if code != 0 {
		t.Fatalf("code %d, err %q", code, errs)
	}
	want := "`A` =\n\n| 1 | 2 |\n|--:|--:|\n| 1 | 2.0000 |\n| 3 | 4.5000 |\n\n```text\nnote\n```\n" +
		"\n![Figure 1: Line](" + filepath.ToSlash(filepath.Join(dir, "fig", "report-fig1.svg")) + ")\n"
	if out != want {
		t.Errorf("markdown output:\n--- got\n%s--- want\n%s", out, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "fig", "report-fig1.svg")); err != nil {
		t.Error(err)
	}
	// -e, PNG, and an error: the error is part of the Markdown, status 1
	code, out, errs = cli(t, "", "--markdown", "--png-dir", filepath.Join(dir, "p"), "-e", "x = 3", "-e", "plot(1:2); error('bad')")
	if code != 1 || !strings.HasPrefix(out, "`x = 3`\n\n```text\nerror: bad\n```\n") || !strings.Contains(out, "p/eval-fig1.png)") {
		t.Errorf("code %d, out %q, err %q", code, out, errs)
	}
	// without a figure directory the figures are only counted
	code, out, errs = cli(t, "", "--markdown", "-e", "plot(1:2)")
	if code != 0 || out != "" || !strings.Contains(errs, "1 figure produced") {
		t.Errorf("code %d, out %q, err %q", code, out, errs)
	}
	if code, _, errs = cli(t, "", "--markdown"); code != 2 || !strings.Contains(errs, "--markdown needs") {
		t.Errorf("--markdown without input: code %d, err %q", code, errs)
	}
}
