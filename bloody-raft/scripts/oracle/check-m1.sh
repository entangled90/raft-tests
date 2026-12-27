#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-m1-oracle.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
(cd "$ROOT" && blood build raft.m1_oracle.main -o "$WORK/blood-oracle")
mkdir -p "$WORK/raft"
cp -a "$REF/." "$WORK/raft/"
rm -rf "$WORK/raft/.git"
cp "$ROOT/scripts/oracle/overlay/raft/oracle_overlay.go" "$WORK/raft/oracle_overlay.go"
mkdir -p "$WORK/raft/cmd/oracleoverlay"
cp "$ROOT/scripts/oracle/overlay/cmd/oracleoverlay/main.go" "$WORK/raft/cmd/oracleoverlay/main.go"
(cd "$WORK/raft" && go build -o "$WORK/go-oracle" ./cmd/oracleoverlay)

for scenario in core boundaries; do
    for run in 1 2; do
        "$WORK/go-oracle" m1 "$scenario" > "$WORK/go-$scenario-$run.out"
        "$WORK/blood-oracle" "$scenario" > "$WORK/blood-$scenario-$run.out"
    done
    cmp "$WORK/go-$scenario-1.out" "$WORK/go-$scenario-2.out"
    cmp "$WORK/blood-$scenario-1.out" "$WORK/blood-$scenario-2.out"
    diff -u "$ROOT/scripts/oracle/testdata/m1-$scenario.expected" "$WORK/go-$scenario-1.out"
    diff -u "$WORK/go-$scenario-1.out" "$WORK/blood-$scenario-1.out"
    lines=$(wc -l < "$WORK/go-$scenario-1.out")
    printf 'M1 %s oracle outputs match and are repeatable (%s lines)\n' "$scenario" "$lines"
done

[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
printf 'Pinned Go reference remained unchanged\n'
