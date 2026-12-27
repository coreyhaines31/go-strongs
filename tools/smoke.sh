#!/bin/sh
# Smoke-test a built strongs binary against the bundled data.
# usage: tools/smoke.sh [path/to/strongs]   (run from the repository root;
#        build the binary first with: go build -o bin/strongs ./cmd/strongs)
set -eu

bin=${1:-bin/strongs}
case $bin in */*) bin=$(cd "$(dirname "$bin")" && pwd)/$(basename "$bin") ;; esac
fail() { echo "smoke: $*" >&2; exit 1; }

expect_status() {
  want=$1
  shift
  set +e
  "$bin" "$@" >/dev/null 2>&1
  got=$?
  set -e
  [ "$got" -eq "$want" ] || fail "strongs $* exited $got, expected $want"
}

"$bin" H430 | grep -qF "H430  'elohiym" || fail "H430 text output"
"$bin" G26 --json | grep -qF '"number":"G26","padded":"G0026","language":"greek","lemma":"ἀγάπη"' || fail "G26 JSON output"
"$bin" --greek 3056 | grep -qF 'λόγος' || fail "bare number with --greek"
"$bin" search agape | grep -qF 'G26' || fail "search"
"$bin" --help | grep -qF 'usage: strongs' || fail "--help"

expect_status 0 H1 g0026 H8674 G5624
expect_status 1 H9999
expect_status 1 G3203
expect_status 2 X1
expect_status 2 430
expect_status 2
expect_status 2 --bogus
expect_status 3 --data /nonexistent H1

# $STRONGS_DATA is read when --data is not given.
data=$(cd data && pwd)
(cd / && STRONGS_DATA="$data" "$bin" H1 >/dev/null) || fail "STRONGS_DATA"

echo "smoke: ok"
