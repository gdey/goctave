# Conformance corpus

Each `<area>/<name>.m` is an Octave script; `<name>.golden` is the exact text
a real GNU Octave prints when running it (stdout and stderr merged). Files
whose names start with `_` are helper function files, not tests.

Run with `go test ./internal/conformance`. A script without a golden is
reported as pending ("no golden file"), not as a failure.

## The rule for goldens

Write the `.m`, then run `tools/oracle.sh update` with a real Octave. **Never
write or edit a golden by hand**, and never adjust one to match goctave: if
goctave disagrees with the golden, goctave is wrong (or the script is
non-deterministic and must be fixed). `tools/oracle.sh check` diffs the
goldens against the installed Octave. The current goldens come from GNU
Octave 11.3.

`UNVERIFIED.txt` lists scripts whose golden is missing or stale
(`<path>.golden <state>: note`); remove a line once the oracle has produced
the golden.

## What the runner compares

The output of a script is compared with its golden verbatim, with two
documented exceptions:

- **Trace frames of Octave's own function files.** Many library functions
  are written in Octave code in GNU Octave, so a warning or error raised
  inside one lists a frame such as `    strcat at line 120 column 5` under
  "called from". goctave implements those functions natively: it has no such
  frame and does not invent one. The runner deletes, from the golden and from
  the actual output alike, every trace line `    NAME at line L column C`
  whose NAME is not the script itself, a function the script defines or a
  `_helper.m` of its directory, and a `warning: called from` /
  `error: called from` header that is left without frames.
- **`KNOWN_DIFFS.txt`** (`<area>/<name> : reason`) lists the scripts whose
  output is known to differ for a reason that must not be emulated (a
  last-bit difference of the C library, a value that depends on how the
  reference process was started, ...). They are still run, and are reported
  as "known diff" rather than as failures; an entry that matches its golden
  again fails the suite, so the list cannot go stale. A real defect never
  belongs there.

The runner executes every script under the limits a host would use
(steps, output bytes, memory) so that the corpus also exercises them.

## Two kinds of areas

**First corpus** - `basics`, `control`, `functions`, `indexing`, `strings`,
`cells`, `structs`, `math`, `linalg`, `display`, `programs`. Written before
an oracle was available, so the scripts are conservative:

- Output is produced with `printf`/`disp` of simple values wherever possible.
  Automatic `x = ...` display is tested only in `display/`.
- Errors are tested through `try ... catch err; disp(err.message); end`.
- Nothing writes to stderr (no warnings, no uncaught errors).

All of these have Octave-generated goldens, apart from the few scripts listed
in `UNVERIFIED.txt`.

**Second corpus** - the areas ending in `2`: `builtins2`, `display2`,
`errors2`, `programs2`, `semantics2`. These rely entirely on Octave-generated
goldens and therefore probe freely:

- unsuppressed expressions and automatic display anywhere;
- many forms per script, each wrapped in `try ... catch err,
  disp(err.message); end` so that one unsupported form does not hide the
  rest (the `*_forms.m` scripts);
- warnings may be printed (Octave writes them to stderr, which the oracle
  merges into the golden; goctave must print the same line at the same
  point).

Their goldens were produced by the oracle (GNU Octave 11.3) as well.

## Conventions for every script

- Deterministic: no `rand` without a fixed, checked property, no timings, no
  file system access. Written from scratch (clean-room rule, CONTRIBUTING.md).
- Scripts that define functions start with `1;` so Octave treats the file as
  a script; all functions are defined before their first use.
- A test file must never be named after a function (built-in or defined in
  any test of the same directory): the oracle runs each script from its own
  directory, where `sort.m` would shadow `sort`. Use names such as
  `sort_forms.m`.
- End every script with `printf("done\n");` so that no golden ends in a blank
  line (the oracle strips trailing newlines).
- No uncaught error: the interleaving of an error trace with stdout is not
  stable.
