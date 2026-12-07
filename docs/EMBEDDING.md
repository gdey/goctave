# Embedding goctave in a notebook-style host

This guide is for a Go program that runs Octave code blocks of documents it
does not fully trust and stores their results: a Markdown notebook runner
such as [markdownshell](https://gdey.github.io/markdownshell/), a
documentation generator, a teaching tool. It covers the lifecycle of an
interpreter, running blocks, mapping results to output / Markdown / image
modes, interrupts, limits, the load path, and WebAssembly hosts.

Everything here is in the root package, `github.com/gdey/goctave`.
[examples/notebook](../examples/notebook) is a complete 200-line runner built
this way.

## One interpreter per document

```go
in := goctave.New()             // SafeLimits, fixed random seed, no disk access
defer in.Reset()                // optional: drops workspace and figures
```

- `New` costs about 0.1 ms and 90 KB, so create one interpreter per document
  (or per document run) rather than pooling them.
- The workspace persists from block to block: variables, functions defined
  in blocks, open figures, `format`, warning state. That is what makes the
  blocks of a document a session.
- "Run all" from a clean state is `in.Reset()` followed by the blocks in
  order. `Reset` keeps host functions, load path and options, and re-seeds
  the random number generator, so a re-run reproduces the first run.
- An interpreter is single-threaded: run one block at a time. The only
  method that may be called from another goroutine is `Interrupt`.
  Different documents can run in parallel on different interpreters.

## Running a block

```go
br, err := in.RunBlock(ctx, source, goctave.BlockOptions{
    Name:      "fit",                 // block id: in traces and figure file names
    FirstLine: 42,                    // document line of the first source line
    Timeout:   2 * time.Minute,       // timeout= attribute; 0 keeps Limits.Timeout
    Markdown:  wantsMarkdown,         // out=markdown
    FigureFormat: goctave.FigureSVG,  // or FigurePNG
    FigureDir: "notes.md.assets",     // "" keeps the figures in memory only
    Writer:    myAssetWriter,         // nil: goctave.OSFileWriter
})
```

`RunBlock` returns:

| field | use |
|:--|:--|
| `br.Text` | the exact text for the block's `output` fence: printed output, warnings, and the error with its trace when the block failed |
| `br.Markdown` | the same output as Markdown (only with `Markdown: true`) |
| `br.Figures` | `[]SavedFigure{Number, Path, MIME, Data, Alt, Line}`, one per figure the block created or changed |
| `br.Err` | `*goctave.Error` when the block failed, else nil |
| `br.Result` | the full `*Result`: events with lines, displayed values, `Quit` |
| `br.Duration` | wall time; the only field that varies between identical runs |

**Two kinds of failure.** A block that fails (script error, limit, timeout,
interrupt) is a normal result: `br.Err` is set, `br.Text` ends with
`error: ...`, and the returned `err` is nil. The returned `err` is for
host-side problems only: the interpreter is nil or busy, or a figure could
not be rendered or written (`errors.Is(err, goctave.ErrFigureTooLarge)`,
a write error from your `Writer`). `br` is valid in both cases.

An exit status for the output fence can be derived as

```go
exit := 0
switch {
case br.Result.Quit:  exit = br.Result.ExitStatus   // the block called exit(n)
case br.Err != nil:   exit = 1
}
```

After `exit`/`quit` the interpreter is still usable; whether the rest of the
document runs is the host's decision.

### Line numbers

With `FirstLine` every line goctave reports is a line of the document:

- `br.Err.Line` / `EndLine`: the top-level statement of the block that
  failed. `br.Err.Inner` is the innermost stack frame; for an error inside
  a function it names the function and the line where the error was raised
  (`Inner.File` is the `Name` of the block that defined the function, also
  when a later block calls it). `br.Err.Stack` has all frames.
- `br.Result.Events[i].Line` / `EndLine`: the statement that printed a piece
  of output, raised a warning or last changed a figure. Output of a loop or
  of called functions belongs to the top-level statement that ran them.
- `br.Result.Values[i].Line`: the statement that displayed a value.
- `br.Result.Diagnostics`: syntax errors with line, column and byte offsets
  into the block's source (`Offset` is relative to the block, not the
  document). When a block has syntax errors nothing of it runs.

