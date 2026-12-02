package highlight

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// checkTiling verifies that spans cover src exactly, in order, without
// empty or mergeable neighbours.
func checkTiling(t testing.TB, src []byte, spans []Span) {
	t.Helper()
	off := 0
	for i, sp := range spans {
		if sp.Start != off || sp.End <= sp.Start || sp.End > len(src) {
			t.Fatalf("span %d = %+v does not continue at %d (len %d) in %q", i, sp, off, len(src), src)
		}
		if i > 0 && spans[i-1].Class == sp.Class {
			t.Fatalf("spans %d and %d have the same class %v", i-1, i, sp.Class)
		}
		off = sp.End
	}
	if off != len(src) {
		t.Fatalf("spans end at %d, want %d in %q", off, len(src), src)
	}
}

// classes renders the non-whitespace spans as "text/class" items.
func classes(src string, opts Options) string {
	var parts []string
	for _, sp := range Classify([]byte(src), opts) {
		if sp.Class == Whitespace {
			continue
		}
		parts = append(parts, src[sp.Start:sp.End]+"/"+sp.Class.String())
	}
	return strings.Join(parts, " ")
}

func TestClassify(t *testing.T) {
	tests := []struct {
		src  string
		opts Options
		want string
	}{
		{"x = 1;", Options{}, "x/identifier =/operator 1/number ;/punctuation"},
		{"y = sin(x) + 2.5e3i", Options{}, "y/identifier =/operator sin/function (/punctuation x/identifier )/punctuation +/operator 2.5e3i/number"},
		{"a = [1 2]; b = a(2)", Options{}, "a/identifier =/operator [/punctuation 1/number 2/number ];/punctuation b/identifier =/operator a/identifier (/punctuation 2/number )/punctuation"},
		{"if x, disp('hi'), end % done", Options{},
			"if/keyword x/identifier ,/punctuation disp/function (/punctuation 'hi'/string ),/punctuation end/keyword % done/comment"},
		{"hold on", Options{}, "hold/function on/command"},
		{"print -dpng 'a b.png'", Options{}, "print/function -dpng/command 'a b.png'/command"},
		{"f = @sin; g = @(t) t';", Options{},
			"f/identifier =/operator @/operator sin/function ;/punctuation g/identifier =/operator @/operator (/punctuation t/identifier )/punctuation t/identifier '/operator ;/punctuation"},
		{"f = @(x) 'str'; g = @()'a';", Options{},
			"f/identifier =/operator @/operator (/punctuation x/identifier )/punctuation 'str'/string ;/punctuation g/identifier =/operator @/operator ()/punctuation 'a'/string ;/punctuation"},
		{"s.end = x(end)", Options{}, "s/identifier ./punctuation end/identifier =/operator x/function (/punctuation end/keyword )/punctuation"},
		{"x = pi", Options{KnownFunctions: []string{"pi"}}, "x/identifier =/operator pi/function"},
		{"pi = 3; x = pi", Options{KnownFunctions: []string{"pi"}}, "pi/identifier =/operator 3/number ;/punctuation x/identifier =/operator pi/identifier"},
		{"v -1", Options{}, "v/function -1/command"},
		{"v -1", Options{KnownVars: []string{"v"}}, "v/identifier -/operator 1/number"},
		{"function r = area(w, h)\n r = w * h;\nend", Options{},
			"function/keyword r/identifier =/operator area/function (/punctuation w/identifier ,/punctuation h/identifier )/punctuation r/identifier =/operator w/identifier */operator h/identifier ;/punctuation end/keyword"},
		{"function setup\n", Options{}, "function/keyword setup/function"},
		{"x = 1 + ... note\n 2", Options{}, "x/identifier =/operator 1/number +/operator .../operator  note/comment 2/number"},
		{"x = 1 + ...\n 2", Options{}, "x/identifier =/operator 1/number +/operator .../operator 2/number"},
		{"%{\nblock\n%}\nx", Options{}, "%{\nblock\n%}/comment x/identifier"},
		{"x = $ + 'open", Options{}, "x/identifier =/operator $/error +/operator 'open/error"},
		{`s = "a\tb"`, Options{}, `s/identifier =/operator "a\tb"/string`},
		{"while k <= 3 && ~done, k++; endwhile", Options{},
			"while/keyword k/identifier <=/operator 3/number &&/operator ~/operator done/identifier ,/punctuation k/identifier ++/operator ;/punctuation endwhile/keyword"},
	}
	for _, tt := range tests {
		checkTiling(t, []byte(tt.src), Classify([]byte(tt.src), tt.opts))
		if got := classes(tt.src, tt.opts); got != tt.want {
			t.Errorf("Classify(%q)\n got: %s\nwant: %s", tt.src, got, tt.want)
		}
	}
	if spans := Classify(nil, Options{}); len(spans) != 0 {
		t.Errorf("Classify(nil) = %v", spans)
	}
}

func TestClassString(t *testing.T) {
	want := []string{"whitespace", "keyword", "identifier", "function", "number", "string", "comment", "operator", "punctuation", "command", "error"}
	for i, w := range want {
		if got := Class(i).String(); got != w {
			t.Errorf("Class(%d) = %q, want %q", i, got, w)
		}
	}
	if Class(99).String() != "unknown" || Class(-1).String() != "unknown" {
		t.Error("out-of-range class name")
	}
}

