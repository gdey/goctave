# Implementation plan

"Conformance" means the golden-file suite in `testdata/conformance`, run by
`go test ./internal/conformance`. See `docs/ARCHITECTURE.md` for the design.

## Milestones

- **M0 - Scaffold: done.** Module, package layout, clean-room policy
  (CONTRIBUTING.md); `go build ./...` and `go vet ./...` are clean.
- **M1 - Front end: done.** `token`, `lexer`, `ast`, `parser`, `highlight`
  with token-table, tree-dump and recovery tests; every script under
  `testdata/` parses without diagnostics; lexer, parser and highlighter are
  fuzzed.
- **M2 - Values and kernels: done.** `value` (all classes, indexing,
  operators, concatenation, conversions, complex, ownership protocol) and
  `linalg` (LU, QR, Cholesky, eig, SVD, Schur, matrix functions) with gonum
  as the default real backend and the native kernels as cross-checked
  fallback.
- **M3 - Interpreter core and display: done.** `interp` (statements, calls,
  handles, cs-lists, globals, errors with traces, warnings, limits,
  cancellation) and `display` (all value layouts, printf family, num2str,
  mat2str), verified against Octave 11.3 by the display oracle.
- **M4 - Built-in breadth: done.** Families `core`, `math`, `arr`, `str`,
  `cs`, `la`, `plt`, `map` (see `builtin/NAMES.md`), including regexp,
  cellfun/arrayfun, validation, polynomials, quadrature, ODE and optimisation
  routines, and `containers.Map`.
- **M5 - Plotting: done.** `plot` object model with line specs and
  `set`/`get` properties, 2-D chart types, `plot/svg` renderer; `print` and
  `saveas` are handed to the host as `builtin.PlotPrintRequest`.
- **M6 - Embedding: done.** Root API (`New` + options, `Eval*` returning
  `*Result` with output, figures, events and diagnostics, `Set`/`Get`/`Call`,
  `Register`/`RegisterFunc`, highlighting helpers), `cmd/goctave` (run, REPL,
  highlight, SVG output), `stdlib.Resolver` (directories, `fs.FS`, `private/`,
  `+pkg`), `examples/embed`.
- **M7 - Hardening: in progress.** Independent review rounds, fuzzing, limit
  tests (runaway loops, deep recursion, output floods) and backend
  cross-checks exist; open items are the second-corpus oracle run and the
  "After v0.1" list.

## Where a person is needed

1. **Oracle run for corpus 2.** The first corpus (areas without a `2` suffix)
   was regenerated with GNU Octave 11.3 through `tools/oracle.sh update` and
   passes. The second corpus (`builtins2`, `display2`, `errors2`,
   `programs2`, `semantics2`) and a few fixed scripts in `strings` and
   `programs` have no goldens yet: run `tools/oracle.sh update` on a machine
   with Octave, commit the goldens, and report the scripts that then fail.
   The `containers.Map` scripts in `builtins2` will settle the messages marked
   UNVERIFIED in `value/map.go`.
2. **Embedding trial.** Wire the root API into the real application and
   report what is awkward or missing (event ordering, figure snapshots,
   limits, error positions).
3. **Octave `.m` library trial.** Point `WithLoadPathRecursive` (or
   `GOCTAVE_PATH`) at a copy of Octave's `scripts/` directory, run real
   programs, and run `tools/usage` over the tree to rank the built-ins the
   library still needs.
4. **Decisions.** Licence for this module; minimum Go version; whether gonum
   stays the default backend (`linalg.UseBackend`).

## After v0.1 (issue-driven)

- Memory limit (`Limits` bounds steps, call depth, output and time only).
- Lazy ranges (ranges are materialised; only the display mark is kept).
- Sparse matrices.
- `classdef` (parsed, rejected at run time) and other handle classes beyond
  the built-in `containers.Map`.
- 3-D plots; `sgtitle`, `plotyy`; PNG rendering.
- File I/O (`load`/`save`/`fopen`/`fprintf(fid)`) behind a host-controlled
  file system.
- Complex SVD and Cholesky kernels (and what depends on them: complex `pinv`,
  `rank`, `null`, `orth`).
- Performance work: fewer allocations in the evaluator, a bytecode VM if
  profiles justify it.
