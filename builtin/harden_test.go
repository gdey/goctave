package builtin_test

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gdey/goctave/interp"
)

// runLimited evaluates src with the given limits and timeout and returns
// the error and the elapsed time.
func runLimited(t *testing.T, src string, lim interp.Limits, timeout time.Duration) (error, time.Duration) {
	t.Helper()
	in, _ := newInterp()
	in.SetLimits(lim)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	start := time.Now()
	err := in.EvalString(ctx, "test", src)
	return err, time.Since(start)
}

const oomText = "out of memory or dimension too large for Octave's index type"

// TestAllocationChecks turns the reviewer's P0-1 / P1-6 reproducers into
// regression tests: every script must fail with Octave's out-of-memory
// error, quickly, and never reach the Go allocator (a miss would be a
// makeslice panic or a fatal out-of-memory condition).
func TestAllocationChecks(t *testing.T) {
	lim := interp.Limits{MaxBytes: 64 << 20}
	scripts := []string{
		"x = zeros(1e5);",
		"x = ones(1e5);",
		"x = eye(1e6);",
		"c = cell(1e5);",
		"c = cell(1e9);",
		"x = zeros(1e9);",
		"x = rand(1e5);",
		"x = randn(1e5);",
		"x = randi(10, 1e5);",
		"x = i(1e5);",
		"x = diag(1:1e5);",
		"x = diag(1, 1e9);",
		"[a, b] = meshgrid(1:1e5);",
		"[a, b] = ndgrid(1:1e5);",
		"x = kron(ones(1000), ones(1000));",
		"x = kron(ones(1000) + i, ones(1000));",
		"x = nchoosek(1:40, 20);",
		"x = repmat(1:10, 1e5, 1e4);",
		"x = repmat('a', 1e5, 1e5);",
		"x = linspace(0, 1, 1e10);",
		"x = logspace(0, 1, 1e10);",
		"x = magic(1e5);",
		"x = hilb(1e5);",
		"x = invhilb(1e5);",
		"x = pascal(1e5);",
		"x = vander(1:1e5);",
		"x = toeplitz(1:1e5);",
		"x = hankel(1:1e5);",
		"x = blanks(1e10);",
		"x = dec2base(2^52, 2, 1e10);",
		"x = dec2bin(5, 1e10);",
		"x = accumarray([1e9 1e9], 1);",
		"x = accumarray([1 1], 1, [1e6 1e6]);",
		"x = primes(2^31);",
		"x = conv2(ones(3000), ones(3000));",
		"x = ones(2^30, 0) * ones(0, 2^30);",
		"x = zeros(3037000500, 3037000500, 0); y = sum(x, 3);",
		"x = zeros(0, 2^40); y = sum(x, 1);",
		"x = zeros(0, 2^40); y = any(x, 1);",
		"x = prepad(1, 1e10);",
		"x = postpad(1, 1e10);",
		"x = histc(1, 1:3, 2); y = histc(zeros(0, 2^40), 1:3, 1);",
		"x = (1:1e5)' == (1:1e5);",
		"x = max((1:1e5)', 1:1e5);",
		"x = cov(zeros(1, 1e5)');  y = cov(zeros(2, 1e5));",
		"x = triu(ones(1e5, 1) * ones(1, 1e5));",
	}
	for _, src := range scripts {
		t.Run(src, func(t *testing.T) {
			err, d := runLimited(t, src, lim, 5*time.Second)
			if err == nil {
				t.Fatalf("no error; want %q", oomText)
			}
			if !strings.Contains(err.Error(), oomText) {
				t.Fatalf("error = %v; want %q", err, oomText)
			}
			if d > 2*time.Second {
				t.Errorf("took %v; an allocation check must fail fast", d)
			}
		})
	}
}

// TestEmptyHugeDims: operations on empty arrays with huge dimensions must
// not loop over the non-existent elements.
func TestEmptyHugeDims(t *testing.T) {
	for _, src := range []string{
		"x = zeros(2^40, 0); y = sort(x, 2); assert(isequal(size(y), [2^40 0]));",
		"x = zeros(2^40, 0); [y, k] = sort(x, 2); assert(isequal(size(k), [2^40 0]));",
		"x = zeros(2^40, 0); y = unique(x);",
		"x = zeros(2^40, 0); y = fliplr(x);",
		"x = zeros(0, 2^40); y = max(x, [], 1); assert(isequal(size(y), [0 2^40]));",
	} {
		t.Run(src, func(t *testing.T) {
			err, d := runLimited(t, src, interp.Limits{MaxBytes: 64 << 20}, 5*time.Second)
			if err != nil && !strings.Contains(err.Error(), oomText) {
				t.Fatalf("unexpected error: %v", err)
			}
			if d > time.Second {
				t.Errorf("took %v", d)
			}
		})
	}
}

