# goctave architecture

goctave is a pure-Go parser and interpreter for the GNU Octave language, built
to be embedded in Go applications: it shows a script as highlighted source,
runs it, and returns its printed results and plots. This document describes
the code as it is; `docs/PLAN.md` tracks what is done and what is next.

## Goals and non-goals

- **Self-contained.** Standard library plus `gonum.org/v1/gonum`, both pure
  Go. No cgo, no other modules, no Octave install at run time. gonum backs the
  dense real linear algebra only; `linalg.UseBackend(linalg.BackendNative)`
  switches to the package's own kernels, which are also the automatic
  fallback (Inf/NaN input, singular factors, empty matrices, a gonum panic)
  and the only implementation for complex matrices and symmetric eig.
- **Parse everything, run a growing subset.** The parser covers the whole
  language (`classdef` included). What the interpreter cannot run fails with a
  run-time error, never a syntax error.
- **Octave-compatible observable behaviour.** Printed output, warnings and
  error messages are diffed against a real Octave (see Testing).
- **Safe to embed.** Cancellable through `context.Context`; step, call-depth,
  output and time limits; no file, process or network access except the load
  path the host passes in. There is no memory limit yet.
- **Clean room.** Nothing is derived from Octave's sources (CONTRIBUTING.md).
  Octave's GPL `.m` library is never shipped; a user may point the load path
  at a copy of their own.
- Not goals: bug-for-bug parity, JIT, a GUI, MEX/oct-file loading.

## Package layout

```
goctave/                root package: the embedding API (facade)
  token/                token kinds, Pos, Span
  lexer/                context-sensitive scanner (keeps comments and trivia)
  ast/                  syntax tree, Dump, Walk; every node carries a Span
  parser/               recursive descent + precedence climbing, recovery
  highlight/            token classification; HTML and ANSI renderers
  value/                run-time values and all operators on them
  linalg/               dense kernels on column-major slices (gonum + native)
  display/              Octave-style rendering, printf family, num2str
  plot/, plot/svg/      figure/axes/object model; SVG renderer
  interp/               evaluator (tree walk + compiled statements), scopes, calls, errors
  builtin/              built-in function library, one file per family
  stdlib/               Resolver: user-supplied .m directories and fs.FS
  cmd/goctave/          CLI: run files, REPL, highlight, SVG output
  examples/embed/       small web app: source + output + plots
  examples/scripts/, examples/plots/   sample .m programs
  internal/conformance/ golden-file test runner
  testdata/conformance/ *.m scripts with Octave-generated *.golden
  testdata/parse/       scripts that must parse without diagnostics
  tools/oracle.sh       checks/regenerates goldens with a real Octave
  tools/usage/          ranks functions a .m tree calls that are missing
```

Dependency direction (no cycles):

```
token <- lexer <- parser -> ast          highlight -> lexer, token
value (stdlib only)   linalg (gonum; raw slices, no value)
display -> value      plot (no value)    plot/svg -> plot
interp  -> ast, parser, value, display, plot
builtin -> interp, value, linalg, plot, display
stdlib  -> parser, interp                goctave -> everything
```

## Front end

**Lexer.** Octave cannot be tokenised without context, so the lexer tracks the
previous significant token and a bracket stack. Every byte ends up in exactly
one token (comments and whitespace are trivia tokens), so the token texts tile
the source; the fuzzers check this.

- `'` is a transpose after an operand end (identifier, number, string, `)`,
  `]`, `}`, `'`, `.'`, index `end`), otherwise it opens a string. Exception:
  the `)` that closes an anonymous-function parameter list (`@` directly
  followed by `(`) is not an operand, so `@(x) 'str'` and `@(x)'str'` are
  strings.
- Inside `[]`/`{}` whitespace separates elements (`[1 -2]` two elements,
  `[1 - 2]` one, `[a' b']` two); the lexer emits an `ImplicitComma` token.
  Inside `()` nested in brackets whitespace is insignificant again.
