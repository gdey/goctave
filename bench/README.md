# bench

Times goctave on a fixed set of Octave scripts, natively and as
WebAssembly, so that each change can be measured. Each script runs in a
fresh interpreter through `RunBlock` with PNG figures, as a notebook host
would.

```
bench/run.sh               # every script, native and wasm, with ratios
bench/run.sh loop20k plot  # some scripts
go run ./bench -list       # the scripts
go run ./bench loop2m      # native only
```

`run.sh` runs the wasm build with `$WASM_RUNNER` (default `wazero run`, the
wazero CLI: `go install github.com/tetratelabs/wazero/cmd/wazero@v1.12.0`).
The runner must give the module a real monotonic clock, or the `timeout`
script fails: it checks that a busy loop stops at a 2 s block timeout and
keeps the workspace. Output, with the ratio wasm/native:

```
script      native_ms      wasm_ms    ratio  status
funcs            62.4        860.5    13.8x  native: ok; wasm: ok
...
```

| Script | What it runs |
|---|---|
| `small` | a few assignments and a 4x2 matrix shown |
| `loop20k`, `loop2m` | `s = s + mod(i, 7)` 20,000 and 2,000,000 times |
| `funcs` | `fib(22)` as a recursive user function |
| `matrix` | `rand(400)` twice, `A*B`, `A \ b`, `det`, `norm` |
| `rand` | `rand(400)` and `rand(400, 1)` (the setup of `solve`) |
| `solve` | `A \ b` for a 400x400 `A` |
| `linalg` | `svd`, `eig`, `qr` of a 300x300 matrix |
| `plot` | two 2,000-point plots with labels, rendered to PNG |
| `timeout` | a busy loop under a 2 s block timeout |

Numbers on a 2-core x86-64 container, Go 1.27, wazero 1.12 with its
optimizing compiler, best of three runs (December 2026). The machine is
noisy: repeated runs vary by 10 to 30%.

| Script | Native | wasm | Ratio |
|---|---|---|---|
| small | 0.2 ms | 0.7 ms | |
| loop20k | 1.5 ms | 24 ms | 16x |
| loop2m | 135 to 200 ms | 2.4 s | 12 to 18x |
| funcs | 10 to 13 ms | 171 ms | 13 to 17x |
| rand | 1.5 ms | 15 ms | |
| solve | 16 ms | 52 ms | 3x |
| matrix | 83 ms | 459 ms | 6x |
| linalg | 74 ms | 581 ms | 8x |
| plot | 75 ms | 396 ms | 5x |
| timeout | 2.00 s | 2.00 s | |

Scalar loops are compiled (interp/compile.go): `loop2m` went from 13.6 s to
2.5 s under wasm and from 0.98 s to 0.13 s natively, so its ratio stays near
the floor below even though both got faster; `funcs` from 378 to 254 ms.

For scale, plain Go code (no goctave) on the same machine runs 7.6x slower
under wazero for function calls, 9.2x for interface-based tree walking,
10.3x for allocation and 9.3x for string-keyed maps: an interpreter written
in Go has a floor near 9 to 10x for interpreter-bound code. Linear algebra
does better than that because under wasm goctave replaces gonum's BLAS
kernels (Dgemm, Dgemv, Dger, Dtrsm) with blocked versions (linalg/fastblas.go); natively
on amd64 gonum's own SIMD assembly is used. gonum has no arm64 assembly, so
on Apple silicon native linear algebra is plain Go too and the wasm/native
ratio for linear algebra is likely smaller than above.