// pollCase is a script whose unbounded run takes far longer than the
// timeout; it must stop within the grace period.
type pollCase struct {
	name, src string
	// abandons marks kernels that cannot poll and are abandoned in a
	// goroutine: they keep a core busy after the test, so only a few run
	// outside -short mode.
	abandons bool
}

var pollCases = []pollCase{
	{"matmul", "x = rand(2500); y = x * x;", false},
	{"matmul complex", "x = rand(1500) + i; y = x * x;", false},
	{"matpow", "x = rand(1200); y = x ^ 64;", false},
	{"conv", "x = conv(ones(1, 1e5), ones(1, 1e5));", false},
	{"conv2", "x = conv2(ones(400), ones(400));", false},
	{"filter", "x = filter(ones(1, 5000), 1, ones(1, 2e6));", false},
	{"sort", "x = sort(rand(1, 2e7));", false},
	{"sort index", "[x, k] = sort(rand(1, 4e6));", false},
	{"sortrows", "x = sortrows(rand(2e6, 2));", false},
	{"unique", "x = unique(rand(1, 4e6));", false},
	{"union", "x = union(rand(1, 2e6), rand(1, 2e6));", false},
	{"median", "x = median(rand(1, 2e7));", false},
	{"primes", "x = primes(2^31);", false},
	{"isprime", "x = isprime(2^52 + (1:2e7));", false},
	{"histc", "x = histc(rand(1, 2e7), linspace(0, 1, 1e6));", false},
	{"polyval", "x = polyval(rand(1, 3000), rand(1, 1e6));", false},
	{"cov", "x = cov(rand(3000, 1500));", false},
	{"nchoosek", "x = nchoosek(1:30, 8);", false},
	{"pascal", "x = pascal(3000);", false},
	{"cellfun", "c = num2cell(1:1e6); x = cellfun(@(v) sum(sin(v * (1:40))), c);", false},
	{"arrayfun", "x = arrayfun(@(v) v * 2, 1:2e7);", false},
	{"dec2bin", "x = dec2bin(1:3e6); y = bin2dec(x);", false},
	{"isequaln dag", "x = 1; y = 1; for k = 1:60, x = {x, x}; y = {y, y}; end; z = isequaln(x, y);", false},
	{"upper dag", "x = 'a'; for k = 1:60, x = {x, x}; end; w = upper(x);", false},
	{"whos dag", "x = 1; for k = 1:60, x = {x, x}; end; whos", false},
	{"regexp long", "x = regexp(repmat('a', 1, 2e7), '(a|b)*c', 'match');", true},
	{"svd", "x = svd(rand(1300));", true},
	{"det", "x = det(rand(3500));", true},
	{"roots", "x = roots(rand(1, 1500));", true},
}

// timeoutTestLimits are the limits of TestBuiltinsHonourTimeout. On wasm
// the inputs (up to 2e7 elements and their sort temporaries) do not fit in
// 1 GiB of linear memory without a budget, so there the test runs with the
// 256 MiB value budget a notebook host uses (SafeLimits), and an
// out-of-memory error counts as a clean stop.
var timeoutTestLimits = func() interp.Limits {
	if runtime.GOARCH == "wasm" {
		return interp.Limits{MaxBytes: 256 << 20}
	}
	return interp.Limits{}
}()

// TestBuiltinsHonourTimeout is the P0-5 regression test: every long
// built-in returns within about a second of a 2 s deadline.
func TestBuiltinsHonourTimeout(t *testing.T) {
	const timeout = 2 * time.Second
	const grace = time.Second
	abandoned := 0
	for _, pc := range pollCases {
		pc := pc
		if pc.abandons {
			// Abandoned kernels run on in the background for many
			// seconds; keep that to two outside -short and none in it.
			if testing.Short() || abandoned >= 2 {
				continue
			}
			abandoned++
		}
		t.Run(pc.name, func(t *testing.T) {
			if testing.Short() && pc.name != "matmul" && pc.name != "sort" && pc.name != "conv" {
				t.Skip("short mode")
			}
			err, d := runLimited(t, pc.src, timeoutTestLimits, timeout)
			if d > timeout+grace {
				t.Fatalf("returned after %v (limit %v + %v), err = %v", d, timeout, grace, err)
			}
			if err == nil {
				// Finished early on a fast machine: nothing to check.
				t.Logf("finished in %v without hitting the deadline", d)
				return
			}
			if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), oomText) &&
				!strings.Contains(err.Error(), "too large for the time limit") {
				t.Fatalf("error = %v; want the cancellation error", err)
			}
		})
	}
}

