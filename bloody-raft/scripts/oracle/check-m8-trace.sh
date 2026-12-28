#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-m8-trace.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
mkdir -p "$WORK/reference"
cp -a "$REF/." "$WORK/reference/"
rm -rf "$WORK/reference/.git"
cp "$ROOT/scripts/oracle/m8/overlay/raft/oracle_overlay.go" "$WORK/reference/oracle_m8_overlay.go"
cp "$ROOT/scripts/oracle/m8/overlay/raft/execution_overlay.go" "$WORK/reference/oracle_m8_execution_overlay.go"
mkdir -p "$WORK/reference/cmd/traceoracle"
cp "$ROOT/scripts/oracle/m8/overlay/cmd/traceoracle/main.go" "$WORK/reference/cmd/traceoracle/main.go"
(cd "$WORK/reference" && go build -tags=with_tla -o "$WORK/go-trace-oracle" ./cmd/traceoracle)
(cd "$ROOT" && blood build raft.trace_oracle.main -o "$WORK/blood-trace-oracle")
(cd "$ROOT" && blood build raft.trace_execution.main -o "$WORK/blood-trace-execution")

line_count=0
for scenario in names core; do
    case "$scenario" in
        names) expected_lines=19 ;;
        core) expected_lines=6 ;;
    esac
    for run in 1 2; do
        "$WORK/go-trace-oracle" "$scenario" > "$WORK/go-$scenario-$run.out" 2> "$WORK/go-$scenario-$run.err"
        (cd "$ROOT" && "$WORK/blood-trace-oracle" "$scenario") > "$WORK/blood-$scenario-$run.out" 2> "$WORK/blood-$scenario-$run.err"
        [[ ! -s "$WORK/go-$scenario-$run.err" ]]
        [[ ! -s "$WORK/blood-$scenario-$run.err" ]]
    done
    cmp "$WORK/go-$scenario-1.out" "$WORK/go-$scenario-2.out"
    cmp "$WORK/blood-$scenario-1.out" "$WORK/blood-$scenario-2.out"
    diff -u "$WORK/go-$scenario-1.out" "$WORK/blood-$scenario-1.out"
    lines=$(wc -l < "$WORK/go-$scenario-1.out")
    [[ $lines -eq $expected_lines ]]
    line_count=$((line_count + lines))
    printf 'M8 %s trace outputs match and are repeatable (%d NDJSON lines)\n' "$scenario" "$lines"
done
[[ $line_count -eq 25 ]]

for run in 1 2; do
    "$WORK/go-trace-oracle" single > "$WORK/go-single-$run.out" 2> "$WORK/go-single-$run.err"
    (cd "$ROOT" && "$WORK/blood-trace-execution" single) > "$WORK/blood-single-$run.out" 2> "$WORK/blood-single-$run.err"
    [[ ! -s "$WORK/go-single-$run.err" ]]
    [[ ! -s "$WORK/blood-single-$run.err" ]]
done
cmp "$WORK/go-single-1.out" "$WORK/go-single-2.out"
cmp "$WORK/blood-single-1.out" "$WORK/blood-single-2.out"
diff -u "$WORK/go-single-1.out" "$WORK/blood-single-1.out"
[[ $(wc -l < "$WORK/go-single-1.out") -eq 19 ]]
printf 'M8 single execution trace outputs match and are repeatable (19 NDJSON lines)\n'

for run in 1 2; do
    "$WORK/go-trace-oracle" cluster > "$WORK/go-cluster-$run.out" 2> "$WORK/go-cluster-$run.err"
    (cd "$ROOT" && "$WORK/blood-trace-execution" cluster) > "$WORK/blood-cluster-$run.out" 2> "$WORK/blood-cluster-$run.err"
    [[ ! -s "$WORK/go-cluster-$run.err" ]]
    [[ ! -s "$WORK/blood-cluster-$run.err" ]]
done
cmp "$WORK/go-cluster-1.out" "$WORK/go-cluster-2.out"
cmp "$WORK/blood-cluster-1.out" "$WORK/blood-cluster-2.out"
diff -u "$WORK/go-cluster-1.out" "$WORK/blood-cluster-1.out"
[[ $(wc -l < "$WORK/go-cluster-1.out") -eq 42 ]]
printf 'M8 cluster execution trace outputs match and are repeatable (42 NDJSON lines)\n'

for run in 1 2; do
    "$WORK/go-trace-oracle" confchange > "$WORK/go-confchange-$run.out" 2> "$WORK/go-confchange-$run.err"
    (cd "$ROOT" && "$WORK/blood-trace-execution" confchange) > "$WORK/blood-confchange-$run.out" 2> "$WORK/blood-confchange-$run.err"
    [[ ! -s "$WORK/go-confchange-$run.err" ]]
    [[ ! -s "$WORK/blood-confchange-$run.err" ]]
done
cmp "$WORK/go-confchange-1.out" "$WORK/go-confchange-2.out"
cmp "$WORK/blood-confchange-1.out" "$WORK/blood-confchange-2.out"
diff -u "$WORK/go-confchange-1.out" "$WORK/blood-confchange-1.out"
[[ $(wc -l < "$WORK/go-confchange-1.out") -eq 23 ]]
printf 'M8 confchange execution trace outputs match and are repeatable (23 NDJSON lines)\n'

for driver in go blood; do
    if [[ $driver == go ]]; then
        if "$WORK/go-trace-oracle" unknown > "$WORK/$driver-unknown.out" 2> "$WORK/$driver-unknown.err"; then
            exit 1
        fi
    else
        if (cd "$ROOT" && "$WORK/blood-trace-oracle" unknown) > "$WORK/$driver-unknown.out" 2> "$WORK/$driver-unknown.err"; then
            exit 1
        fi
    fi
    [[ ! -s "$WORK/$driver-unknown.out" ]]
    [[ -s "$WORK/$driver-unknown.err" ]]
done

if ! (cd "$REF" && go test -tags=with_tla . -count=1) > "$WORK/go-test.out" 2> "$WORK/go-test.err"; then
    cat "$WORK/go-test.out" "$WORK/go-test.err" >&2
    exit 1
fi
[[ -z $(git -C "$REF" status --porcelain) ]]
printf 'M8 trace checks passed: %d schema lines plus 19 single-node, 42 cluster, and 23 confchange execution lines; unknown scenarios rejected; pinned Go with_tla tests passed; reference verified and unchanged\n' "$line_count"