### Displayed values

Every result that Octave displays because the statement has no semicolon is
also available as a value:

```go
for _, dv := range br.Result.Values {
    // dv.Name ("x", "ans"), dv.Value, dv.Line, dv.Text (exactly what was printed)
}
ans := br.Result.Ans      // value of ans if this block assigned it, else nil
```

`goctave.ToGo`, `ToFloat64`, `ToMatrix`, `ToStrings` and `MarkdownTable`
turn them into what the host needs; the typed getters `in.GetFloat("x")`,
`GetString`, `GetBool`, `GetFloats`, `GetMatrix` read workspace variables.

## Mapping to output modes

**Plain output fence.** Store `br.Text` verbatim. It ends with a newline
unless empty; choose a fence longer than any backtick run inside it. Store
nothing (and remove the old fence) when it is empty.

**out=markdown.** Store `br.Markdown` between your replace markers. Displayed
matrices, cell arrays, struct arrays, structs and `containers.Map` objects
are GitHub-flavoured tables; displayed scalars and strings are code spans
(`` `x = 5` ``); everything the block printed itself (`disp`, `printf`,
warnings, the error) stays in order inside fenced `text` blocks. Table cells
are escaped, so data cannot inject Markdown or HTML into the document. To
render a specific value yourself:

```go
table, err := goctave.MarkdownTable(v,
    goctave.MDColumnNames("x", "y"), goctave.MDRowNumbers(), goctave.MDMaxRows(20))
```

**out=image / figure assets.** With `FigureDir` set, each figure is written
through `Writer` as `<FigureDir>/<name>-fig<N>.<ext>` (pattern:
`FigureNamePattern`, placeholders `<name>`, `<N>`, `<ext>`); `SavedFigure.Path`
is that name and `Alt` a text alternative (`Figure 1: <title>`). With
`FigureDir` empty nothing touches the disk and `SavedFigure.Data` holds the
bytes (for a data URI, say). Implement `FileWriter` to redirect, to record
which files a block owns (so that files of figures that no longer exist can
be removed after a re-run), or to skip unchanged files; `OSFileWriter` already
leaves a file alone when its content is unchanged.

Figure numbers are Octave's: a block that calls `plot` draws into figure 1
unless the script selects another, so the file names are stable from run to
run. Figures stay open between blocks (a later block can `hold on` and add
to one; it is then reported again for that block). Set `CloseFigures: true`
for the Jupyter convention where every block starts with no figure.

SVG output is self-contained and deterministic byte for byte. PNG
(`FigureFormat: goctave.FigurePNG`) is rendered in pure Go by `plot/png`
with embedded fonts; see the README for its options. One figure can also be
rendered directly: `fig.SVG(goctave.SVGTheme(goctave.ThemeDark))`,
`fig.SVGContext(ctx, ...)`, `fig.Encode(ctx, goctave.FigurePNG, theme)`.

**Streaming.** To show output while a block runs, add
`goctave.WithEventHandler(func(ev goctave.Event) { ... })` or
`goctave.WithStdout(w)` when creating the interpreter. Both work together
with capturing; the handler runs on the goroutine that called `RunBlock`.

## Determinism

Stored output should change only when the document changes. goctave helps:

- The random number generator starts from a fixed seed (`DefaultSeed`), so
  `rand`, `randn`, `randi`, `randperm` print the same numbers on every run. `WithSeed(n)` picks another sequence, `WithRandomSeed()`
  opts out. `Reset` re-seeds.
- `br.Text`, `br.Markdown` and the figure bytes contain nothing derived
  from the time, addresses or map iteration order; struct fields keep
  their definition order and `containers.Map` keys are sorted.
