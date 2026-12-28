#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
SCENARIO="$ROOT/scripts/oracle/testdata/synthetic_log_v1.scenario"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-oracle.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

(cd "$ROOT/scripts/oracle/go" && go build -o "$WORK/go-oracle" .)
(cd "$ROOT" && blood build raft.oracle_spike.main -o "$WORK/blood-oracle")
for run in 1 2; do
    "$WORK/go-oracle" "$SCENARIO" > "$WORK/go-$run.out"
    "$WORK/blood-oracle" "$SCENARIO" > "$WORK/blood-$run.out"
done
cmp "$WORK/go-1.out" "$WORK/go-2.out"
cmp "$WORK/blood-1.out" "$WORK/blood-2.out"
diff -u "$WORK/go-1.out" "$WORK/blood-1.out"
cat "$WORK/go-1.out"
printf 'synthetic oracle outputs match and are repeatable\n'
