#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
DATA="$ROOT/scripts/oracle/quorum/testdata"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-m2-oracle.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
go build -o "$WORK/generator" "$ROOT/scripts/oracle/quorum/generator/main.go"
"$WORK/generator" "$WORK/generated" > "$WORK/generator.out"
cmp "$DATA/exhaustive.txt" "$WORK/generated/exhaustive.txt"
cmp "$DATA/seeded.txt" "$WORK/generated/seeded.txt"
(cd "$ROOT/scripts/oracle/quorum/go" && go build -o "$WORK/go-oracle" .)
(cd "$ROOT" && blood build raft.quorum_oracle.main -o "$WORK/blood-oracle")

fixtures=(
    "$REF/quorum/testdata/majority_commit.txt"
    "$REF/quorum/testdata/majority_vote.txt"
    "$REF/quorum/testdata/joint_commit.txt"
    "$REF/quorum/testdata/joint_vote.txt"
    "$DATA/exhaustive.txt"
    "$DATA/seeded.txt"
)
case_count=$(cat "${fixtures[@]}" | grep -cE '^(committed|committed-any|vote|string)( |$)')
line_count=0
for fixture in "${fixtures[@]}"; do
    name=$(basename "$fixture" .txt)
    for run in 1 2; do
        "$WORK/go-oracle" "$fixture" > "$WORK/go-$name-$run.out"
        "$WORK/blood-oracle" "$fixture" > "$WORK/blood-$name-$run.out"
    done
    cmp "$WORK/go-$name-1.out" "$WORK/go-$name-2.out"
    cmp "$WORK/blood-$name-1.out" "$WORK/blood-$name-2.out"
    diff -u "$WORK/go-$name-1.out" "$WORK/blood-$name-1.out"
    lines=$(wc -l < "$WORK/go-$name-1.out")
    line_count=$((line_count + lines))
    printf 'M2 %s oracle outputs match and are repeatable (%s lines)\n' "$name" "$lines"
done

invalid_count=0
for fixture in "$DATA"/invalid/*.txt; do
    name=$(basename "$fixture" .txt)
    for run in 1 2; do
        if "$WORK/go-oracle" "$fixture" > "$WORK/go-invalid-$name-$run.out" 2> "$WORK/go-invalid-$name-$run.err"; then
            printf 'Go accepted invalid fixture: %s\n' "$name" >&2
            exit 1
        fi
        if "$WORK/blood-oracle" "$fixture" > "$WORK/blood-invalid-$name-$run.out" 2> "$WORK/blood-invalid-$name-$run.err"; then
            printf 'Blood accepted invalid fixture: %s\n' "$name" >&2
            exit 1
        fi
        [[ ! -s "$WORK/go-invalid-$name-$run.out" ]]
        [[ ! -s "$WORK/blood-invalid-$name-$run.out" ]]
    done
    cmp "$WORK/go-invalid-$name-1.err" "$WORK/go-invalid-$name-2.err"
    cmp "$WORK/blood-invalid-$name-1.err" "$WORK/blood-invalid-$name-2.err"
    invalid_count=$((invalid_count + 1))
done

[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
printf 'M2 quorum differential passed: %d cases, %d lines, %d invalid inputs rejected by both; generator and pinned reference verified\n' \
    "$case_count" "$line_count" "$invalid_count"
