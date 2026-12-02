package goctave

import (
	"context"
	"testing"
	"time"
)

// FuzzRunBlock runs arbitrary source under tight limits: whatever the
// script does, RunBlock must return (no panic, no hang, no host-side
// error other than a figure that is too large) and leave the interpreter
// usable. Run it with: go test -run '^$' -fuzz FuzzRunBlock -fuzztime 1m .
func FuzzRunBlock(f *testing.F) {
	for _, seed := range []string{
		"x = 1",
		"x = zeros(1e5);",
		"s = 'a'; while true, s = [s s]; end",
		"x = 1; for i = 1:60, x = {x, x}; end; x",
		"c = {1, 'two'; [1 2 3], {4}}\ns.a = c\n",
		"plot(1:10); title(repmat('a', 1, 5000)); figure; bar(rand(3))",
		"function f(n), f(n + 1); end\nf(1)",
		"m = containers.Map(); m('k') = 1:3\n",
		"try, error('a:b', 'c'); catch e, disp(e.message); end",
		"x = (1 + ;",
		"printf('%d\\n', 1:1e6)",
		"eval('eval(''x = 1'')')",
		"a = 1:1e9; b = a';",
		"z = [1+2i, NaN; Inf, -0]\nint8(200)\ntrue",
	} {
		f.Add(seed)
	}
	limits := Limits{
		Timeout: 300 * time.Millisecond, MaxSteps: 200_000, MaxCallDepth: 64, MaxOutputBytes: 64 << 10,
		MaxBytes: 8 << 20, MaxFigures: 4, MaxPlotPoints: 20_000, MaxSVGBytes: 1 << 20,
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 4096 {
			t.Skip()
		}
		in := New(WithLimits(limits))
		var br *BlockResult
		var err error
		done := make(chan struct{})
		go func() {
			defer close(done)
			br, err = in.RunBlock(context.Background(), src, BlockOptions{Name: "fuzz", FirstLine: 3, Markdown: true})
		}()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			// A hang does not crash the fuzzer by itself; make it a failure
			// that records the input.
			t.Fatalf("RunBlock still running after 15 s under a 0.3 s timeout\nsource:\n%s", src)
		}
		if br == nil || br.Result == nil {
			t.Fatal("nil result")
		}
		if err != nil && br.Err == nil && len(br.Result.Figures) == 0 {
			t.Fatalf("host-side error without a figure: %v", err)
		}
		if br.Err != nil && br.Err.Kind == InternalError {
			t.Fatalf("internal error: %v\nsource:\n%s", br.Err, src)
		}
		if br.Duration > 20*time.Second {
			t.Fatalf("block took %v under a 0.3 s timeout", br.Duration)
		}
		for _, v := range br.Result.Values {
			ToGo(v.Value)
		}
		if res, err := in.Eval(context.Background(), "fuzz_ok__ = 1;"); err != nil && res.Err.Kind != LimitError {
			t.Fatalf("interpreter unusable after the block: %v", err)
		}
	})
}
