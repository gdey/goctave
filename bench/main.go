// Command bench times goctave on a fixed set of Octave scripts, so that
// native and WebAssembly performance can be compared as goctave changes.
// See README.md; run.sh builds it both ways and prints the ratios.
//
//	bench [-list] [-n repeats] [script...]
//
// Each script runs in a fresh interpreter through RunBlock with PNG
// figures, as a notebook host would. One line is printed per script:
//
//	<name> <milliseconds> <status>
//
// The "timeout" script checks that a busy loop stops at a 2 s block
// timeout and keeps the workspace; it reports FAIL otherwise. Under wasm
// this needs a host that provides a real monotonic clock.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/gdey/goctave"
)

var scripts = map[string]string{
	"small":   "a = 1; b = 'x'; T = [1 2; 3 4; 5 6; 7 8]",
	"loop20k": "s = 0; for i = 1:20000, s = s + mod(i, 7); end; s",
	"loop2m":  "s = 0; for i = 1:2000000, s = s + mod(i, 7); end; s",
	"funcs":   "1;\nfunction r = fib(n)\n  if n < 2, r = n; else r = fib(n-1) + fib(n-2); end\nend\nfib(22)",
	"matrix":  "A = rand(400); B = rand(400); C = A*B; x = A \\ B(:,1); d = det(A); n = norm(A); size(C)",
	"rand":    "A = rand(400); b = rand(400, 1); size(A)",
	"solve":   "A = rand(400); b = rand(400, 1); x = A \\ b; size(x)",
	"linalg":  "A = rand(300); s = svd(A); e = eig(A); [Q, R] = qr(A); size(s)",
	"plot":    "x = linspace(0, 10, 2000); plot(x, sin(x)); title('sine'); xlabel('x'); figure; plot(x, cos(x), 'r--');",
	"timeout": "", // special, see runTimeout
}

func main() {
	list := flag.Bool("list", false, "list the scripts and exit")
	n := flag.Int("n", 1, "run each script `n` times and report the fastest")
	flag.Parse()
	names := flag.Args()
	if len(names) == 0 {
		for name := range scripts {
			names = append(names, name)
		}
		sort.Strings(names)
	}
	if *list {
		for _, name := range names {
			fmt.Println(name)
		}
		return
	}
	failed := false
	for _, name := range names {
		src, ok := scripts[name]
		if !ok {
			fmt.Fprintf(os.Stderr, "bench: unknown script %q\n", name)
			os.Exit(2)
		}
		best, status := time.Duration(-1), ""
		for range max(*n, 1) {
			var d time.Duration
			if name == "timeout" {
				d, status = runTimeout()
			} else {
				d, status = run(src)
			}
			if best < 0 || d < best {
				best = d
			}
		}
		if status != "ok" {
			failed = true
		}
		fmt.Printf("%-8s %10.1f %s\n", name, float64(best.Microseconds())/1000, status)
	}
	if failed {
		os.Exit(1)
	}
}

func run(src string) (time.Duration, string) {
	in := goctave.New()
	t := time.Now()
	br, err := in.RunBlock(context.Background(), src, goctave.BlockOptions{Name: "bench", Markdown: true, FigureFormat: goctave.FigurePNG})
	d := time.Since(t)
	switch {
	case err != nil:
		return d, "FAIL host error: " + err.Error()
	case br.Err != nil:
		return d, "FAIL " + br.Err.Message
	}
	return d, "ok"
}

// runTimeout checks that a busy loop stops at the block timeout and that
// the workspace survives it.
func runTimeout() (time.Duration, string) {
	in := goctave.New()
	if _, err := in.RunBlock(context.Background(), "keep = 7;", goctave.BlockOptions{Name: "a"}); err != nil {
		return 0, "FAIL " + err.Error()
	}
	t := time.Now()
	br, err := in.RunBlock(context.Background(), "while true, end", goctave.BlockOptions{Name: "b", Timeout: 2 * time.Second})
	d := time.Since(t)
	if err != nil || br.Err == nil {
		return d, fmt.Sprintf("FAIL no timeout error (err=%v)", err)
	}
	if d > 5*time.Second {
		return d, "FAIL stopped late"
	}
	if v, ok := in.Get("keep"); !ok || goctave.ToGo(v) != 7.0 {
		return d, "FAIL workspace lost"
	}
	return d, "ok"
}
