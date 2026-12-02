// Command embed is a small web application that shows how a host program
// uses package goctave: it lists Octave scripts, shows a script as
// syntax-highlighted source, runs it in a fresh, resource-limited
// interpreter and displays the printed output and the figures in the order
// the script produced them.
//
//	go run ./examples/embed [--addr 127.0.0.1:8080] [--scripts dir]
//
// Everything is rendered on the server with html/template; the page works
// without JavaScript (a few lines of it only toggle the editor and pick the
// figure theme).
//
// The handlers run code that anybody who can reach the port sends, so the
// example shows the precautions a real host needs:
//
//   - every run gets a fresh interpreter under tight goctave.Limits (time,
//     steps, memory, output, figures, plot points, SVG size);
//   - at most --max-runs scripts run at once; further requests wait a
//     moment and are then refused with 429;
//   - figures are rendered under the request's deadline, in one theme
//     only, and the page stops adding figures at a total size cap;
//   - the http.Server has timeouts, responses carry a Content-Security-
//     Policy and nosniff, and POST /run refuses cross-origin requests.
//
// It listens on localhost by default. goctave bounds what a script can do
// to the process, but it is an interpreter, not a security boundary such
// as a container: think before exposing it to the Internet.
package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/gdey/goctave"
)

//go:embed demos/*.m
var demoFS embed.FS

//go:embed page.html
var pageHTML string

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	scripts := flag.String("scripts", "", "directory of .m scripts to list (default: examples/scripts if found)")
	timeout := flag.Duration("timeout", 5*time.Second, "time limit of one run")
	maxSteps := flag.Int64("max-steps", 50_000_000, "statement limit of one run")
	maxRuns := flag.Int("max-runs", 4, "number of scripts that may run at the same time")
	flag.Parse()

	dir := *scripts
	if dir == "" {
		for _, cand := range []string{"examples/scripts", "../scripts", "scripts"} {
			if st, err := os.Stat(cand); err == nil && st.IsDir() {
				dir = cand
				break
			}
		}
	}
	var userFS fs.FS
	if dir != "" {
		userFS = os.DirFS(dir)
		log.Printf("listing scripts from %s", dir)
	}
	// Start from the safe defaults and tighten them: a web request should
	// be much cheaper than a notebook block.
	limits := goctave.SafeLimits()
	limits.Timeout, limits.MaxSteps = *timeout, *maxSteps
	limits.MaxOutputBytes = 1 << 20
	limits.MaxBytes = 64 << 20
	limits.MaxFigures = maxFigures
	limits.MaxPlotPoints = 200_000
	limits.MaxSVGBytes = 2 << 20
	srv := newServer(userFS, limits)
	srv.sem = make(chan struct{}, max(1, *maxRuns))
	log.Printf("goctave embed example on http://%s/", *addr)
	hs := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      2**timeout + 30*time.Second, // run + render + slow client
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Fatal(hs.ListenAndServe())
}

const (
	// maxFigures is the number of figures one run may open and the page
	// shows.
	maxFigures = 16
	// maxPageSVGBytes caps the SVG markup of one response.
	maxPageSVGBytes = 8 << 20
	// queueWait is how long a request waits for a free run slot.
	queueWait = 2 * time.Second
)

// server holds only immutable state (and a semaphore), so its handlers are
// safe for concurrent requests; every run gets its own Interpreter.
type server struct {
	mux    *http.ServeMux
	tmpl   *template.Template
	userFS fs.FS // may be nil
	limits goctave.Limits
	sem    chan struct{} // one token per running script
	wait   time.Duration // how long a request waits for a token
}

func newServer(userFS fs.FS, limits goctave.Limits) *server {
	s := &server{
		mux:    http.NewServeMux(),
		tmpl:   template.Must(template.New("page").Parse(pageHTML)),
		userFS: userFS,
		limits: limits,
		sem:    make(chan struct{}, 4),
		wait:   queueWait,
	}
	s.mux.HandleFunc("/", s.handleIndex)
	s.mux.HandleFunc("/run", s.handleRun)
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	s.mux.ServeHTTP(w, r)
}

