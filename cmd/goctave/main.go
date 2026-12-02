// Command goctave runs GNU Octave scripts with the pure-Go goctave
// interpreter.
//
//	goctave [flags] file.m...        run scripts
//	goctave [flags] -e 'code'        run code given on the command line
//	goctave [flags]                  interactive read-eval-print loop
//	goctave highlight [--html|--ansi|--css] [file.m]
//	goctave check file.m...          report syntax errors (exit status 1 if any)
//
// Flags:
//
//	--path dir       add a directory of .m files to the function load path
//	                 (repeatable; the environment variable GOCTAVE_PATH adds
//	                 a list of directories too)
//	--rpath dir      like --path, including all subdirectories
//	--allow-path dir let scripts addpath / source / run inside dir (repeatable;
//	                 the working directory and the directories of the scripts
//	                 are always allowed)
//	--svg-dir dir    write every figure as dir/NAME-figN.svg
//	--png-dir dir    write every figure as dir/NAME-figN.png
//	--dark           use the dark theme for written figures
//	--markdown       print the output as Markdown: displayed matrices, cells
//	                 and structs as tables, figures as image links
//	--timeout d      stop each script after the duration d (e.g. 10s)
//	--max-steps n    stop each script after n executed statements
//	--max-memory n   memory budget for values, e.g. 512M or 2G (default 1G,
//	                 0: unlimited)
//	--max-figures n  maximum number of open figures (default 64, 0: unlimited)
//	--seed n         seed of the random number generator (default: random)
//	--version        print the version
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gdey/goctave"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(s string) error { *m = append(*m, s); return nil }

const usageText = `usage: goctave [flags] [file.m...]
       goctave [flags] -e 'code'
       goctave highlight [--html|--ansi|--css] [file.m]
       goctave check file.m...

With no file and no -e, goctave starts an interactive session.

flags:
`

