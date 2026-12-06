package goctave

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// memWriter is a FileWriter that keeps the files in memory.
type memWriter struct {
	files map[string][]byte
	order []string
	fail  error
}

func (m *memWriter) WriteFile(name string, data []byte) error {
	if m.fail != nil {
		return m.fail
	}
	if m.files == nil {
		m.files = map[string][]byte{}
	}
	m.files[name] = data
	m.order = append(m.order, name)
	return nil
}

func TestRunBlockText(t *testing.T) {
	in := New()
	br, err := in.RunBlock(bg, "x = 5\ndisp('hi')\nwarning('careful')\nprintf('no newline')", BlockOptions{Name: "b1"})
	if err != nil || br.Err != nil {
		t.Fatal(err, br.Err)
	}
	if want := "x = 5\nhi\nwarning: careful\nno newline\n"; br.Text != want {
		t.Errorf("Text = %q, want %q", br.Text, want)
	}
	if br.Markdown != "" || br.Figures != nil || br.Result == nil || br.Duration <= 0 {
		t.Errorf("unexpected result: %+v", br)
	}
	// the workspace persists between blocks
	br, _ = in.RunBlock(bg, "y = x + 1;", BlockOptions{Name: "b2"})
	if br.Text != "" || br.Err != nil {
		t.Errorf("silent block: %q %v", br.Text, br.Err)
	}
	if y, _ := in.GetFloat("y"); y != 6 {
		t.Errorf("y = %v", y)
	}
	// warnings are part of Text also when the host routes them elsewhere,
	// and RunBlock captures also with WithCapture(false)
	var out, errw bytes.Buffer
	in = New(WithStdout(&out), WithStderr(&errw), WithCapture(false))
	br, _ = in.RunBlock(bg, "disp(1); warning('w'); disp(2)", BlockOptions{})
	if br.Text != "1\nwarning: w\n2\n" || out.String() != "1\n2\n" || errw.String() != "warning: w\n" {
		t.Errorf("Text %q, stdout %q, stderr %q", br.Text, out.String(), errw.String())
	}
}

