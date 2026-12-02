package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gdey/goctave"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	user := fstest.MapFS{
		"zeta.m":    {Data: []byte("disp('zeta')\n")},
		"alpha.m":   {Data: []byte("x = 6 * 7\n")},
		"notes.txt": {Data: []byte("not a script")},
	}
	ts := httptest.NewServer(newServer(user, goctave.Limits{Timeout: 2 * time.Second, MaxSteps: 200_000, MaxOutputBytes: 1 << 16}))
	t.Cleanup(ts.Close)
	return ts
}

func get(t *testing.T, u string) (int, string) {
	t.Helper()
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func post(t *testing.T, base, name, src string) (int, string) {
	t.Helper()
	resp, err := http.PostForm(base+"/run", url.Values{"s": {name}, "src": {src}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestIndex(t *testing.T) {
	ts := testServer(t)
	code, body := get(t, ts.URL+"/")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	// embedded demos first, then the directory's scripts in order; other files are not listed
	iDemo, iAlpha, iZeta := strings.Index(body, `href="/?s=demo%2fhello.m"`), strings.Index(body, `href="/?s=alpha.m"`), strings.Index(body, `href="/?s=zeta.m"`)
	if iDemo < 0 || iAlpha < iDemo || iZeta < iAlpha || strings.Contains(body, "notes.txt") {
		t.Errorf("script list wrong (%d %d %d):\n%s", iDemo, iAlpha, iZeta, body)
	}
	// the first script is shown highlighted, with its source in the editor
	for _, want := range []string{`<span class="oct-keyword">function</span>`, `<span class="oct-comment">% Built-in demo`, `id="L1"`, "Press Run", ".oct-keyword"} {
		if !strings.Contains(body, want) {
			t.Errorf("index lacks %q", want)
		}
	}
	code, body = get(t, ts.URL+"/?s=alpha.m")
	if code != 200 || !strings.Contains(body, `<span class="oct-number">6</span>`) || !strings.Contains(body, `aria-current="page">alpha.m<`) {
		t.Errorf("alpha page wrong (status %d)", code)
	}
	for _, bad := range []string{"/?s=../main.go", "/?s=notes.txt", "/?s=nope.m"} {
		if code, body = get(t, ts.URL+bad); code != 404 || strings.Contains(body, "not a script") || strings.Contains(body, "package main") {
			t.Errorf("%s: status %d", bad, code)
		}
	}
	if code, _ = get(t, ts.URL+"/other"); code != 404 {
		t.Errorf("/other: status %d", code)
	}
}

func TestRun(t *testing.T) {
	ts := testServer(t)
	// a stored script by name
	code, body := get(t, ts.URL+"/run?s=alpha.m")
	if code != 200 || !strings.Contains(body, `<pre class="out">x = 42`) || !strings.Contains(body, "ran in ") {
		t.Errorf("GET /run: status %d\n%s", code, body)
	}
	// an edited, core-only script: highlighted source and ordered output
	src := "% edited <script>\ntotal = 0;\nfor k = 1:4\n  total = total + k;\nend\nprintf('total=%d\\n', total);\nwarning('heads up');\ndisp('<b>done</b>')\n"
	code, body = post(t, ts.URL, "alpha.m", src)
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	for _, want := range []string{
		`<span class="oct-keyword">for</span>`,
		`<span class="oct-function">printf</span>`,
		`<span class="oct-comment">% edited &lt;script&gt;</span>`,
		`<pre class="out">total=10` + "\n</pre>",
		`<pre class="warn">warning: heads up`,
		`<pre class="out">&lt;b&gt;done&lt;/b&gt;`,
		"(edited)",
		`<span class="ln" id="L2"><span class="oct-identifier">total</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("response lacks %q", want)
		}
	}
	if strings.Contains(body, "<b>done</b>") || strings.Contains(body, "% edited <script>") {
		t.Error("script text was not escaped")
	}
	result := body[strings.Index(body, `<section id="result">`):]
	if i, j, k := strings.Index(result, "total=10"), strings.Index(result, "warning: heads up"), strings.Index(result, "&lt;b&gt;done"); !(i >= 0 && i < j && j < k) {
		t.Error("blocks out of order")
	}
	if code, _ = get(t, ts.URL+"/run?s=nope.m"); code != 404 {
		t.Errorf("unknown script: status %d", code)
	}
}

func TestRunErrors(t *testing.T) {
	ts := testServer(t)
	// run-time error: partial output, message, line number, marked source line, stack
	src := "disp('before')\nfunction f(v)\n  error('bad value %d', v);\nend\nf(3)\ndisp('after')\n"
	_, body := post(t, ts.URL, "alpha.m", src)
	for _, want := range []string{`<pre class="out">before`, `role="alert"`, "bad value 3", `<a href="#L5">line 5</a>`,
		`<span class="ln err" id="L5">`, "<code>5 | f(3)</code>", "in <b>f</b> at line 3"} {
		if !strings.Contains(body, want) {
			t.Errorf("error page lacks %q", want)
		}
	}
	if strings.Contains(body, `<pre class="out">after`) || strings.Count(body, `class="ln err"`) != 1 {
		t.Error("error page shows too much")
	}
	// syntax error: nothing runs
	_, body = post(t, ts.URL, "alpha.m", "disp('never')\ny = (1 + ;\n")
	if !strings.Contains(body, "Syntax error") || !strings.Contains(body, `<span class="ln err" id="L2">`) || strings.Contains(body, `<pre class="out">`) {
		t.Errorf("syntax error page wrong:\n%s", body)
	}
	// limits
	_, body = post(t, ts.URL, "alpha.m", "while true\nend\n")
	if !strings.Contains(body, "Stopped: limit exceeded") {
		t.Errorf("limit page wrong")
	}
	// oversized request
	resp, err := http.PostForm(ts.URL+"/run", url.Values{"s": {"alpha.m"}, "src": {strings.Repeat("x = 1;\n", 200_000)}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("oversized: status %d", resp.StatusCode)
	}
}

func TestRunFigures(t *testing.T) {
	in := goctave.New()
	for _, fn := range []string{"plot", "linspace", "sin", "bar", "legend", "title"} {
		if !in.HasFunction(fn) {
			t.Fatalf("built-in %s is missing", fn)
		}
	}
	ts := testServer(t)
	code, body := get(t, ts.URL+"/run?s=demo/waves.m")
	if code != 200 || strings.Contains(body, `role="alert"`) {
		t.Fatalf("waves demo failed (status %d):\n%s", code, body)
	}
	if n := strings.Count(body, "<figure>"); n != 2 {
		t.Errorf("%d figures, want 2", n)
	}
	// one SVG per figure, in the requested theme only (the page used to
	// carry both themes, doubling its size)
	if strings.Count(body, "<svg") != 2 || !strings.Contains(body, `id="e`) {
		t.Error("expected exactly one SVG per figure")
	}
	_, dark := get(t, ts.URL+"/run?s=demo/waves.m&theme=dark")
	if strings.Count(dark, "<svg") != 2 || dark == body || !strings.Contains(dark, "#1b1d23") || strings.Contains(body, "#1b1d23") {
		t.Error("theme=dark should render the dark theme only")
	}
	// order: first output, figure 1, second output, figure 2, done
	result := body[strings.Index(body, `<section id="result">`):]
	idx := func(s string) int { return strings.Index(result, s) }
	order := []int{idx("Plotting 200 samples"), idx("Figure 1</figcaption>"), idx("max |sin - cos|"), idx("Figure 2</figcaption>"), idx(`<pre class="out">done`)}
	for i := 1; i < len(order); i++ {
		if order[i-1] < 0 || order[i] < order[i-1] {
			t.Errorf("blocks out of order: %v", order)
			break
		}
	}
	if !strings.Contains(body, "2 figures") {
		t.Error("figure count not shown")
	}
}

// TestConcurrentRuns checks that simultaneous requests do not influence
// each other (run with -race).
func TestConcurrentRuns(t *testing.T) {
	ts := testServer(t)
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			src := fmt.Sprintf("x = %d;\nfor k = 1:50, x = x + 1; end\nprintf('result %%d\\n', x);\n", i*1000)
			resp, err := http.PostForm(ts.URL+"/run", url.Values{"s": {"alpha.m"}, "src": {src}})
			if err != nil {
				errs <- err
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if want := fmt.Sprintf("result %d\n", i*1000+50); !strings.Contains(string(body), want) {
				errs <- fmt.Errorf("request %d: missing %q", i, want)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestHighlightLines(t *testing.T) {
	lines := highlightLines("%{\nblock\n%}\nx = 1;\n\ny = 'a<b';\n", 4)
	if len(lines) != 6 {
		t.Fatalf("%d lines, want 6", len(lines))
	}
	for i, want := range []string{
		`<span class="oct-comment">%{</span>`,
		`<span class="oct-comment">block</span>`,
		`<span class="oct-comment">%}</span>`,
	} {
		if string(lines[i].HTML) != want {
			t.Errorf("line %d = %q, want %q", i+1, lines[i].HTML, want)
		}
	}
	if !lines[3].Err || lines[2].Err || lines[3].N != 4 || lines[4].HTML != "" {
		t.Errorf("line marking wrong: %+v", lines)
	}
	if !strings.Contains(string(lines[5].HTML), "a&lt;b") {
		t.Errorf("escaping: %q", lines[5].HTML)
	}
	if highlightLines("", 0) != nil {
		t.Error("empty source should give no lines")
	}
}

// TestHardening covers the precautions of the example: headers, the
// Origin check, the cap on concurrent runs and the caps on figures.
func TestHardening(t *testing.T) {
	ts := testServer(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "script-src 'nonce-") ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("security headers missing: %v", resp.Header)
	}
	nonce := csp[strings.Index(csp, "'nonce-")+7:]
	nonce = nonce[:strings.Index(nonce, "'")]
	if !strings.Contains(string(body), `<script nonce="`+nonce+`">`) || strings.Count(string(body), "<script") != 1 {
		t.Error("the inline script must carry the CSP nonce")
	}

	// cross-origin POST
	for _, tc := range []struct {
		header, value string
		want          int
	}{
		{"Origin", "https://evil.example", http.StatusForbidden},
		{"Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		{"Origin", ts.URL, http.StatusOK},
		{"Sec-Fetch-Site", "same-origin", http.StatusOK},
	} {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/run", strings.NewReader(url.Values{"s": {"alpha.m"}, "src": {"disp(1)"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set(tc.header, tc.value)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("POST with %s: %s -> %d, want %d", tc.header, tc.value, resp.StatusCode, tc.want)
		}
	}
	if resp, err := http.Head(ts.URL + "/run?s=alpha.m"); err != nil || resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("HEAD /run: %v %v", resp, err)
	}
}

func TestBusy(t *testing.T) {
	srv := newServer(nil, goctave.Limits{Timeout: time.Second})
	srv.sem = make(chan struct{}, 1)
	srv.wait = 20 * time.Millisecond
	ts := httptest.NewServer(srv)
	defer ts.Close()
	started := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		close(started)
		code, _ := post(t, ts.URL, "x", "while true, end")
		done <- code
	}()
	<-started
	// Wait until the slow run holds the only slot.
	deadline := time.Now().Add(3 * time.Second)
	for len(srv.sem) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	resp, err := http.PostForm(ts.URL+"/run", url.Values{"s": {"x"}, "src": {"disp(1)"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" {
		t.Errorf("second run while busy: status %d", resp.StatusCode)
	}
	if code := <-done; code != 200 {
		t.Errorf("the slow run: status %d", code)
	}
}

func TestFigureCaps(t *testing.T) {
	limits := goctave.SafeLimits()
	limits.Timeout = 10 * time.Second
	limits.MaxSVGBytes = 40_000
	ts := httptest.NewServer(newServer(nil, limits))
	defer ts.Close()
	// more figures than the page shows
	code, body := post(t, ts.URL, "x", fmt.Sprintf("for i = 1:%d, figure(i); plot([i 2 3]); end", maxFigures+3))
	if code != 200 || strings.Count(body, "<svg") != maxFigures || strings.Count(body, "the page is full") != 3 {
		t.Errorf("status %d, %d figures, %d notes", code, strings.Count(body, "<svg"), strings.Count(body, "the page is full"))
	}
	// a figure whose SVG exceeds the size cap is replaced by a note
	code, body = post(t, ts.URL, "x", "plot(rand(1, 3000), 'o')")
	if code != 200 || strings.Contains(body, "<svg") || !strings.Contains(body, "could not be rendered") {
		t.Errorf("oversized figure: status %d, svg %v", code, strings.Contains(body, "<svg"))
	}
	if len(body) > 200_000 {
		t.Errorf("response of %d bytes", len(body))
	}
}