// run is the whole program: it returns the process exit status.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "highlight":
			return runHighlight(args[1:], stdin, stdout, stderr)
		case "check":
			return runCheck(args[1:], stdin, stdout, stderr)
		}
	}
	fl := flag.NewFlagSet("goctave", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var paths, rpaths, code multiFlag
	fl.Var(&paths, "path", "add `dir` to the function load path (repeatable)")
	fl.Var(&rpaths, "rpath", "add `dir` and all its subdirectories to the load path (repeatable)")
	fl.Var(&code, "e", "evaluate `code` (repeatable)")
	var allow multiFlag
	fl.Var(&allow, "allow-path", "let scripts addpath/source/run inside `dir` (repeatable)")
	svgDir := fl.String("svg-dir", "", "write figures as SVG files into `dir`")
	pngDir := fl.String("png-dir", "", "write figures as PNG files into `dir`")
	dark := fl.Bool("dark", false, "use the dark theme for written figures")
	markdown := fl.Bool("markdown", false, "print the output as Markdown (tables for displayed values, image links for figures)")
	timeout := fl.Duration("timeout", 0, "stop each script after this `duration` (0: no limit)")
	maxSteps := fl.Int64("max-steps", 0, "stop each script after `n` executed statements (0: no limit)")
	maxMemory := sizeFlag(1 << 30)
	fl.Var(&maxMemory, "max-memory", "memory budget for values in `bytes`, with optional K, M or G suffix (0: no limit)")
	maxFigures := fl.Int("max-figures", 64, "maximum number of open figures (0: no limit)")
	seed := fl.Int64("seed", 0, "seed of the random number generator (0: a different one each run)")
	version := fl.Bool("version", false, "print the version and exit")
	fl.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fl.PrintDefaults()
	}
	// Flags may appear before, between or after the script names
	// (goctave a.m --svg-dir out), so keep parsing past each positional.
	var files []string
	for rest := args; ; {
		if err := fl.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		rest = fl.Args()
		if len(rest) == 0 {
			break
		}
		files = append(files, rest[0])
		rest = rest[1:]
	}
	if *version {
		fmt.Fprintf(stdout, "goctave %s\n", goctave.Version)
		return 0
	}

	envPaths := filepath.SplitList(os.Getenv("GOCTAVE_PATH"))
	app := &app{stdout: stdout, stderr: stderr, svgDir: *svgDir, pngDir: *pngDir, dark: *dark, markdown: *markdown}
	// The command runs the user's own scripts: no time, step or output
	// limit unless asked for, but a memory budget so that a mistake ends
	// with an Octave error instead of the process being killed.
	limits := goctave.SafeLimits()
	limits.Timeout, limits.MaxSteps, limits.MaxOutputBytes = *timeout, *maxSteps, 0
	limits.MaxBytes, limits.MaxFigures = int64(maxMemory), *maxFigures
	// Scripts may addpath / source / run in the working directory, next to
	// the scripts and where --allow-path says.
	roots := append([]string{"."}, allow...)
	for _, f := range files {
		roots = append(roots, filepath.Dir(f))
	}
	opts := []goctave.Option{
		goctave.WithLoadPath(append(append([]string{}, paths...), envPaths...)...),
		goctave.WithLoadPathRecursive(rpaths...),
		goctave.WithScriptPathAccess(roots...),
		goctave.WithLimits(limits),
	}
	if *seed != 0 {
		opts = append(opts, goctave.WithSeed(*seed))
	} else {
		opts = append(opts, goctave.WithRandomSeed())
	}
	if !*markdown {
		// Stream; nothing needs the captured copy.
		opts = append(opts, goctave.WithStdout(stdout), goctave.WithStderr(stderr), goctave.WithCapture(false))
	}
	app.in = goctave.New(opts...)
	if err := app.in.PathError(); err != nil {
		fmt.Fprintf(stderr, "goctave: warning: load path: %v\n", err)
	}
	for _, dir := range []string{*svgDir, *pngDir} {
		if dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				fmt.Fprintf(stderr, "goctave: %v\n", err)
				return 2
			}
		}
	}
	if *markdown {
		return app.runMarkdown(files, code)
	}

	switch {
	case len(code) > 0:
		if len(files) > 0 {
			fmt.Fprintln(stderr, "goctave: -e cannot be combined with script files")
			return 2
		}
		res, _ := app.in.EvalNamed(context.Background(), "", strings.Join(code, "\n"))
		status := app.report(res, "eval", "")
		app.figureSummary()
		return status
	case len(files) > 0:
		for _, file := range files {
			src, err := os.ReadFile(file)
			if err != nil {
				fmt.Fprintf(stderr, "goctave: %v\n", err)
				return 2
			}
			res, _ := app.in.EvalNamed(context.Background(), file, string(src))
			base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
			if status := app.report(res, base, file); status != 0 || res.Quit {
				app.figureSummary()
				return status
			}
		}
		app.figureSummary()
		return 0
	}
	return app.repl(stdin)
}

// sizeFlag is a byte count with an optional K, M or G suffix.
type sizeFlag int64

func (s *sizeFlag) String() string { return strconv.FormatInt(int64(*s), 10) }