// sameOrigin reports whether a state-changing request comes from a page of
// this server: a browser sends Origin (and Sec-Fetch-Site) with every
// cross-origin POST. Requests without either header (curl, tests) pass.
func sameOrigin(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

// acquire takes a run slot, waiting up to s.wait for one.
func (s *server) acquire(ctx context.Context) bool {
	select {
	case s.sem <- struct{}{}:
		return true
	default:
	}
	t := time.NewTimer(s.wait)
	defer t.Stop()
	select {
	case s.sem <- struct{}{}:
		return true
	case <-t.C:
	case <-ctx.Done():
	}
	return false
}

// scriptNames lists the selectable scripts: the embedded demos first, then
// the files of the scripts directory.
func (s *server) scriptNames() []string {
	var names []string
	if des, err := fs.ReadDir(demoFS, "demos"); err == nil {
		for _, de := range des {
			names = append(names, "demo/"+de.Name())
		}
	}
	if s.userFS != nil {
		if des, err := fs.ReadDir(s.userFS, "."); err == nil {
			var user []string
			for _, de := range des {
				if !de.IsDir() && strings.HasSuffix(de.Name(), ".m") {
					user = append(user, de.Name())
				}
			}
			sort.Strings(user)
			names = append(names, user...)
		}
	}
	return names
}

// readScript returns the source of a listed script. Only names from
// scriptNames are accepted, so a request cannot reach other files.
func (s *server) readScript(name string) (string, bool) {
	for _, n := range s.scriptNames() {
		if n != name {
			continue
		}
		var data []byte
		var err error
		if rest, ok := strings.CutPrefix(name, "demo/"); ok {
			data, err = fs.ReadFile(demoFS, path.Join("demos", rest))
		} else {
			data, err = fs.ReadFile(s.userFS, name)
		}
		if err != nil {
			return "", false
		}
		return string(data), true
	}
	return "", false
}

// block is one item of the result column, in script order.
type block struct {
	Kind   string // "output", "warning", "figure"
	Text   string
	Number int
	SVG    template.HTML
}

type errorView struct {
	Kind    string
	Message string
	Line    int
	Source  string // the offending source line
	Stack   []goctave.Frame
	Diags   []goctave.Diagnostic
}

type pageData struct {
	Scripts  []string
	Current  string
	Source   string
	Lines    []sourceLine
	CSS      template.CSS
	Ran      bool
	Edited   bool
	Blocks   []block
	Err      *errorView
	Duration string
	Figures  int
	Version  string
	NotFound bool
	Dark     bool   // figures are rendered in the dark theme
	Nonce    string // of the inline script (Content-Security-Policy)
}

type sourceLine struct {
	N    int
	HTML template.HTML
	Err  bool
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	names := s.scriptNames()
	data := &pageData{Scripts: names, Dark: r.URL.Query().Get("theme") == "dark"}
	data.Current = r.URL.Query().Get("s")
	if data.Current == "" && len(names) > 0 {
		data.Current = names[0]
	}
	src, ok := s.readScript(data.Current)
	if !ok && data.Current != "" {
		data.NotFound = true
		w.WriteHeader(http.StatusNotFound)
	}
	data.Source = src
	s.render(w, data, 0)
}

func (s *server) handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodPost && !sameOrigin(r) {
		http.Error(w, "cross-origin request refused", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "request too large or malformed", http.StatusBadRequest)
		return
	}
	data := &pageData{Scripts: s.scriptNames(), Current: r.Form.Get("s"), Ran: true, Dark: r.Form.Get("theme") == "dark"}
	stored, known := s.readScript(data.Current)
	switch {
	case r.Method == http.MethodPost && r.PostForm.Has("src"):
		// the (possibly edited) source from the page
		data.Source = strings.ReplaceAll(r.PostForm.Get("src"), "\r\n", "\n")
		data.Edited = !known || data.Source != stored
	case known:
		data.Source = stored
	default:
		http.Error(w, "unknown script", http.StatusNotFound)
		return
	}

	// Bound the number of scripts running at once; each may use the whole
	// memory budget and a CPU core.
	if !s.acquire(r.Context()) {
		w.Header().Set("Retry-After", "2")
		http.Error(w, "the server is busy running other scripts, try again in a moment", http.StatusTooManyRequests)
		return
	}
	defer func() { <-s.sem }()

	// One fresh interpreter per run: no state is shared between requests.
	in := goctave.New(goctave.WithLimits(s.limits), goctave.WithRandomSeed())
	res, err := in.EvalNamed(r.Context(), data.Current, data.Source)
	// Rendering gets its own deadline: a figure can be cheap to build and
	// slow to draw.
	renderTimeout := s.limits.Timeout
	if renderTimeout <= 0 {
		renderTimeout = 10 * time.Second
	}
	rctx, cancel := context.WithTimeout(r.Context(), renderTimeout)
	defer cancel()
	theme := goctave.ThemeLight
	if data.Dark {
		theme = goctave.ThemeDark
	}
	svgBytes := 0

	errLine := 0
	var oe *goctave.Error
	if errors.As(err, &oe) {
		ev := &errorView{Kind: oe.Kind.String(), Message: oe.Message, Line: oe.Line, Diags: res.Diagnostics}
		for _, fr := range oe.Stack {
			if fr.Name != "" {
				ev.Stack = append(ev.Stack, fr)
			}
		}
		// The line is only meaningful in this source when the innermost
		// known position is in it (not in a function loaded from elsewhere).
		if lines := strings.Split(data.Source, "\n"); oe.Line >= 1 && oe.Line <= len(lines) {
			ev.Source = strings.TrimSpace(lines[oe.Line-1])
			errLine = oe.Line
		}
		data.Err = ev
	}
	for i, ev := range res.Timeline() {
		switch ev.Kind {
		case goctave.EventOutput, goctave.EventWarning:
			data.Blocks = append(data.Blocks, block{Kind: ev.Kind.String(), Text: ev.Text})
		case goctave.EventFigure:
			// Timeline has each figure once, in its finished state. Only
			// the theme the page asked for is rendered (the script on the
			// page sets it from prefers-color-scheme). Ids must be unique
			// within the page.
			if data.Figures >= maxFigures || svgBytes >= maxPageSVGBytes {
				data.Blocks = append(data.Blocks, block{Kind: "warning", Text: fmt.Sprintf("figure %d not shown: the page is full\n", ev.Figure.Number)})
				continue
			}
			svg, err := ev.Figure.SVGContext(rctx, goctave.SVGTheme(theme),
				goctave.SVGIDPrefix(fmt.Sprintf("e%d-f%d", i, ev.Figure.Number)),
				goctave.SVGMaxBytes(min(s.svgLimit(), int64(maxPageSVGBytes-svgBytes))))
			if err != nil {
				data.Blocks = append(data.Blocks, block{Kind: "warning", Text: fmt.Sprintf("figure %d could not be rendered: %v\n", ev.Figure.Number, err)})
				continue
			}
			svgBytes += len(svg)
			data.Figures++
			data.Blocks = append(data.Blocks, block{Kind: "figure", Number: ev.Figure.Number, SVG: template.HTML(svg)})
		}
	}
	data.Duration = res.Duration.Round(10 * time.Microsecond).String()
	s.render(w, data, errLine)
}

