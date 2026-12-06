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
| `linalg` | `svd`, `eig`, `qr` of a 300x300 matrix |
| `plot` | two 2,000-point plots with labels, rendered to PNG |
| `timeout` | a busy loop under a 2 s block timeout |

Numbers on a 2-core x86-64 container, Go 1.27, wazero 1.12 with its
optimizing compiler (December 2026, after the wasm changes of that month):

| Script | Native | wasm | Ratio |
|---|---|---|---|
| small | 0.2 ms | 0.9 ms | 4.5x |
| loop20k | 16 ms | 206 ms | 13x |
| loop2m | 1.7 s | 24 s | 14x |
| funcs | 62 ms | 861 ms | 14x |
| matrix | 82 ms | 1.19 s | 15x |
| linalg | 81 ms | 1.15 s | 14x |
| plot | 100 ms | 424 ms | 4x |
| timeout | 2.00 s | 2.00 s | |
