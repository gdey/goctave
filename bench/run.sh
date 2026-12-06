#!/usr/bin/env bash
# Builds bench natively and for wasip1, runs every script both ways and
# prints the times and the wasm/native ratio.
#
#   bench/run.sh [script...]
#
# WASM_RUNNER is the command that runs a wasip1 module with arguments
# (default: "wazero run", the wazero CLI; install it with
# `go install github.com/tetratelabs/wazero/cmd/wazero@v1.12.0`). It must
# give the module a real monotonic clock for the "timeout" script.
set -euo pipefail
cd "$(dirname "$0")"
runner=${WASM_RUNNER:-wazero run}
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
go build -o "$out/bench" .
GOOS=wasip1 GOARCH=wasm go build -o "$out/bench.wasm" .
names=("$@")
if [ ${#names[@]} -eq 0 ]; then
	mapfile -t names < <("$out/bench" -list)
fi
printf '%-8s %12s %12s %8s  %s\n' script native_ms wasm_ms ratio status
status=0
for name in "${names[@]}"; do
	n=$("$out/bench" "$name" || true)
	w=$($runner "$out/bench.wasm" "$name" 2>/dev/null | grep -E "^$name " || true)
	nms=$(awk '{print $2}' <<<"$n")
	wms=$(awk '{print $2}' <<<"$w")
	st=$(cut -c21- <<<"$w")
	[ -z "$w" ] && st="FAIL wasm run produced no result"
	ratio=$(awk -v a="$nms" -v b="$wms" 'BEGIN { if (a > 0 && b > 0) printf "%.1fx", b / a; else print "-" }')
	printf '%-8s %12s %12s %8s  %s\n' "$name" "${nms:--}" "${wms:--}" "$ratio" "native: $(cut -c21- <<<"$n"); wasm: $st"
	case "$n$st" in *FAIL*) status=1 ;; esac
done
exit $status
