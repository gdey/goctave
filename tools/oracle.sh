#!/usr/bin/env bash
# Compare (or regenerate) conformance goldens using a real GNU Octave binary.
#
#   tools/oracle.sh check   [dir]   # diff Octave's output against *.golden
#   tools/oracle.sh update  [dir]   # overwrite *.golden with Octave's output
#
# Requires `octave` on PATH (macOS: brew install octave). Octave is only ever
# run as a black box here; see CONTRIBUTING.md for the clean-room rule.
set -u
mode="${1:-check}"
root="${2:-$(cd "$(dirname "$0")/.." && pwd)/testdata/conformance}"
octave_bin="${OCTAVE:-octave}"

if ! command -v "$octave_bin" >/dev/null 2>&1; then
  echo "octave not found on PATH (set OCTAVE=/path/to/octave)" >&2
  exit 2
fi
"$octave_bin" --version | head -1

pass=0; fail=0; failed=()
while IFS= read -r -d '' script; do
  golden="${script%.m}.golden"
  dir="$(dirname "$script")"
  # --no-gui/--norc/--quiet: no banner, no user config. Scripts run from their
  # own directory so helper function files next to them are found.
  actual="$(cd "$dir" && "$octave_bin" --no-gui --norc --quiet --no-window-system \
      --eval "more off; source('$(basename "$script")');" 2>&1)"
  if [ "$mode" = "update" ]; then
    printf '%s\n' "$actual" > "$golden"
    pass=$((pass+1))
    continue
  fi
  if [ ! -f "$golden" ]; then
    echo "MISSING $golden"; fail=$((fail+1)); failed+=("$script"); continue
  fi
  if diff -u "$golden" <(printf '%s\n' "$actual") > /tmp/goctave-oracle.diff; then
    pass=$((pass+1))
  else
    fail=$((fail+1)); failed+=("$script")
    echo "DIFF ${script#$root/}"
    sed 's/^/    /' /tmp/goctave-oracle.diff | head -40
  fi
done < <(find "$root" -name '*.m' -not -path '*/private/*' -not -name '_*' -print0 | sort -z)

echo
echo "oracle: $pass ok, $fail differ"
if [ "$fail" -gt 0 ]; then
  printf '  %s\n' "${failed[@]#$root/}"
  exit 1
fi