- The test `TestDeterminism` runs every script in `examples/` twice in
  fresh interpreters and compares output and SVG bytes.

What is inherently not reproducible: scripts that print `clock`, `tic`/`toc`,
`cputime` or `rand('seed', ...)`-style reseeding from the time; where exactly
a timeout cuts the output of a block; and floating-point results across
CPU architectures: last-digit differences between amd64 and arm64 are
possible, because gonum uses different assembly kernels, Go's math
functions (e.g. `tan`) round differently, and the compiler fuses
multiply-add on arm64. Output is byte-identical between runs on the same
architecture.

## Interrupts and timeouts

```go
go func() { <-userPressedStop; in.Interrupt() }()
br, _ := in.RunBlock(ctx, src, opts)
if br.Err != nil && errors.Is(br.Err, goctave.ErrInterrupted) { ... }
```

`Interrupt` stops the running block (it reports false when nothing is
running and then has no effect on the next run). Cancelling `ctx` and the
timeout work the same way: the block ends with an `*Error` of kind
`CancelledError` (`errors.Is(err, context.DeadlineExceeded)` for timeouts),
the script cannot catch it, the workspace keeps the state reached so far and
the interpreter remains usable. Long built-in operations poll for
cancellation; see "Limits" for the exceptions.

## Limits: what is bounded and what is not

`New` applies `goctave.SafeLimits()`:

