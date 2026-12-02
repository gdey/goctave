package conformance

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdey/goctave/builtin"
	"github.com/gdey/goctave/interp"
)

// fuzzLimits are the tight limits FuzzEval runs every input under: a
// hostile mutant must end with an ordinary error long before it can
// exhaust the machine.
var fuzzLimits = interp.Limits{
	MaxSteps:       200_000,
	MaxBytes:       32 << 20,
	MaxOutputBytes: 64 << 10,
	MaxCallDepth:   64,
	MaxFigures:     8,
	MaxPlotPoints:  20_000,
}

const (
	fuzzTimeout = 2 * time.Second
	// fuzzGrace is how much later than the timeout an evaluation may
	// return before it counts as "ignores cancellation".
	fuzzGrace = 4 * time.Second
)

// evalFuzz runs src under fuzzLimits and reports a violated property as a
// non-empty string.
func evalFuzz(src string) string {
	in := interp.New()
	builtin.RegisterAll(in)
	in.SetStdout(io.Discard)
	in.SetLimits(fuzzLimits)
	ctx, cancel := context.WithTimeout(context.Background(), fuzzTimeout)
	defer cancel()
	start := time.Now()
	err := in.EvalString(ctx, "fuzz.m", src)
	elapsed := time.Since(start)
	if err != nil && errors.Is(err, interp.ErrInternal) {
		return "internal error (recovered panic): " + err.Error()
	}
	if elapsed > fuzzTimeout+fuzzGrace {
		return "returned " + elapsed.String() + " after the start, timeout is " + fuzzTimeout.String()
	}
	return ""
}

// FuzzEval feeds mutations of the conformance scripts to the evaluator.
// Properties: no panic (a recovered one surfaces as an internal error and
// fails too), no crash of the process, and the evaluation returns within
// the timeout whatever the script does.
//
//	go test ./internal/conformance -run '^$' -fuzz FuzzEval -fuzztime 2m
func FuzzEval(f *testing.F) {
	n := 0
	_ = filepath.WalkDir(corpusDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".m") {
			return nil
		}
		src, rerr := os.ReadFile(path)
		// Small seeds mutate into more interesting programs per second.
		if rerr == nil && len(src) <= 1500 {
			f.Add(string(src))
			n++
		}
		return nil
	})
	for _, s := range hostileSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			t.Skip()
		}
		if msg := evalFuzz(src); msg != "" {
			t.Fatalf("%s\nsource:\n%s", msg, src)
		}
	})
}

// hostileSeeds are the reviewer's reproducers and their relatives: each
// must end cleanly under fuzzLimits.
var hostileSeeds = []string{
	"x = zeros(1e5);",
	"x = ones(1e5,1) * ones(1,1e5);",
	"x = []; x(1e12) = 1;",
	"c = cell(1e5);",
	"s = 'a'; while true, s = [s s]; end",
	"x = eye(1e6);",
	"x = zeros(0, 2^40); y = sum(x, 1);",
	"x = zeros(3037000500,3037000500,0); y = sum(x,3);",
	"p(1e31).name = 1",
	"x = ones(2^30,0)*ones(0,2^30);",
	"s = ['1' repmat('+1', 1, 3e6)]; x = eval(s);",
	"s = 'eval(s)'; eval(s)",
	"x = regexp('a', [repmat('(',1,5e6) 'a' repmat(')',1,5e6)], 'match');",
	"c = 1; for i = 1:3e6, c = {c}; end; x = isequal(c, c);",
	"x = 1; for i = 1:60, x = {x, x}; end; x",
	"x = 1; for i = 1:60, x = {x, x}; end; y = isequal(x, x)",
	"x = 'a'; for i = 1:60, x = {x, x}; end; w = upper(x);",
	"x = 1; for i = 1:60, x = {x, x}; end; s = evalc('x');",
	"x = 1; for i = 1:60, s.a = x; s.b = x; x = s; end; x",
	"x = 1:3e7; x",
	"c = 1; for i = 1:20000, c = {c}; end; c",
	"mat2str(rand(3), 1e9)",
	"dec2base(2^52, 2, 1e9)",
	"x = rand(3000); y = x*x;",
	"x = sort(rand(1,5e7));",
	"x = primes(2^31);",
	"x = zeros(2^40,0); y = sort(x,2);",
	"s.a = 1; x = s" + strings.Repeat(".a", 4000) + ";",
	"while true, figure; end",
	"plot(1:3); text(1, 1, repmat('a', 1, 4e5));",
	"pie(ones(1, 1e6));",
	"x = arrayfun(@(i) sum(arrayfun(@(j) j, 1:1e3)), 1:1e3);",
	"m = containers.Map(); m('a') = m; isequal(m, m), m",
	"f = @() f; g = @(h) h(h); g(g)",
	"x = sprintf('%*d', 1e9, 1); y = sprintf('%.*f', 1e9, pi);",
	"x = repmat('a', 1e5, 1e5); y = blanks(1e12); z = num2str(pi, 1e9);",
	"a = {}; a{1e9} = 1; b = struct('x', cell(1e5, 1e5));",
	"x = 1; x(2,:,1e6,1e6) = 3;",
	"x = linspace(0,1,1e10); y = 1:1e12; z = magic(1e5);",
	"x = nchoosek(1:40,20); y = kron(ones(1000),ones(1000));",
	"function r = f(n), r = f(n+1); end\nf(1)",
	"x = int8(1:10); x(1e10) = 1; y = true; y(1e10) = false;",
	"x = cellfun(@(v) zeros(1e4), num2cell(1:1e4), 'UniformOutput', false);",
	"s = repmat('ab', 1, 1e5); c = strsplit(s, 'a'); d = regexprep(s, '(a)(b)', '$2$1$2$1');",
	"x = cumsum(ones(1, 1e7)); y = x(end:-1:1); z = [x; y; x; y];",
	"x = num2cell(zeros(2e3)); y = [x; x; x; x];",
}

// TestFuzzSeeds runs the hostile seeds once in every ordinary test run.
func TestFuzzSeeds(t *testing.T) {
	for _, src := range hostileSeeds {
		name := src
		if len(name) > 60 {
			name = name[:60]
		}
		t.Run(name, func(t *testing.T) {
			if msg := evalFuzz(src); msg != "" {
				t.Errorf("%s", msg)
			}
		})
	}
}