- `%`/`#` comments, nestable `%{ ... %}` block comments, `...` continuation;
  `"..."` strings process escapes, `'...'` only `''`.
- **Command syntax** (`hold on`, `format long`): a statement starting with an
  identifier that is not a known variable, followed by whitespace and not by
  an operator-plus-space, `=` or `(`, is re-scanned as raw words. The parser
  supplies the known variables (`parser.Options.KnownVars`; a REPL must pass
  the workspace names).

**AST and parser.** Plain structs with spans. `a(1)` is an `IndexExpr`;
call-versus-index is decided at run time. Expressions use precedence climbing
with Octave's table. Covered: scripts, functions (sub, nested, varargs, both
`end` spellings), all control flow, `unwind_protect`, `try/catch`, `switch`,
anonymous functions and handles, cell/matrix literals, `end` in indices,
dynamic fields, `global`/`persistent`, `classdef` (parsed, rejected at run
time). Errors are collected with spans and the parser resynchronises at
statement boundaries, so highlighting and diagnostics survive bad input.

## Values (`value`)

`value.Value` is a sealed interface (`Class`, `Dims`, `Numel`, `IsEmpty`) with
five implementations:

- `*Array`: column-major N-d storage for `Double`, `Single`, `Int8`..`UInt64`,
  `Logical`, `Char`; complex is `Double`/`Single` with `IsComplex()`. Integer
  classes use native Go types (no float64 round trip), saturate and round half
  away from zero. Results with zero imaginary part narrow to real.
- `*Cell` (`CellClass`), `*Struct` (`StructClass`, struct arrays with ordered
  fields), `*FuncHandle` (`FuncHandleClass`; `Impl` is owned by the
  interpreter).
- `*Map` (`MapClass`, class name `containers.Map`): the only **reference**
  type. Keys are strings or real numeric scalars, kept sorted; `Get`, `Set`,
  `Remove`, `Keys`, `Values`, `HasKeys`, `MergeMaps`. As a Value it is a 1x1
  object; Octave's `numel`/`length`/`isempty` report `Count` in the built-ins.
  Its error texts are constants in `value/map.go`.

