// Command notebook is a tiny Markdown-notebook runner built on
// goctave.RunBlock: it executes the ```octave code blocks of a Markdown
// file in order, in one interpreter (the workspace persists from block to
// block), and writes the file back with each block's output stored under
// it and its figures saved next to the document.
//
//	go run ./examples/notebook [-o out.md] [-png] notes.md
//
// For a block
//
//	```octave {#fit timeout=5s}
//	x = 1:5
//	```
//
// the runner stores (replacing what an earlier run left there):
//
//	```output {for=fit}
//	x =
//	...
//	```
//
// With out=markdown in the braces the output is stored as Markdown
// (displayed matrices become tables) between <!-- goctave:output for=fit -->
// and <!-- /goctave:output --> comments. Figures are written to
// <file>.md.assets/<id>-fig<N>.svg and linked between
// <!-- goctave:figures for=fit --> comments. Blocks without an id are
// named block-1, block-2, ...
//
// Running the same document twice gives byte-identical files: the output
// contains no times, random numbers come from a fixed seed, and the figure
// files are deterministic. That keeps version-control diffs clean.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gdey/goctave"
)

func main() {
	out := flag.String("o", "", "output file (default: rewrite the input file)")
	png := flag.Bool("png", false, "save figures as PNG instead of SVG")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: notebook [-o out.md] [-png] file.md")
		os.Exit(2)
	}
	in := flag.Arg(0)
	if *out == "" {
		*out = in
	}
	src, err := os.ReadFile(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "notebook:", err)
		os.Exit(2)
	}
	format := goctave.FigureSVG
	if *png {
		format = goctave.FigurePNG
	}
	// Assets live in "<file>.md.assets" next to the written document and
	// are linked relative to it.
	assets := filepath.Base(*out) + ".assets"
	doc, failed, err := process(string(src), assets, format, dirWriter(filepath.Dir(*out)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "notebook:", err)
		os.Exit(2)
	}
	if err := os.WriteFile(*out, []byte(doc), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "notebook:", err)
		os.Exit(2)
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "notebook: %d block(s) failed\n", failed)
		os.Exit(1)
	}
}

// dirWriter stores figure files below a base directory.
type dirWriter string

func (d dirWriter) WriteFile(name string, data []byte) error {
	return goctave.OSFileWriter{}.WriteFile(filepath.Join(string(d), filepath.FromSlash(name)), data)
}

var (
	openRe  = regexp.MustCompile("^(`{3,})octave\\b\\s*(?:\\{([^}]*)\\})?\\s*$")
	idRe    = regexp.MustCompile(`#([A-Za-z0-9_-]+)`)
	attrRe  = regexp.MustCompile(`\b(timeout|out)=(\S+)`)
	oldOut  = regexp.MustCompile("^`{3,}output\\b.*\\bfor=")
	oldMark = regexp.MustCompile(`^<!-- goctave:(output|figures) for=\S+ -->$`)
)

// process runs the octave blocks of the document and returns the document
// with fresh output. assets is the assets directory as written in links
// and passed (slash-separated) to w.
func process(doc, assets string, format goctave.FigureFormat, w goctave.FileWriter) (string, int, error) {
	// One interpreter per document: SafeLimits and the fixed random seed
	// are the defaults, which is what a notebook wants.
	in := goctave.New()
	lines := strings.Split(doc, "\n")
	var out []string
	failed, nblock := 0, 0
	for i := 0; i < len(lines); i++ {
		m := openRe.FindStringSubmatch(lines[i])
		if m == nil {
			out = append(out, lines[i])
			continue
		}
		// Copy the block and collect its source.
		first := i + 2 // 1-based line of the first source line
		j := i + 1
		for j < len(lines) && strings.TrimRight(lines[j], " ") != m[1] {
			j++
		}
		if j == len(lines) {
			return "", 0, fmt.Errorf("line %d: code block is not closed", i+1)
		}
		out = append(out, lines[i:j+1]...)
		src := strings.Join(lines[i+1:j], "\n")
		i = skipGenerated(lines, j)

		nblock++
		opts := goctave.BlockOptions{
			Name: "block-" + strconv.Itoa(nblock), FirstLine: first,
			FigureFormat: format, FigureDir: assets, Writer: w,
		}
		if id := idRe.FindStringSubmatch(m[2]); id != nil {
			opts.Name = id[1]
		}
		for _, a := range attrRe.FindAllStringSubmatch(m[2], -1) {
			switch a[1] {
			case "timeout":
				d, err := time.ParseDuration(a[2])
				if err != nil {
					return "", 0, fmt.Errorf("line %d: %v", i+1, err)
				}
				opts.Timeout = d
			case "out":
				opts.Markdown = a[2] == "markdown"
			}
		}
		br, err := in.RunBlock(context.Background(), src, opts)
		if err != nil {
			return "", 0, fmt.Errorf("block %s: %w", opts.Name, err)
		}
		if br.Err != nil {
			failed++
		}
		switch {
		case opts.Markdown && br.Markdown != "":
			out = append(out, "", "<!-- goctave:output for="+opts.Name+" -->", strings.TrimRight(br.Markdown, "\n"), "<!-- /goctave:output -->")
		case !opts.Markdown && br.Text != "":
			fence := "```"
			for strings.Contains(br.Text, fence) {
				fence += "`"
			}
			out = append(out, "", fence+"output {for="+opts.Name+"}", strings.TrimRight(br.Text, "\n"), fence)
		}
		if len(br.Figures) > 0 {
			out = append(out, "", "<!-- goctave:figures for="+opts.Name+" -->")
			for _, fig := range br.Figures {
				out = append(out, fmt.Sprintf("![%s](%s)", fig.Alt, path.Join(assets, path.Base(filepath.ToSlash(fig.Path)))))
			}
			out = append(out, "<!-- /goctave:figures -->")
		}
	}
	return strings.Join(out, "\n"), failed, nil
}

// skipGenerated returns the index of the last line of the generated
// regions (output fences and marked sections of an earlier run) that
// follow the block ending at line j.
func skipGenerated(lines []string, j int) int {
	for {
		k := j + 1
		for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
			k++
		}
		if k == len(lines) {
			return j
		}
		var closes func(string) bool
		switch {
		case oldOut.MatchString(lines[k]):
			fence := lines[k][:len(lines[k])-len(strings.TrimLeft(lines[k], "`"))]
			closes = func(s string) bool { return strings.TrimRight(s, " ") == fence }
		case oldMark.MatchString(lines[k]):
			end := "<!-- /goctave:" + oldMark.FindStringSubmatch(lines[k])[1] + " -->"
			closes = func(s string) bool { return s == end }
		default:
			return j
		}
		k++
		for k < len(lines) && !closes(lines[k]) {
			k++
		}
		if k == len(lines) {
			return j // unterminated: leave it alone
		}
		j = k
	}
}