func (s *sizeFlag) Set(v string) error {
	v = strings.ToUpper(strings.TrimSpace(v))
	v = strings.TrimSuffix(strings.TrimSuffix(v, "B"), "I")
	shift := 0
	switch {
	case strings.HasSuffix(v, "K"):
		shift = 10
	case strings.HasSuffix(v, "M"):
		shift = 20
	case strings.HasSuffix(v, "G"):
		shift = 30
	}
	if shift > 0 {
		v = v[:len(v)-1]
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 || n > math.MaxInt64>>shift {
		return errors.New("want a byte count such as 268435456, 512M or 2G")
	}
	*s = sizeFlag(n << shift)
	return nil
}

type app struct {
	in             *goctave.Interpreter
	stdout, stderr io.Writer
	svgDir, pngDir string
	dark           bool
	markdown       bool
	unsaved        int // figures produced without --svg-dir / --png-dir
}

func (a *app) theme() goctave.Theme {
	if a.dark {
		return goctave.ThemeDark
	}
	return goctave.ThemeLight
}

// runMarkdown runs the scripts (or the -e code) as notebook blocks and
// prints their output as Markdown.
func (a *app) runMarkdown(files []string, code multiFlag) int {
	type unit struct{ name, src string }
	var units []unit
	switch {
	case len(code) > 0 && len(files) > 0:
		fmt.Fprintln(a.stderr, "goctave: -e cannot be combined with script files")
		return 2
	case len(code) > 0:
		units = append(units, unit{"eval", strings.Join(code, "\n")})
	case len(files) == 0:
		fmt.Fprintln(a.stderr, "goctave: --markdown needs a script file or -e")
		return 2
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(a.stderr, "goctave: %v\n", err)
			return 2
		}
		units = append(units, unit{strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)), string(src)})
	}
	for _, u := range units {
		opts := goctave.BlockOptions{Name: u.name, Markdown: true, Theme: a.theme(), FigureDir: a.svgDir}
		if a.pngDir != "" {
			opts.FigureFormat, opts.FigureDir = goctave.FigurePNG, a.pngDir
		}
		br, err := a.in.RunBlock(context.Background(), u.src, opts)
		fmt.Fprint(a.stdout, br.Markdown)
		for _, fig := range br.Figures {
			if fig.Path != "" {
				fmt.Fprintf(a.stdout, "\n![%s](%s)\n", fig.Alt, filepath.ToSlash(fig.Path))
			} else {
				a.unsaved++
			}
		}
		if err != nil {
			fmt.Fprintf(a.stderr, "goctave: %v\n", err)
		}
		if br.Result.Quit {
			a.figureSummary()
			return br.Result.ExitStatus
		}
		if br.Err != nil || err != nil {
			a.figureSummary()
			return 1
		}
	}
	a.figureSummary()
	return 0
}

// report prints the error of a result and saves its figures; it returns
// the exit status the result implies.
func (a *app) report(res *goctave.Result, figBase, file string) int {
	a.saveFigures(res, figBase)
	if res.Quit {
		return res.ExitStatus
	}
	if res.Err == nil {
		return 0
	}
	printError(a.stderr, res, file)
	return 1
}

// printError writes an error the way Octave does, followed by the
// position of the failing top-level statement when a script file is run.
func printError(w io.Writer, res *goctave.Result, file string) {
	e := res.Err
	if e.Kind == goctave.ParseError {
		for _, d := range res.Diagnostics {
			fmt.Fprintf(w, "parse error: %s\n", d)
		}
		return
	}
	fmt.Fprintln(w, e.Error())
	var called []goctave.Frame
	for _, fr := range e.Stack {
		if fr.Name != "" {
			called = append(called, fr)
		}
	}
	if len(called) > 0 {
		fmt.Fprintln(w, "error: called from")
		for _, fr := range called {
			fmt.Fprintf(w, "    %s at line %d column %d\n", fr.Name, fr.Line, fr.Column)
		}
	}
	if file != "" && e.Line > 0 && e.IsScriptError() {
		fmt.Fprintf(w, "error: near line %d, column %d of %s\n", e.Line, e.Column, file)
	}
}

func (a *app) saveFigures(res *goctave.Result, base string) {
	if len(res.Figures) == 0 {
		return
	}
	if a.svgDir == "" && a.pngDir == "" {
		a.unsaved += len(res.Figures)
		return
	}
	save := func(fig *goctave.Figure, dir string, format goctave.FigureFormat) {
		if dir == "" {
			return
		}
		name := filepath.Join(dir, fmt.Sprintf("%s-fig%d.%s", base, fig.Number, format))
		data, _, err := fig.Encode(context.Background(), format, a.theme())
		if err == nil {
			err = os.WriteFile(name, data, 0o644)
		}
		if err != nil {
			fmt.Fprintf(a.stderr, "goctave: figure %d: %v\n", fig.Number, err)
			return
		}
		fmt.Fprintf(a.stderr, "goctave: wrote %s\n", name)
	}
	for _, fig := range res.Figures {
		save(fig, a.svgDir, goctave.FigureSVG)
		save(fig, a.pngDir, goctave.FigurePNG)
	}
}

