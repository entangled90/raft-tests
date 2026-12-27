#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
OVERLAY="$ROOT/scripts/oracle/m6/overlay"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-m6-oracle.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
mkdir -p "$WORK/reference"
cp -a "$REF/." "$WORK/reference/"
cp "$ROOT/scripts/oracle/m4/overlay/raft/oracle_overlay.go" "$WORK/reference/oracle_m4_overlay.go"
cp "$ROOT/scripts/oracle/m4/overlay/raft/oracle_seeded.go" "$WORK/reference/oracle_m4_seeded.go"
cp "$ROOT/scripts/oracle/m5/overlay/tracker/oracle_overlay.go" "$WORK/reference/tracker/oracle_overlay.go"
cp "$OVERLAY/raft/oracle_overlay.go" "$WORK/reference/oracle_m6_overlay.go"
mkdir -p "$WORK/reference/cmd/m6oracle"
cp "$OVERLAY/cmd/m6oracle/main.go" "$WORK/reference/cmd/m6oracle/main.go"
(cd "$WORK/reference" && go build -o "$WORK/go-oracle" ./cmd/m6oracle)
(cd "$ROOT" && blood build raft.m6_oracle.main -o "$WORK/blood-oracle")

operation_count=0
line_count=0
for scenario in single prevote cluster errors multi flow transfer membership snapshot read terms random; do
    for run in 1 2; do
        "$WORK/go-oracle" "$scenario" > "$WORK/go-$scenario-$run.out" 2> "$WORK/go-$scenario-$run.err"
        "$WORK/blood-oracle" "$scenario" > "$WORK/blood-$scenario-$run.out" 2> "$WORK/blood-$scenario-$run.err"
        [[ ! -s "$WORK/go-$scenario-$run.err" ]]
        [[ ! -s "$WORK/blood-$scenario-$run.err" ]]
    done
    cmp "$WORK/go-$scenario-1.out" "$WORK/go-$scenario-2.out"
    cmp "$WORK/blood-$scenario-1.out" "$WORK/blood-$scenario-2.out"
    diff -u "$WORK/go-$scenario-1.out" "$WORK/blood-$scenario-1.out"
    operations=$(grep -c '^op=' "$WORK/go-$scenario-1.out" || true)
    lines=$(wc -l < "$WORK/go-$scenario-1.out")
    operation_count=$((operation_count + operations))
    line_count=$((line_count + lines))
    printf 'M6 %s oracle outputs match and are repeatable (%d operations, %d lines)\n' "$scenario" "$operations" "$lines"
done

for run in 1 2; do
    if "$WORK/go-oracle" unknown > "$WORK/go-unknown-$run.out" 2> "$WORK/go-unknown-$run.err"; then
        printf 'Go accepted an unknown scenario\n' >&2
        exit 1
    fi
    if "$WORK/blood-oracle" unknown > "$WORK/blood-unknown-$run.out" 2> "$WORK/blood-unknown-$run.err"; then
        printf 'Blood accepted an unknown scenario\n' >&2
        exit 1
    fi
    [[ ! -s "$WORK/go-unknown-$run.out" ]]
    [[ ! -s "$WORK/blood-unknown-$run.out" ]]
done
cmp "$WORK/go-unknown-1.err" "$WORK/go-unknown-2.err"
cmp "$WORK/blood-unknown-1.err" "$WORK/blood-unknown-2.err"

[[ -z $(git -C "$REF" status --porcelain) ]]
printf 'M6 differential passed: %d operations, %d lines; pinned reference verified and unchanged\n' "$operation_count" "$line_count"