func TestHTML(t *testing.T) {
	src := []byte("if a < b && s == \"<&>\"\n  x = '</span>'; % <b>\nend")
	got := HTML(src, Options{})
	want := `<pre class="oct-code"><code><span class="oct-keyword">if</span> <span class="oct-identifier">a</span> ` +
		`<span class="oct-operator">&lt;</span> <span class="oct-identifier">b</span> <span class="oct-operator">&amp;&amp;</span> ` +
		`<span class="oct-identifier">s</span> <span class="oct-operator">==</span> <span class="oct-string">&#34;&lt;&amp;&gt;&#34;</span>` + "\n  " +
		`<span class="oct-identifier">x</span> <span class="oct-operator">=</span> <span class="oct-string">&#39;&lt;/span&gt;&#39;</span>` +
		`<span class="oct-punctuation">;</span> <span class="oct-comment">% &lt;b&gt;</span>` + "\n" +
		`<span class="oct-keyword">end</span></code></pre>`
	if got != want {
		t.Errorf("HTML:\n got: %s\nwant: %s", got, want)
	}
	// Stripping tags and unescaping gives back the source.
	if back := stripHTML(got); back != string(src) {
		t.Errorf("HTML does not round-trip:\n got %q\nwant %q", back, src)
	}
	frag := HTML([]byte("x<1"), Options{Fragment: true, ClassPrefix: "m-"})
	if frag != `<span class="m-identifier">x</span><span class="m-operator">&lt;</span><span class="m-number">1</span>` {
		t.Errorf("fragment = %s", frag)
	}
	// No raw markup can leak from hostile source text.
	evil := HTML([]byte("<script>alert('x')</script> \"<img src=x>\" % <!-- \n$<b>"), Options{})
	inner := strings.TrimSuffix(strings.TrimPrefix(evil, `<pre class="oct-code"><code>`), "</code></pre>")
	if regexp.MustCompile(`<(?:/?span[^<>]*)>`).ReplaceAllString(inner, "") != regexp.MustCompile(`<[^>]*>`).ReplaceAllString(inner, "") {
		t.Errorf("unexpected tags in %s", inner)
	}
	if strings.Contains(inner, "<script") || strings.Contains(inner, "<img") {
		t.Errorf("unescaped markup in %s", inner)
	}
	for _, cls := range []string{"keyword", "identifier", "function", "number", "string", "comment", "operator", "punctuation", "command", "error", "code"} {
		if !strings.Contains(DefaultCSS, ".oct-"+cls+" ") {
			t.Errorf("DefaultCSS lacks .oct-%s", cls)
		}
	}
	if !strings.Contains(DefaultCSS, "prefers-color-scheme: dark") {
		t.Error("DefaultCSS lacks a dark theme")
	}
}

var tagRE = regexp.MustCompile(`<[^>]*>`)

func stripHTML(s string) string {
	s = tagRE.ReplaceAllString(s, "")
	r := strings.NewReplacer("&lt;", "<", "&gt;", ">", "&#34;", `"`, "&#39;", "'", "&amp;", "&")
	return r.Replace(s)
}

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestANSI(t *testing.T) {
	src := []byte("if x % c\n  hold on\nend\n%{\nmulti\nline\n%}\ns = 'q';")
	got := ANSI(src, Options{})
	if back := ansiRE.ReplaceAllString(got, ""); back != string(src) {
		t.Errorf("ANSI does not round-trip:\n got %q\nwant %q", back, src)
	}
	if !strings.Contains(got, "\x1b[1;35mif\x1b[0m") || !strings.Contains(got, "\x1b[32m'q'\x1b[0m") {
		t.Errorf("ANSI output lacks expected colours: %q", got)
	}
	// Every line of a multi-line comment is coloured on its own.
	if !strings.Contains(got, "\x1b[2;37mmulti\x1b[0m\n\x1b[2;37mline\x1b[0m\n") {
		t.Errorf("multi-line comment not coloured per line: %q", got)
	}
	if ANSI(nil, Options{}) != "" {
		t.Error("ANSI(nil) should be empty")
	}
}

func TestTestdataTiling(t *testing.T) {
	files, _ := filepath.Glob("../testdata/parse/*.m")
	if len(files) == 0 {
		t.Fatal("no testdata scripts found")
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		spans := Classify(src, Options{})
		checkTiling(t, src, spans)
		for _, sp := range spans {
			if sp.Class == Error {
				t.Errorf("%s: error span %q", path, src[sp.Start:sp.End])
			}
		}
		if back := stripHTML(HTML(src, Options{})); back != string(src) {
			t.Errorf("%s: HTML does not round-trip", path)
		}
		if back := ansiRE.ReplaceAllString(ANSI(src, Options{}), ""); back != string(src) {
			t.Errorf("%s: ANSI does not round-trip", path)
		}
	}
}

func FuzzClassify(f *testing.F) {
	for _, s := range []string{"", "x = [1 -2]'; % c", "hold on", "'open", "...", "%{\n", "a\r\nb", "\\\n", "x ... c", "\xff$"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		checkTiling(t, src, Classify(src, Options{KnownFunctions: []string{"x"}}))
		if back := stripHTML(HTML(src, Options{})); back != string(src) {
			t.Fatalf("HTML does not round-trip for %q: %q", src, back)
		}
	})
}