Operations are package functions: `Binary`/`Unary` (with broadcasting and
Octave's class rules), `Index`/`IndexAssign`/`Delete` with subscripts of type
`value.Idx` (`Colon()`, `IdxInt`, `IdxOf(v)`), `CellIndex`/`CellAssign`,
`GetField`/`SetField`/`SetFieldIndexed`, `HorzCat`/`VertCat`/`Cat`, `Convert`,
`Equal`, plus helpers for built-ins (`MapFloat`, `BroadcastFloat`,
`ReduceDim`, `ApplyDim`). Matrix division and power reach `linalg` through
`value.Hooks`, wired by `builtin.RegisterAll`. Errors are `*value.Error{ID,
Msg}` in Octave's wording; `WithVarName` puts the variable name into index
errors.

**Ownership protocol.** Values are immutable to their holders. To keep
`x(end+1) = v` amortised O(1), containers carry a sticky *shared* mark:
`Share(v)` whenever a second reference is created; the `...InPlace` functions
mutate an unshared first argument and copy a shared one; `Own(v)` returns an
exclusively owned value; getters that hand out stored elements mark them
shared. Function handles and maps always report shared, and `Own`/`Clone`
return a map itself, which is what gives it reference semantics. Details and
the nested-update recipe are in `value/doc.go`.

**Display marks.** Ranges are materialised eagerly; an `*Array` built by
`a:s:b` keeps a range mark (`IsRange`, `RangeParams`) and `eye(n)` a diagonal
mark (`IsDiagMatrix`) until modified, because Octave prints both differently.

## Display (`display`)

```go
type Options struct{ Long bool; Columns int; /* range/diag hints */ }
func Display(w io.Writer, name string, v value.Value, o Options) error // "x = 5\n"
func Disp(w io.Writer, v value.Value, o Options) error                 // disp(v)
func String(name string, v value.Value, o Options) string
func DispString(v value.Value, o Options) string
func Sprintf(format string, args []value.Value) (string, error) // printf family
func Num2Str(v, arg value.Value) (string, error)
func Mat2Str(v value.Value, precision int) (string, error)
```

Layouts: real/complex scalars and matrices with common scale factors,
`format short|long`, column wrapping, ranges, diagonal matrices, integer,
logical, char, empties, N-d, nested cells and structs, handles, maps.

## Interpreter (`interp`)

A tree-walking evaluator with compiled statements (below). One `Interp` owns
the frame stack and globals, the
function tables, the output writers, `display.Options`, `plot.State`, the RNG
and the limits. Name resolution at run time: variable, function of the running
file, command-line function, `Resolver`, built-in (so `.m` files can override
built-ins). `pkg.fn(...)` resolves the dotted name the same way when `pkg` is
neither a variable nor a function; `containers.Map` is a built-in registered
under that dotted name.

```go
type Builtin func(c *Call) ([]value.Value, error)
type Call struct{ Interp *Interp; Name string; Args []value.Value; Nargout int }
// Call helpers: NArgs, NArgout, Arg, Float, Int, Bool, String, Floats, Dims,
// TrailingClass, Errorf, ErrorID, InvalidCall.
func New() *Interp
func (in *Interp) Register(name string, fn Builtin)
func (in *Interp) Builtin(name string) (Builtin, bool) // to wrap an existing one
func (in *Interp) EvalString(ctx, name, src string) error
func (in *Interp) EvalValues(ctx, src string, nargout int) ([]value.Value, error)
func (in *Interp) CallFunction(ctx, fn value.Value, args []value.Value, nargout int) ([]value.Value, error)
func (in *Interp) CallByName(ctx, name string, args []value.Value, nargout int) ([]value.Value, error)
func (in *Interp) SetResolver(r Resolver) // ResolveFunction(name, callerFile) (*ast.File, bool)
```

- **Resolver / ResolverErr.** Supplies parsed `.m` files (cached by
  `*ast.File` identity); the `ResolverErr` extension reports e.g. a parse
  error in the defining file instead of "undefined". `stdlib.Resolver` is the
  implementation (directories, `fs.FS`, `private/`, `+pkg`).
- **Limits.** `Limits{MaxSteps, MaxCallDepth, MaxOutputBytes}` plus the
  context, checked at loop back-edges and calls. Violations, cancellation and
  recovered panics (`ErrStepLimit`, `ErrOutputLimit`, `ErrInternal`) are fatal:
  a script's `try/catch` cannot swallow them.
- **Errors.** `*interp.Error{Identifier, Message, Stack []Frame}`; built-ins
  create them with `interp.Errorf(id, format, ...)`; `AsError` converts
  `*value.Error`. Uncaught errors print Octave's "error: called from" trace.
- **Warnings.** `in.Warn(id, format, ...)` honours `warning('off', id)`,
  backtrace state and `lastwarn`.
- **Workspaces.** `GetVar`/`SetVar`/`Vars` act on the current frame,
  `BaseVar`/`SetBaseVar`/`InBase`/`InCaller` on others (`evalin`,
  `assignin`); `CurrentPos` gives file/line/column of the running statement.
- **Variables** live in slots: each function gets a layout of the names its
  body mentions on first call, a call's variables are a slice, and every
  identifier node caches its slot (`scope.go`). Names made at run time
  (`eval`, `assignin`, scripts) extend the layout; global and persistent
  names are linked by name.
- **Compiled statements** (`compile.go`). Simple assignments, `if` and
  `while` are compiled once into closures cached on their syntax node, and
  loop, `if` and function bodies into lists of them. Their expressions keep
  real double and logical scalars unboxed (`float64`), write a result into
  the target variable's scalar when nothing else refers to it, call
  built-ins that have a scalar form (`SetScalarFunc1`/`2`: `mod`, `abs`,
  `floor`, `sqrt`, `sin`, ...) without allocating, and call user functions
  with the arguments and output in stack buffers; a call by name resolves
  the function once per call. Scalars no one refers to any more (those
  left in an ended call's frame, a variable's overwritten scalar, a user
  function's scalar output once its number is used) go on a small free
  list that compiled code takes new scalars from; a variable's scalar
  passed to a user function, or assigned to a fresh variable, is copied
  from that list rather than shared, so neither side loses the right to be
  updated in place. Scalar loops and calls then allocate nothing. Anything else in an
  expression is evaluated by the tree walker's own functions, so results,
  errors and their order are the tree walker's; `compile_test.go` runs
  scripts both ways and compares. Loops and function bodies made of
  statements that only pass errors on run under one panic guard
  (`hoistGuard`) instead of one per statement, which under WebAssembly
  costs as much as a simple statement; it restores and reports exactly what
  the statement's own guard would have.
- **Ownership.** A value marked shared is never modified in place. Reading a
  variable marks it shared, except where the reader provably does not keep
  it: compiled arithmetic, and arguments of built-ins declared with
  `MarkNonRetaining` (a result that is one of the arguments is marked shared
  after the call). `CallFunction` and `CallByName` mark their arguments
  shared: they belong to the host or to a built-in such as `cellfun` (cell
  elements), so a callee must not update them in place. Operator hooks
  registered with `SetScalarPassBinaryHook`
  leave real scalars to `value.Binary`, so compiled code may skip them; a
  hook installed with `SetBinaryHook` sees every operation the tree walker
  gives it. `Register` drops a built-in's scalar form; `RegisterWrapper`
  (argument checks, usage text) keeps it.
- **Assignment.** `assign.go` follows the in-place recipe of `value`; index
  targets on a `*value.Map` are diverted to `mapobj.go` (`m(key)`,
  `m(key) = v`, `m.Count`, `m.keys()`), which mutates the shared object.

Under WebAssembly a Go module runs on one thread, and an atomic operation
is a chain of function calls: the hot atomics (caches on syntax nodes,
shared marks, the memory-accounting switch, resolver generations) use
`internal/watomic`, which is `sync/atomic` elsewhere and plain fields
there.

## Built-ins (`builtin`)

`builtin.RegisterAll(in)` wires `value.Hooks` and the operator hooks (which add
the singular-matrix warning) and registers every family. Files are named by
family prefix: `core_*` (sizes, types, I/O, eval, system, operators), `math_*`,
`arr_*` (construction, shape, search, sort/set, interpolation), `str_*`,
`cs_*` (cells, structs, function tools, validation), `la_*` (linear algebra,
polynomials, quadrature, ODE, optimisation), `plt_*`, `map_*`
(`containers.Map`). `NAMES.md` lists every implemented name.

Adding a function: write `func biName(c *interp.Call) ([]value.Value, error)`
in the family file, register it in that file's `registerXxx` (new family
files call `addFamily(registerXxx)` from `init`), add the name to `NAMES.md`,
add a table test and, for observable output, a conformance script. Rules
(package comment of `builtin.go`): treat `c.Args` as immutable, return errors
instead of panicking, honour `c.Nargout`, `Share` a value returned twice, and
call `in.MarkNonRetaining` only for functions that never keep their arguments
(returning one is fine). An element-wise function on real doubles can also
give a scalar form with `in.SetScalarFunc1`/`SetScalarFunc2`: the exact
element function the built-in applies, returning ok == false where the
built-in must run (a complex result); `TestScalarFormsMatchBuiltins`
compares the two. Wrap an existing built-in with `in.RegisterWrapper` to keep
its scalar form.

The interpreter never writes files: `print`/`saveas`/`hgsave` produce a
`builtin.PlotPrintRequest` that is queued (`PlotPrintRequests`) or passed to
the host hook (`SetPlotPrintHook`).

## Plotting (`plot`, `plot/svg`)

`plot.State` (figures, current figure/axes) -> `Figure` -> `Axes` -> objects
(lines, scatter, bars, histograms, areas, stairs, stems, error bars, images,
patches, text) with titles, labels, legends, limits, scales, grid,
`hold`, `subplot`, a line-spec parser and `set`/`get` properties. Built-ins
call `ax.NewPlot()` once per high-level command and then add objects.
`plot/svg` renders a figure with the standard library only. 2-D only.

## Embedding API (root package)

The root package is a facade over the implementation packages; hosts import
nothing else. [EMBEDDING.md](EMBEDDING.md) is the guide for notebook-style
hosts; this section is the map.

```go
ip := goctave.New(                       // options.go; SafeLimits() unless WithLimits is given
    goctave.WithLimits(limits),          // Limits{Timeout, MaxSteps, MaxBytes, MaxOutputBytes, MaxCallDepth,
                                         //        MaxFigures, MaxPlotPoints, MaxSVGBytes}; goctave.Unlimited
    goctave.WithLoadPath("/path/to/m-files"),   // also WithLoadPathRecursive, WithFS, WithResolver
    goctave.WithScriptPathAccess(roots...),     // lets scripts addpath/source/run below roots (default: denied)
    goctave.WithEventHandler(func(ev goctave.Event) {}), // streaming
)                                        // also WithStdout, WithStderr, WithCapture, WithFigureSink,
                                         // WithBuiltin, WithSeed, WithRandomSeed, WithTerminalWidth
res, err := ip.Eval(ctx, src)            // EvalNamed(ctx, name, src), EvalFile(ctx, path)
res.Output                               // printed text (captured also when WithStdout streams)
res.Figures                              // final state of each figure touched; fig.SVG(opts...), fig.Encode(ctx, format, theme)
res.Events, res.Timeline()               // output/warnings/figures/error in order, each with Line/EndLine
res.Values, res.Ans                      // auto-displayed results as values: {Name, Value, Line, Text}
res.Diagnostics                          // syntax errors (then nothing ran)
res.Err, res.Quit, res.ExitStatus, res.Duration
br, err := ip.RunBlock(ctx, src, goctave.BlockOptions{...}) // block.go: Text, Markdown, Figures, Err, Result
ip.Interrupt()                           // from any goroutine: stop the running evaluation
md, err := goctave.MarkdownTable(v, opts...)                // mdtable.go
ip.Set("x", []float64{1, 2, 3}); v, ok := ip.Get("x")   // FromGo / ToGo conversions (values.go, convert.go)
f, err := ip.GetFloat("x")               // GetFloats, GetString, GetBool, GetMatrix
out, err := ip.Call(ctx, "numel", 1, v)
ip.Register("host_fn", func(c *goctave.Call) ([]goctave.Value, error) { ... })
ip.RegisterFunc("twice", func(x float64) float64 { return 2 * x }) // reflection adapter
html := goctave.HighlightHTML(src)       // HighlightANSI, Tokens, HighlightCSS, Check, IsIncomplete
```

**Error contract.** `Eval*` always return a non-nil `*Result` and an error
that is nil or `*goctave.Error` (same as `res.Err`) with `Kind`
(`RuntimeError`, `ParseError`, `LimitError`, `CancelledError`,
`InternalError`), `Identifier`, `Message`, `Stack`, `Line`/`Column`/`EndLine`
(the top-level statement) and `Inner` (the innermost frame, e.g. the line
inside a function). `err.Error()` is what Octave prints (`error: ...`).
Output and figures produced before the error stay in the Result; the error
text is not appended to `Output` (`RunBlock` does append it to
`BlockResult.Text`). `exit`/`quit` is not an error (`res.Quit`). Methods of a
nil or zero-value `Interpreter` return `ErrNotInitialized` instead of
panicking. `RunBlock` returns script failures in `BlockResult.Err` and uses
its error result for host-side failures only.

**How the facade tracks an evaluation** (goctave.go). `begin` creates a
`runState` and a cancellable context (timeout, `Interrupt`). The interpreter
writes output and warnings to two `eventWriter`s, which stream to the
host's writers and append to `strings.Builder`s (linear cost). The
interpreter's statement hook (`interp.SetStatementHook`) tells the facade
which top-level statement is running, so every event gets a line span; the
display hook (`interp.SetDisplayHook`) reports each auto-displayed value,
whose printed text is the slice of the captured output written for it.
`RunBlock` offsets line numbers by parsing the block with `FirstLine-1`
newlines in front, so positions stored in function definitions are document
lines too.

**Events.** Figures changed since the last flush are emitted (as deep-copied
snapshots) before the next output, so text and plots interleave as produced;
the last snapshot of each figure is `Final`, and `Timeline()` keeps only
those. The number of intermediate snapshots kept per evaluation is bounded
(`2*MaxFigures+8`; beyond it a new snapshot replaces the previous one of the
same figure). Output events are split per top-level statement. The workspace
persists between `Eval` calls (`Reset` clears it). An `Interpreter` is
single-threaded apart from `Interrupt`; separate interpreters are
independent.

**Limits** (see EMBEDDING.md for their honest scope). `Timeout` is a context
deadline; `MaxSteps`, `MaxCallDepth`, `MaxOutputBytes` and `MaxBytes` are
enforced by `interp` and by the allocation choke point of package `value`;
`MaxFigures` and `MaxPlotPoints` by the plotting built-ins; `MaxSVGBytes` by
the facade when a figure is rendered (a guard writer that also polls the
context).

**Disk access.** The load path (`stdlib.Resolver`) only contains what the
host configured. The path built-ins live in the facade (pathfuncs.go):
`addpath`, `genpath`, `source` and `run` resolve names inside the resolver's
file systems first and reach the host file system only below the
`WithScriptPathAccess` roots, after resolving symbolic links.

**Determinism.** Fixed default random seed, no clock-derived output from the
library, ordered struct fields and sorted `containers.Map` keys, stable SVG.
`TestDeterminism` (root) and the golden test of `examples/notebook` guard it.

**Stability.** `Interp()`, `Resolver()`, `WithResolver`, `Figure.Model()` and
the aliases `Value`, `Call`, `Frame` expose implementation packages; they
are documented as advanced and outside the compatibility promise.

## Testing strategy

1. **Unit tests** per package: lexer token tables, parser tree dumps, value
   indexing/operator sweeps, display tables, built-in snippet tables, plot
   model and SVG structure, root API examples.
2. **Conformance corpus** (`go test ./internal/conformance`): each
   `testdata/conformance/<area>/<name>.m` is run and compared with
   `<name>.golden`. Goldens are generated by a real Octave (currently 11.3)
   with `tools/oracle.sh update` and never written by hand; scripts without a
   golden are reported as pending, not failed. The first corpus is verified;
   the `*2/` areas wait for their oracle run (see the corpus README).
3. **Display oracle**: `display/testdata/oracle_cases.m` is generated from the
   display test tables; its output under real Octave is stored
   (`oracle_actual_octave11.3.txt`) and `TestOracleFiles` checks the tables
   against that truth.
4. **Backend cross-checks** (`linalg/backend_test.go`): every real kernel runs
   on gonum and on the native code and the results are compared, including
   non-finite input, bad input and extreme scales; residual checks
   (`||A*x-b||`, `||Q'Q-I||`) on random matrices.
5. **Fuzzing**: `FuzzLexer`, `FuzzParser`, `FuzzClassify` (no panics, spans in
   range, tokens tile the input, lexer state survives Save/Restore).
6. **Parse corpus**: every script under `testdata/parse` and
   `testdata/conformance` must parse cleanly (`TestParseScripts`).
7. **Coverage tooling**: `tools/usage` parses a tree of `.m` files and ranks
   called-but-missing functions, to prioritise built-in work.