// svgLimit is the size cap of one rendered figure.
func (s *server) svgLimit() int64 {
	if n := s.limits.MaxSVGBytes; n > 0 {
		return n
	}
	return 2 << 20
}

func (s *server) render(w http.ResponseWriter, data *pageData, errLine int) {
	data.CSS = template.CSS(goctave.HighlightCSS)
	data.Version = goctave.Version
	data.Lines = highlightLines(data.Source, errLine)
	var nonce [16]byte
	rand.Read(nonce[:])
	data.Nonce = hex.EncodeToString(nonce[:])
	// Nothing is loaded from elsewhere; the only script is the inline one
	// with the nonce. Inline styles are needed for the SVG figures.
	w.Header().Set("Content-Security-Policy",
		"default-src 'none'; style-src 'unsafe-inline'; img-src data:; script-src 'nonce-"+data.Nonce+
			"'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := s.tmpl.Execute(w, data); err != nil {
		log.Printf("template: %v", err)
	}
}

// knownFunctions is the function table used for highlighting; it is the
// same for every interpreter, so it is computed once.
var knownFunctions = goctave.New().Functions()

// highlightLines renders the source as one HTML fragment per line, so the
// page can number the lines and mark the one with the error. It uses
// goctave.Tokens rather than goctave.HighlightHTML because a token (a block
// comment, say) can span several lines.
func highlightLines(src string, errLine int) []sourceLine {
	if src == "" {
		return nil
	}
	src = strings.TrimRight(src, "\n")
	var lines []sourceLine
	var cur strings.Builder
	flush := func() {
		n := len(lines) + 1
		lines = append(lines, sourceLine{N: n, HTML: template.HTML(cur.String()), Err: n == errLine})
		cur.Reset()
	}
	for _, tok := range goctave.Tokens(src, goctave.HighlightFunctions(knownFunctions...)) {
		parts := strings.Split(tok.Text, "\n")
		for i, part := range parts {
			if i > 0 {
				flush()
			}
			if part == "" {
				continue
			}
			esc := template.HTMLEscapeString(part)
			if tok.Class == "whitespace" {
				cur.WriteString(esc)
			} else {
				cur.WriteString(`<span class="oct-` + tok.Class + `">` + esc + `</span>`)
			}
		}
	}
	flush()
	return lines
}
