#!/bin/sh
# go test -exec helper: runs a wasip1 test binary with the wazero CLI, the
# file system mounted and the working directory passed on, so tests that
# read testdata work:
#
#   GOOS=wasip1 GOARCH=wasm go test -exec "$PWD/bench/wazero-exec.sh" ./...
#
# WAZERO is the wazero command (default: wazero on PATH).
exec ${WAZERO:-wazero} run -mount=/:/ -env=PWD="$PWD" "$@"