// TestAbandonedKernelCap: while a kernel abandoned by a cancelled
// evaluation is still running, the interpreter refuses to start another
// heavy one, and small computations keep working.
func TestAbandonedKernelCap(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("heavy kernels run inline on wasm: nothing is abandoned")
	}
	if testing.Short() {
		t.Skip("short mode")
	}
	in, _ := newInterp()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	start := time.Now()
	err := in.EvalString(ctx, "test", "x = svd(rand(900));")
	cancel()
	if err == nil {
		t.Skip("svd(rand(900)) finished within 300 ms on this machine")
	}
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Fatalf("cancelled svd returned after %v", d)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v; want deadline exceeded", err)
	}
	// Small kernels are unaffected.
	if err := in.EvalString(context.Background(), "test", "y = svd(rand(20)); z = rand(30) \\ rand(30, 1);"); err != nil {
		t.Fatalf("small kernel after an abandoned one: %v", err)
	}
	// A second heavy kernel is refused while the first is still running
	// (unless the first one finished in the meantime).
	err = in.EvalString(context.Background(), "test", "w = svd(rand(900));")
	if err != nil && !strings.Contains(err.Error(), "still running") {
		t.Fatalf("error = %v; want the 'still running' refusal", err)
	}
	// Once the abandoned kernel is done, heavy calls work again.
	deadline := time.Now().Add(60 * time.Second)
	for {
		err = in.EvalString(context.Background(), "test", "w = svd(rand(600));")
		if err == nil {
			break
		}
		if !strings.Contains(err.Error(), "still running") || time.Now().After(deadline) {
			t.Fatalf("heavy kernel still refused: %v", err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// TestLargeProductMatchesSmallPath: the pollable product kernel used for
// large matrices performs the same arithmetic as package value's kernel.
func TestLargeProductMatchesSmallPath(t *testing.T) {
	// 170^3 > 2^22 selects the pollable kernel; the same product computed
	// column by column stays below the threshold and goes through
	// package value.
	src := "a = reshape(sin(1:170*170), 170, 170); b = reshape(cos(1:170*170), 170, 170);" +
		"c = a * b; d = zeros(170); for k = 1:170, d(:, k) = a * b(:, k); end; ok = isequal(c, d);" +
		"ac = a + 1i * b; cc = ac * ac; dc = zeros(170); for k = 1:170, dc(:, k) = ac * ac(:, k); end; okc = isequal(cc, dc);" +
		"p = a ^ 3; q = (a * a) * a; okp = isequal(size(p), [170 170]) && max(abs(p(:) - q(:))) <= 1e-9 * max(abs(q(:)));" +
		"sa = single(a); sb = single(b); s = sa * sb; ds = zeros(170, 'single'); for k = 1:170, ds(:, k) = sa * sb(:, k); end;" +
		"oks = isa(s, 'single') && isequal(s, ds);"
	check(t, "results equal", src, "ok", "okc", "okp", "oks")
}

// TestNestingGuards covers the P0-2 items owned by the built-in library.
func TestNestingGuards(t *testing.T) {
	err, d := runLimited(t, "x = regexp('a', [repmat('(', 1, 5e6) 'a' repmat(')', 1, 5e6)], 'match');", interp.Limits{}, 10*time.Second)
	if err == nil || !(strings.Contains(err.Error(), "too large") || strings.Contains(err.Error(), "too deeply nested")) {
		t.Fatalf("5e6 nested parentheses: err = %v", err)
	}
	if d > 3*time.Second {
		t.Errorf("regexp nesting check took %v", d)
	}
	err, _ = runLimited(t, "x = regexp('a', [repmat('(', 1, 300) 'a' repmat(')', 1, 300)], 'match');", interp.Limits{}, 10*time.Second)
	if err == nil || !strings.Contains(err.Error(), "too deeply nested") {
		t.Fatalf("300 nested parentheses: err = %v", err)
	}
	err, _ = runLimited(t, "x = regexp('a', [repmat('(?=', 1, 300) 'a' repmat(')', 1, 300)], 'match');", interp.Limits{}, 10*time.Second)
	if err == nil || !strings.Contains(err.Error(), "too deeply nested") {
		t.Fatalf("300 nested lookaheads: err = %v", err)
	}
	check(t, "moderate nesting still works", "x = regexp('a', [repmat('(', 1, 50) 'a' repmat(')', 1, 50)], 'match'); y = upper({'a', {'b', {'c'}}});",
		"isequal(x, {'a'})", "isequal(y, {'A', {'B', {'C'}}})")
	// Deeply nested cells: recursive walkers stop with an error instead
	// of overflowing the stack; isequaln does not recurse at all.
	deep := "c = 'a'; for k = 1:20000, c = {c}; end;"
	err, _ = runLimited(t, deep+" y = upper(c);", interp.Limits{}, 20*time.Second)
	if err == nil || !strings.Contains(err.Error(), "too deep") {
		t.Fatalf("upper on a 20000-deep cell: err = %v", err)
	}
	err, _ = runLimited(t, deep+" y = strtrim(c);", interp.Limits{}, 20*time.Second)
	if err == nil || !strings.Contains(err.Error(), "too deep") {
		t.Fatalf("strtrim on a 20000-deep cell: err = %v", err)
	}
	err, _ = runLimited(t, deep+" d = c; ok = isequaln(c, d); assert(ok);", interp.Limits{}, 20*time.Second)
	if err != nil {
		t.Fatalf("isequaln on a 20000-deep cell: %v", err)
	}
}

// TestFigureLimits covers Limits.MaxFigures and Limits.MaxPlotPoints.
func TestFigureLimits(t *testing.T) {
	lim := interp.Limits{MaxFigures: 3, MaxPlotPoints: 1000}
	cases := []struct{ src, want string }{
		{"for k = 1:10, figure; end", "figure: too many open figures (limit 3)"},
		{"figure(1); figure(2); figure(3); figure(2); figure(7);", "figure: too many open figures (limit 3)"},
		{"plot(1:2000);", "plot: too many points for this figure (limit 1000)"},
		{"plot(1:600); hold on; plot(1:600);", "plot: too many points for this figure (limit 1000)"},
		{"scatter(1:2000, 1:2000);", "too many points for this figure (limit 1000)"},
		{"stairs(1:2000);", "too many points for this figure (limit 1000)"},
		{"stem(1:2000);", "too many points for this figure (limit 1000)"},
		{"area(1:2000);", "too many points for this figure (limit 1000)"},
		{"bar(1:2000);", "too many points for this figure (limit 1000)"},
		{"pie(ones(1, 2000));", "too many points for this figure (limit 1000)"},
		{"errorbar(1:2000, 1:2000, ones(1, 2000));", "too many points for this figure (limit 1000)"},
		{"fill(1:2000, 1:2000, 'r');", "too many points for this figure (limit 1000)"},
		{"imagesc(ones(50));", "too many points for this figure (limit 1000)"},
		{"h = plot(1:10); set(h, 'XData', 1:2000, 'YData', 1:2000);", "too many points for this figure (limit 1000)"},
		{"h = plot(1:10); for k = 1:200, hold on; plot(1:10); end", "too many points for this figure (limit 1000)"},
		{"for k = 1:2000, subplot(50, 50, k); end", "too many points for this figure (limit 1000)"},
		{"for k = 1:2000, text(k, k, 'x'); end", "too many points for this figure (limit 1000)"},
	}
	for _, tc := range cases {
		t.Run(tc.src, func(t *testing.T) {
			err, _ := runLimited(t, tc.src, lim, 20*time.Second)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v; want %q", err, tc.want)
			}
		})
	}
	// Within the limits everything works, and a rejected change leaves
	// the figure within its limit.
	in, _ := newInterp()
	in.SetLimits(lim)
	ctx := context.Background()
	if err := in.EvalString(ctx, "test", "h = plot(1:400); hold on; stem(1:100); figure(2); bar(1:50); close(2); figure; figure;"); err != nil {
		t.Fatal(err)
	}
	if err := in.EvalString(ctx, "test", "figure(1); try, set(h, 'YData', 1:900, 'XData', 1:900); catch e, msg = e.message; end; n = numel(get(h, 'XData'));"); err != nil {
		t.Fatal(err)
	}
	for _, f := range in.Plots().Figures() {
		if p := f.Points(); p > lim.MaxPlotPoints {
			t.Errorf("figure %d holds %d points, limit %d", f.Number, p, lim.MaxPlotPoints)
		}
	}
	if n := len(in.Plots().Figures()); n > lim.MaxFigures {
		t.Errorf("%d figures open, limit %d", n, lim.MaxFigures)
	}
}