| limit | default | effect when exceeded |
|:--|:--|:--|
| `Timeout` | 30 s | `CancelledError` (`context.DeadlineExceeded`) |
| `MaxSteps` | 5e8 statements / iterations / handle calls | `LimitError` (`ErrStepLimit`) |
| `MaxBytes` | 256 MiB of value storage | Octave's `out of memory or dimension too large for Octave's index type` error (`ErrMemoryLimit`) |
| `MaxOutputBytes` | 4 MiB printed | `LimitError` (`ErrOutputLimit`) |
| `MaxCallDepth` | 256 | Octave's `max_recursion_depth exceeded` error |
| `MaxFigures` | 64 open figures | Octave error from the plotting function (`ErrFigureLimit`) |
| `MaxPlotPoints` | 5e5 points per figure | Octave error from the plotting function (`ErrFigureLimit`) |
| `MaxSVGBytes` | 32 MiB per rendered figure | `ErrFigureTooLarge` from `SVG` / `RunBlock` |

`WithLimits(l)` replaces the whole set, so start from `SafeLimits()` and
change fields; `WithLimits(goctave.Unlimited)` removes all bounds.
`BlockOptions.Timeout` overrides the timeout for one block.

Honest scope of these limits:

- `MaxBytes` budgets the storage of values (arrays, cells, structs,
  strings) the script holds or allocates. It is an accounting limit, not an
  operating-system limit: interpreter overhead, temporaries inside some
  numerical kernels, captured output (up to `MaxOutputBytes`) and rendering
  buffers come on top. Budget the process at several times `MaxBytes`.
- Figure data is only partly covered by `MaxBytes` (creating a series is
  charged, the stored model, its snapshots and rendering are not). It is
  bounded by
  `MaxFigures` x `MaxPlotPoints`, at roughly 50 bytes per point for the
  model, the snapshot handed to the host and rendering: a script that
  deliberately fills all 64 figures with 5e5 points each holds about
  1.5 GB at the defaults. For documents you do not trust, lower both (the
  web example uses 16 figures of 2e5 points) or use `CloseFigures`.
- The memory, figure and plot-point errors are ordinary Octave errors
  (`Octave:out-of-memory`, `Octave:plot-limit`) that a script may catch
  with `try`; uncaught they end the block with `Kind == LimitError`. The
  step, output and time limits cannot be caught.
- The parser rejects pathological sources (nesting deeper than its cap,
  operator chains longer than 100000 links) with a syntax error.
- The timeout is cooperative. Statements, loops and long built-ins poll
  it, so the block returns promptly. A linear-algebra kernel that cannot
  poll (a large `svd`, `eig`, `inv`, ...) is refused up front when its
  estimated cost is far beyond the remaining time ("computation too large
  for the time limit of this evaluation"); otherwise it runs on a helper
  goroutine, and when the block is cancelled the call returns at once
  while the abandoned kernel finishes in the background, still using CPU
  and its memory for a while. Until it has finished, further heavy calls
  on the same interpreter fail with a "try again later" error.
- Rendering a figure happens after the block ran, under the same timeout
  again (`RunBlock`) or under the context you pass (`SVGContext`,
  `Encode`). `fig.SVG()` without a context is bounded by size only.
- There is no CPU-share or thread limit; gonum may use several cores.
- goctave is not a sandbox in the operating-system sense. It has no
  built-ins that reach files, processes, the network or the environment,
  and a script cannot escape the interpreter, but a host that must
  survive arbitrary hostile input should still run documents in a separate
  process with OS limits, as it would for any interpreter.

Related safety properties: panics inside the interpreter or a host function
are recovered and reported as `InternalError`; parser nesting, expression
chains, recursion (including `eval`) and regular expressions are depth- or
step-capped.

## Load path: the user's own Octave library

goctave ships none of GNU Octave's `.m` files. A user who has a copy (for
example `/usr/share/octave/<version>/m`) can let the host add it:

```go
in := goctave.New(
    goctave.WithLoadPathRecursive(octaveScriptsDir),  // host-chosen, read-only use
    goctave.WithLoadPath(filepath.Dir(documentPath)), // helper .m files next to the document
)
if err := in.PathError(); err != nil { /* a directory was missing; non-fatal */ }
```

- Only directories the **host** lists are reachable. Scripts can call the
  functions there, `addpath` their subdirectories and `source`/`run` files
  inside them; `addpath('/etc')` or `source('/home/me/.netrc')` fail with the
  Octave error identifier `goctave:path-access-denied`.
- `WithScriptPathAccess(roots...)` additionally lets scripts `addpath`,
  `genpath`, `source` and `run` anywhere below the listed roots (symbolic
  links are resolved before the check). Use it only for documents the user
  trusts.
- `WithFS(fsys)` adds any `fs.FS` (an `embed.FS` with your own helper
  functions, a zip archive) without touching the disk.
- For many interpreters sharing a big library, build one
  `stdlib.Resolver`, and pass it with `WithResolver`: parsed files are cached
  and shared.
- Functions on the load path take precedence over built-ins, as in Octave.

## Host functions

```go
in.RegisterFunc("doc_title", func() string { return doc.Title })
in.Register("fetch_rows", func(c *goctave.Call) ([]goctave.Value, error) { ... })
```

Host functions run on the goroutine of `RunBlock`. A long-running one should
call `c.Poll()` in its loop and return the error it gets, so that timeouts
and interrupts work, and `c.Alloc(nbytes)` before building a large value.

## Stability of the API

The root package is the supported surface. A few identifiers expose
implementation packages and are marked "Advanced" in their documentation;
they are not covered by the compatibility promise and may change between
minor versions: `Interpreter.Interp()`, `Interpreter.Resolver()`,
`WithResolver`, `Figure.Model()`, and the aliases `Value` (= `value.Value`),
`Call` (= `interp.Call`) and `Frame` (= `interp.Frame`). Of `Value` only the
methods `Class`, `Dims`, `Numel` and `IsEmpty` are promised; use `ToGo` and
the `To*` helpers instead of type-switching on package `value` types.

## WebAssembly

The module is pure Go and builds for the browser and for WASI with no
changes; CI builds and vets both targets:

```
GOOS=wasip1 GOARCH=wasm go build -o goctave.wasm ./cmd/goctave
GOOS=js GOARCH=wasm go build -o goctave.wasm ./cmd/goctave
```

The command is about 16 MB of WebAssembly, 4 MB gzip-compressed, dominated
by gonum and the built-in function library. Building with
`-tags goctave_nopng` leaves out the PNG renderer and its fonts (1.3 MB,
0.4 MB compressed); `FigurePNG` then fails with "PNG rendering is not
available in this build".

Every library package's test suite, including the conformance suite against
GNU Octave's output, passes under wazero 1.12. To run them yourself, give
`go test -exec` a wrapper that runs the test binary in your runtime with the
file system mounted, e.g. `GOOS=wasip1 GOARCH=wasm go test -exec ./wz ./...`.

### What a WebAssembly host must provide

- **A real monotonic clock.** `Limits.Timeout` and `BlockOptions.Timeout`
  are deadlines compared with the clock; with a clock that does not move
  (wazero's default `nanotime` fake) they cannot fire, and
  `BlockResult.Duration` is meaningless. In wazero:
  `ModuleConfig.WithSysNanotime()`. The wall clock (what `clock`, `now`,
  `datestr` print) may stay fixed for reproducible output.
- **Room for the Go runtime.** `MaxBytes` budgets the storage of Octave
  values, not the Go heap: the runtime's garbage collector needs headroom
  above the live set, and Go's wasm runtime never returns linear memory.
  Give the module about four times `MaxBytes` of linear memory (1 GiB for
  the default 256 MiB), and set `GOMEMLIMIT` in the module's environment a
  little below that (e.g. `GOMEMLIMIT=900MiB` for 1 GiB of pages) so the
  collector works harder before the page limit is reached. Exceeding the
  linear memory is a fatal error of the module, not an Octave error.
- **A large enough call stack.** Every Go call is a call of the wasm
  engine, so deep recursion uses the engine's stack. goctave lowers its
  nesting limits on wasm to fit wazero's 400 MB call stack (expressions
  nested 50,000 deep in total; regular-expression backtracking 20,000
  deep). An engine with a much smaller stack needs a larger stack setting
  or a lower `MaxCallDepth`. Node.js's WASI crashed (segmentation fault) on
  goctave's deep-recursion tests with its default stack, which pass with
  `--stack-size=4000`, and on PNG rendering even then (not investigated);
  wazero runs both.

### How limits behave on wasm

There is one thread and no preemption, so:

- `MaxSteps` works without any clock and is the backstop when a host's
  clock is fake; `Timeout` works whenever the monotonic clock moves, also
  inside tight loops (deadlines are checked against the clock, not left to
  the runtime's timers, which cannot fire while a loop runs).
- An evaluation yields to the Go scheduler every 4096 steps so the garbage
  collector's background workers run; without that, a loop that allocates a
  value per step exhausts linear memory even though nearly all of it is
  garbage.
- `Interrupt()` from another goroutine only takes effect when the
  evaluation yields; a host that talks to the module over stdin (one request
  at a time) stops a block by its timeout, or by killing the module, which
  loses the workspace.
- Heavy numerical kernels (decompositions of large matrices) cannot be
  abandoned at a deadline as they are natively, because a second goroutine
  never runs while the first computes. On wasm they run inline, and a call
  whose estimated cost does not fit in the time left is refused up front
  ("computation too large for the time limit of this evaluation"). Large
  matrix products run on a kernel that checks the deadline between blocks of
  columns.

### Speed and numerical results

Under wazero 1.12 interpreter-bound code (loops, function calls) runs about
10 to 17 times slower than natively, linear algebra 5 to 7 times and
plotting about 4 times; `bench/` measures this (see bench/README.md, which
also gives plain Go's own wasm/native ratios, about 8 to 10 times, as the
floor). Under wasm goctave installs blocked Dgemm/Dgemv/Dger/Dtrsm kernels as gonum's
BLAS (process-wide, through gonum's `blas64.Use`), so other gonum users in
the same module get them too. wasm has no fused multiply-add instruction,
and Go emulates `math.FMA` in software, so long sums in matrix products
(inner dimension above 32) use a separate multiply and add there: their
last bits may differ from Octave's and from a native build. Ranges and
short products keep Octave's results.