func (a *app) figureSummary() {
	if a.unsaved == 0 {
		return
	}
	plural := "s"
	if a.unsaved == 1 {
		plural = ""
	}
	fmt.Fprintf(a.stderr, "goctave: %d figure%s produced; use --svg-dir DIR or --png-dir DIR to save them\n", a.unsaved, plural)
	a.unsaved = 0
}

// repl reads statements line by line. A statement that is incomplete at
// the end of a line (an open block or bracket) is continued on the next
// line.
func (a *app) repl(stdin io.Reader) int {
	prompts := true
	if f, ok := stdin.(*os.File); ok {
		if st, err := f.Stat(); err == nil && st.Mode()&os.ModeCharDevice == 0 {
			prompts = false // piped input: behave like a script
		}
	}
	if prompts {
		fmt.Fprintf(a.stdout, "goctave %s - type exit or press Ctrl-D to leave\n", goctave.Version)
	}
	sc := bufio.NewScanner(stdin)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	var pending strings.Builder
	prompt := func() {
		if !prompts {
			return
		}
		if pending.Len() > 0 {
			fmt.Fprint(a.stdout, ".. ")
		} else {
			fmt.Fprint(a.stdout, ">> ")
		}
	}
	eval := func() (quit bool, status int) {
		src := pending.String()
		pending.Reset()
		if strings.TrimSpace(src) == "" {
			return false, 0
		}
		res, _ := a.in.EvalNamed(context.Background(), "", src)
		a.saveFigures(res, "repl")
		if a.svgDir == "" && a.pngDir == "" {
			a.figureSummary()
		}
		if res.Quit {
			return true, res.ExitStatus
		}
		if res.Err != nil {
			printError(a.stderr, res, "")
		}
		return false, 0
	}
	prompt()
	for sc.Scan() {
		pending.WriteString(sc.Text())
		pending.WriteByte('\n')
		if !goctave.IsIncomplete(pending.String()) {
			if quit, status := eval(); quit {
				return status
			}
		}
		prompt()
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(a.stderr, "goctave: %v\n", err)
		return 2
	}
	// End of input with an unfinished statement: report it.
	if quit, status := eval(); quit {
		return status
	}
	if prompts {
		fmt.Fprintln(a.stdout)
	}
	return 0
}

func readInput(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" || name == "" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(name)
}

func runHighlight(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("goctave highlight", flag.ContinueOnError)
	fl.SetOutput(stderr)
	html := fl.Bool("html", false, "write HTML (<pre class=\"oct-code\">...)")
	ansi := fl.Bool("ansi", false, "write text with ANSI colours (default)")
	css := fl.Bool("css", false, "write the style sheet for the HTML output")
	fl.Usage = func() {
		fmt.Fprintln(stderr, "usage: goctave highlight [--html|--ansi|--css] [file.m]   (no file or -: standard input)")
		fl.PrintDefaults()
	}
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *css {
		fmt.Fprint(stdout, goctave.HighlightCSS)
		return 0
	}
	if fl.NArg() > 1 || (*html && *ansi) {
		fl.Usage()
		return 2
	}
	src, err := readInput(fl.Arg(0), stdin)
	if err != nil {
		fmt.Fprintf(stderr, "goctave: %v\n", err)
		return 2
	}
	in := goctave.New()
	if *html {
		fmt.Fprintln(stdout, in.HighlightHTML(string(src)))
	} else {
		fmt.Fprint(stdout, goctave.HighlightANSI(string(src), goctave.HighlightFunctions(in.Functions()...)))
	}
	return 0
}

func runCheck(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("goctave check", flag.ContinueOnError)
	fl.SetOutput(stderr)
	fl.Usage = func() {
		fmt.Fprintln(stderr, "usage: goctave check file.m...   (-: standard input)")
	}
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() == 0 {
		fl.Usage()
		return 2
	}
	status := 0
	for _, file := range fl.Args() {
		src, err := readInput(file, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "goctave: %v\n", err)
			return 2
		}
		for _, d := range goctave.Check(string(src)) {
			d.File = file
			fmt.Fprintln(stdout, d)
			status = 1
		}
	}
	return status
}