func TestRunBlockErrors(t *testing.T) {
	in := New()
	// a function defined in one block fails when called from a later one
	if br, err := in.RunBlock(bg, "function check(v)\n  if v > 1\n    error('Nb:tooBig', 'value %d is too big', v);\n  end\nend", BlockOptions{Name: "defs", FirstLine: 10}); err != nil || br.Err != nil {
		t.Fatal(err, br.Err)
	}
	br, err := in.RunBlock(bg, "disp('start')\n\ncheck(1);\ncheck(7);\ndisp('never')", BlockOptions{Name: "use", FirstLine: 40})
	if err != nil {
		t.Fatalf("a failing block must not be a Go error: %v", err)
	}
	e := br.Err
	if e == nil || e.Kind != RuntimeError || e.Identifier != "Nb:tooBig" || e.Message != "value 7 is too big" {
		t.Fatalf("Err = %+v", e)
	}
	// lines are document lines: block "use" starts at 40, so check(7) is 43;
	// the error was raised on the 3rd line of block "defs" = 12
	if e.Line != 43 || e.EndLine != 43 || e.Inner.Name != "check" || e.Inner.Line != 12 || e.Inner.File != "defs" {
		t.Errorf("position: line %d-%d, inner %+v", e.Line, e.EndLine, e.Inner)
	}
	want := "start\nerror: value 7 is too big\nerror: called from\n    check at line 12 column 5\n"
	if br.Text != want {
		t.Errorf("Text = %q, want %q", br.Text, want)
	}
	if evs := br.Result.Events; len(evs) != 2 || evs[0].Line != 40 || evs[1].Kind != EventError || evs[1].Line != 43 {
		t.Errorf("events: %+v", evs)
	}

	// syntax error: nothing runs, the position is a document line
	br, err = in.RunBlock(bg, "a = 1;\nb = (2;\n", BlockOptions{Name: "syn", FirstLine: 100})
	if err != nil || br.Err == nil || br.Err.Kind != ParseError || br.Err.Line != 101 {
		t.Fatalf("syntax error: %v %+v", err, br.Err)
	}
	if _, ok := in.Get("a"); ok {
		t.Error("a block with a syntax error ran")
	}
	if d := br.Result.Diagnostics; len(d) == 0 || d[0].Line != 101 || d[0].Offset < 7 || d[0].Offset > 15 {
		t.Errorf("diagnostics: %+v", d)
	}
	if !strings.HasPrefix(br.Text, "error: parse error near line 101, column ") || !strings.HasSuffix(br.Text, "\n") {
		t.Errorf("Text = %q", br.Text)
	}

	// limits and timeouts are block failures too
	l := SafeLimits()
	l.MaxSteps = 5000
	in = New(WithLimits(l))
	br, err = in.RunBlock(bg, "disp('a')\nwhile true, end", BlockOptions{})
	if err != nil || br.Err == nil || br.Err.Kind != LimitError || !strings.HasPrefix(br.Text, "a\nerror: ") {
		t.Errorf("step limit: %v %+v %q", err, br.Err, br.Text)
	}
	in = New()
	start := time.Now()
	br, err = in.RunBlock(bg, "while true, end", BlockOptions{Timeout: 50 * time.Millisecond})
	if err != nil || br.Err == nil || br.Err.Kind != CancelledError || !errors.Is(br.Err, context.DeadlineExceeded) || !strings.HasPrefix(br.Text, "error: ") {
		t.Errorf("timeout: %v %+v", err, br.Err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("BlockOptions.Timeout ignored: %v", d)
	}
	// BlockOptions.Timeout replaces a shorter Limits.Timeout
	l = SafeLimits()
	l.Timeout = time.Millisecond
	in = New(WithLimits(l))
	br, _ = in.RunBlock(bg, "s = 0; for i = 1:20000, s = s + i; end, printf('%d\\n', s)", BlockOptions{Timeout: time.Minute})
	if br.Err != nil || br.Text != "200010000\n" {
		t.Errorf("longer block timeout: %v %q", br.Err, br.Text)
	}
	// exit is not an error
	br, err = in.RunBlock(bg, "disp(1); exit(3); disp(2)", BlockOptions{Timeout: time.Minute})
	if err != nil || br.Err != nil || !br.Result.Quit || br.Result.ExitStatus != 3 || br.Text != "1\n" {
		t.Errorf("exit: %v %+v %q", err, br.Result, br.Text)
	}
}

func TestRunBlockFigures(t *testing.T) {
	in := New()
	src := "plot(1:3); title('First  plot');\nfigure(3); bar([1 2 3]);\ndisp('done')"

	// in memory
	br, err := in.RunBlock(bg, src, BlockOptions{Name: "plots", FirstLine: 5})
	if err != nil || br.Err != nil {
		t.Fatal(err, br.Err)
	}
	if len(br.Figures) != 2 {
		t.Fatalf("%d figures", len(br.Figures))
	}
	f1, f3 := br.Figures[0], br.Figures[1]
	if f1.Number != 1 || f3.Number != 3 || f1.Path != "" || f1.MIME != "image/svg+xml" ||
		f1.Alt != "Figure 1: First plot" || f3.Alt != "Figure 3" || f1.Line != 5 || f3.Line != 6 {
		t.Errorf("figures: %+v / %+v", f1, f3)
	}
	if !bytes.HasPrefix(f1.Data, []byte("<svg")) && !bytes.HasPrefix(f1.Data, []byte("<?xml")) || !bytes.Contains(f1.Data, []byte("</svg>")) {
		t.Errorf("figure 1 is not an SVG document: %.60q", f1.Data)
	}

	// written through the host's writer
	in.Reset()
	w := &memWriter{}
	br, err = in.RunBlock(bg, src, BlockOptions{Name: "my plots/../x", FigureDir: "doc.md.assets", Writer: w, Theme: ThemeDark})
	if err != nil {
		t.Fatal(err)
	}
	wantNames := []string{filepath.Join("doc.md.assets", "my_plots_.._x-fig1.svg"), filepath.Join("doc.md.assets", "my_plots_.._x-fig3.svg")}
	if !reflect.DeepEqual(w.order, wantNames) || br.Figures[0].Path != wantNames[0] || br.Figures[1].Path != wantNames[1] {
		t.Errorf("written %v, paths %q %q", w.order, br.Figures[0].Path, br.Figures[1].Path)
	}
	if !bytes.Equal(w.files[wantNames[0]], br.Figures[0].Data) || bytes.Equal(br.Figures[0].Data, f1.Data) {
		t.Error("written data differs from Data, or the dark theme equals the light one")
	}

	// pattern; a pattern cannot leave the directory
	in.Reset()
	w = &memWriter{}
	if _, err = in.RunBlock(bg, "plot(1:3)", BlockOptions{Name: "p", FigureDir: "a", Writer: w, FigureNamePattern: "../<ext>/fig-<N>-of-<name>.<ext>"}); err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join("a", ".._svg_fig-1-of-p.svg")}; !reflect.DeepEqual(w.order, want) {
		t.Errorf("pattern: %v", w.order)
	}
	// a block without a name
	in.Reset()
	w = &memWriter{}
	in.RunBlock(bg, "plot(1:3)", BlockOptions{FigureDir: "a", Writer: w})
	if want := []string{filepath.Join("a", "block-fig1.svg")}; !reflect.DeepEqual(w.order, want) {
		t.Errorf("default name: %v", w.order)
	}

	// a writer failure is a host-side error; the block result stays valid
	in.Reset()
	w = &memWriter{fail: errors.New("disk full")}
	br, err = in.RunBlock(bg, src, BlockOptions{Name: "p", FigureDir: "a", Writer: w})
	if err == nil || !strings.Contains(err.Error(), "disk full") || !strings.Contains(err.Error(), "figure 1") ||
		br == nil || br.Text != "done\n" || len(br.Figures) != 0 || br.Err != nil {
		t.Errorf("writer failure: %v %+v", err, br)
	}

	// the default writer writes to disk, and leaves unchanged files alone
	in.Reset()
	dir := filepath.Join(t.TempDir(), "nb.md.assets")
	br, err = in.RunBlock(bg, src, BlockOptions{Name: "p", FigureDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "p-fig1.svg")
	onDisk, rerr := os.ReadFile(file)
	if rerr != nil || !bytes.Equal(onDisk, br.Figures[0].Data) {
		t.Fatalf("file on disk: %v", rerr)
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(file, old, old)
	in.Reset()
	if _, err = in.RunBlock(bg, src, BlockOptions{Name: "p", FigureDir: dir}); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(file); st == nil || st.ModTime().After(old.Add(time.Minute)) {
		t.Error("an unchanged figure file was rewritten")
	}

	// only figures the block touched are reported; they stay open ...
	in.Reset()
	in.RunBlock(bg, "plot(1:3)", BlockOptions{})
	br, _ = in.RunBlock(bg, "x = 1;", BlockOptions{})
	if len(br.Figures) != 0 {
		t.Errorf("untouched figure reported: %d", len(br.Figures))
	}
	br, _ = in.RunBlock(bg, "hold on; plot([3 2 1]);", BlockOptions{})
	if len(br.Figures) != 1 || br.Figures[0].Number != 1 || len(in.Figures()) != 1 {
		t.Errorf("figure continued in a later block: %+v", br.Figures)
	}
	// ... unless CloseFigures asks for a fresh start
	br, _ = in.RunBlock(bg, "figure; plot(1:2)", BlockOptions{CloseFigures: true})
	if len(br.Figures) != 1 || br.Figures[0].Number != 2 || len(in.Figures()) != 0 {
		t.Errorf("CloseFigures: %+v, %d open", br.Figures, len(in.Figures()))
	}
	br, _ = in.RunBlock(bg, "plot(1:2)", BlockOptions{CloseFigures: true})
	if len(br.Figures) != 1 || br.Figures[0].Number != 1 {
		t.Errorf("numbering after CloseFigures: %+v", br.Figures)
	}
	// figures of a failing block are kept
	br, _ = in.RunBlock(bg, "plot(1:2); error('x')", BlockOptions{})
	if len(br.Figures) != 1 || br.Err == nil {
		t.Errorf("figures of a failing block: %d", len(br.Figures))
	}
}

func TestRunBlockPNG(t *testing.T) {
	if pngRender == nil {
		t.Skip("built with -tags goctave_nopng")
	}
	in := New()
	w := &memWriter{}
	br, err := in.RunBlock(bg, "plot(1:10, (1:10).^2); title('squares')", BlockOptions{Name: "sq", FigureFormat: FigurePNG, FigureDir: "out", Writer: w})
	if err != nil {
		t.Fatal(err)
	}
	if len(br.Figures) != 1 {
		t.Fatalf("%d figures", len(br.Figures))
	}
	f := br.Figures[0]
	if f.MIME != "image/png" || f.Path != filepath.Join("out", "sq-fig1.png") || !bytes.HasPrefix(f.Data, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("PNG figure: %s %s %.8q", f.MIME, f.Path, f.Data)
	}
	// deterministic bytes
	br2, err := New().RunBlock(bg, "plot(1:10, (1:10).^2); title('squares')", BlockOptions{FigureFormat: FigurePNG})
	if err != nil || !bytes.Equal(br2.Figures[0].Data, f.Data) {
		t.Errorf("PNG output is not reproducible (%v)", err)
	}
	// the size limit applies
	l := SafeLimits()
	l.MaxSVGBytes = 500
	if _, err := New(WithLimits(l)).RunBlock(bg, "plot(1:10)", BlockOptions{FigureFormat: FigurePNG}); !errors.Is(err, ErrFigureTooLarge) {
		t.Errorf("PNG over the size limit: %v", err)
	}
}

func TestRunBlockMarkdown(t *testing.T) {
	in := New()
	src := "x = 5\n" +
		"name = 'Ann'\n" +
		"disp('plain text')\n" +
		"A = [1 2; 3 4.5]\n" +
		"printf('a|b\\n```\\ncode\\n')\n" +
		"c = {'p', 1; 'q', 2}\n" +
		"e = []\n" +
		"n3 = zeros(2, 2, 2);\nn3\n" +
		"warning('w1')\n" +
		"error('stop here')\n"
	br, err := in.RunBlock(bg, src, BlockOptions{Markdown: true})
	if err != nil {
		t.Fatal(err)
	}
	want := "`x = 5`\n" +
		"\n" +
		"`name = Ann`\n" +
		"\n" +
		"```text\nplain text\n```\n" +
		"\n" +
		"`A` =\n\n| 1 | 2 |\n|--:|--:|\n| 1 | 2.0000 |\n| 3 | 4.5000 |\n" +
		"\n" +
		"````text\na|b\n```\ncode\n````\n" +
		"\n" +
		"`c` =\n\n| 1 | 2 |\n|:--|--:|\n| p | 1 |\n| q | 2 |\n" +
		"\n" +
		"`e = [](0x0)`\n" +
		"\n" +
		"```text\nn3 =\n\nans(:,:,1) =\n\n   0   0\n   0   0\n\nans(:,:,2) =\n\n   0   0\n   0   0\n```\n" +
		"\n" +
		"```text\nwarning: w1\nerror: stop here\n```\n"
	if br.Markdown != want {
		t.Errorf("Markdown:\n--- got\n%s--- want\n%s", br.Markdown, want)
	}
	// Text is unaffected by the Markdown option
	plain, _ := New().RunBlock(bg, src, BlockOptions{})
	if plain.Text != br.Text || plain.Markdown != "" {
		t.Error("Text differs with Markdown on")
	}
	// values displayed inside loops and functions keep their place
	br, _ = in.RunBlock(bg, "for k = 1:2, v = [k k], disp('--'), end", BlockOptions{Markdown: true})
	want = "`v` =\n\n| 1 | 2 |\n|--:|--:|\n| 1 | 1 |\n\n```text\n--\n```\n\n`v` =\n\n| 1 | 2 |\n|--:|--:|\n| 2 | 2 |\n\n```text\n--\n```\n"
	if br.Markdown != want {
		t.Errorf("loop Markdown:\n--- got\n%s--- want\n%s", br.Markdown, want)
	}
	// nothing printed: empty
	if br, _ := in.RunBlock(bg, "q = 1;", BlockOptions{Markdown: true}); br.Markdown != "" {
		t.Errorf("Markdown of a silent block: %q", br.Markdown)
	}
	// hostile strings cannot break out of a table
	br, _ = in.RunBlock(bg, "h = {'<script>alert(1)</script>', '| x |'; '[a](javascript:b)', sprintf('l1\\nl2')}", BlockOptions{Markdown: true})
	if strings.Contains(br.Markdown, "<script>") || strings.Contains(br.Markdown, "| | x |") || strings.Count(br.Markdown, "\n| ") != 3 {
		t.Errorf("escaping:\n%s", br.Markdown)
	}
}

func ExampleInterpreter_RunBlock() {
	in := New() // one interpreter per document

	// The first block of the document starts at line 12 of notes.md.
	br, err := in.RunBlock(bg, "x = 1:4;\ny = x .^ 2\nprintf('sum: %d\\n', sum(y));", BlockOptions{
		Name: "squares", FirstLine: 12, Markdown: true,
	})
	if err != nil {
		fmt.Println("host-side failure:", err)
	}
	fmt.Print(br.Text)
	fmt.Println("--- as Markdown:")
	fmt.Print(br.Markdown)

	// A later block sees the workspace of the earlier ones. A failing block
	// is a normal result: the error is part of the text to store.
	br, _ = in.RunBlock(bg, "plot(x, y); title('Squares');\nz = y(10)", BlockOptions{
		Name: "plot", FirstLine: 30,
	})
	fmt.Println("--- second block:")
	fmt.Print(br.Text)
	fmt.Println("failed at line", br.Err.Line)
	for _, fig := range br.Figures {
		fmt.Println(fig.Alt, fig.MIME, len(fig.Data) > 0)
	}
	// Output:
	// y =
	//
	//     1    4    9   16
	//
	// sum: 30
	// --- as Markdown:
	// `y` =
	//
	// | 1 | 2 | 3 | 4 |
	// |--:|--:|--:|--:|
	// | 1 | 4 | 9 | 16 |
	//
	// ```text
	// sum: 30
	// ```
	// --- second block:
	// error: y(10): out of bound 4 (dimensions are 1x4)
	// failed at line 31
	// Figure 1: Squares image/svg+xml true
}

// Without the PNG renderer (-tags goctave_nopng) a PNG block reports a
// clear error instead of failing obscurely.
func TestRunBlockPNGUnavailable(t *testing.T) {
	if pngRender != nil {
		t.Skip("PNG renderer linked in")
	}
	in := New()
	_, err := in.RunBlock(context.Background(), "plot(1:3);", BlockOptions{Name: "b", FigureFormat: FigurePNG})
	if err == nil || !strings.Contains(err.Error(), "PNG rendering is not available") {
		t.Fatalf("err = %v", err)
	}
}
