#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
OVERLAY="$ROOT/scripts/oracle/m5/overlay"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-m5-oracle.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
mkdir -p "$WORK/reference"
cp -a "$REF/." "$WORK/reference/"
cp "$OVERLAY/tracker/oracle_overlay.go" "$WORK/reference/tracker/oracle_overlay.go"
mkdir -p "$WORK/reference/cmd/m5oracle"
cp "$OVERLAY/cmd/m5oracle/main.go" "$WORK/reference/cmd/m5oracle/main.go"
(cd "$WORK/reference" && go build -o "$WORK/go-oracle" ./cmd/m5oracle)
(cd "$ROOT" && blood build raft.m5_oracle.main -o "$WORK/blood-oracle")

operation_count=0
line_count=0
for run in 1 2; do
    "$WORK/go-oracle" seeded > "$WORK/go-seeded-$run.out" 2> "$WORK/go-seeded-$run.err"
    "$WORK/blood-oracle" seeded > "$WORK/blood-seeded-$run.out" 2> "$WORK/blood-seeded-$run.err"
    [[ ! -s "$WORK/go-seeded-$run.err" ]]
    [[ ! -s "$WORK/blood-seeded-$run.err" ]]
done
cmp "$WORK/go-seeded-1.out" "$WORK/go-seeded-2.out"
cmp "$WORK/blood-seeded-1.out" "$WORK/blood-seeded-2.out"
diff -u "$WORK/go-seeded-1.out" "$WORK/blood-seeded-1.out"
operations=$(grep -c '^op=' "$WORK/go-seeded-1.out" || true)
lines=$(wc -l < "$WORK/go-seeded-1.out")
operation_count=$((operation_count + operations))
line_count=$((line_count + lines))
printf 'M5 seeded oracle outputs match and are repeatable (%d operations, %d lines)\n' "$operations" "$lines"

fixtures=(
    joint_autoleave
    joint_idempotency
    joint_learners_next
    joint_safety
    simple_idempotency
    simple_promote_demote
    simple_safety
    update
    zero
)
for name in "${fixtures[@]}"; do
    fixture="$REF/confchange/testdata/$name.txt"
    for run in 1 2; do
        "$WORK/go-oracle" fixture "$name" "$fixture" > "$WORK/go-$name-$run.out" 2> "$WORK/go-$name-$run.err"
        "$WORK/blood-oracle" fixture "$name" "$fixture" > "$WORK/blood-$name-$run.out" 2> "$WORK/blood-$name-$run.err"
        [[ ! -s "$WORK/go-$name-$run.err" ]]
        [[ ! -s "$WORK/blood-$name-$run.err" ]]
    done
    cmp "$WORK/go-$name-1.out" "$WORK/go-$name-2.out"
    cmp "$WORK/blood-$name-1.out" "$WORK/blood-$name-2.out"
    diff -u "$WORK/go-$name-1.out" "$WORK/blood-$name-1.out"
    operations=$(grep -c '^op=' "$WORK/go-$name-1.out" || true)
    lines=$(wc -l < "$WORK/go-$name-1.out")
    operation_count=$((operation_count + operations))
    line_count=$((line_count + lines))
    printf 'M5 %s oracle outputs match and are repeatable (%d operations, %d lines)\n' "$name" "$operations" "$lines"
done

invalid_fixtures=(
    malformed-autoleave
    unknown-argument
    duplicate-autoleave
    unexpected-simple-argument
)
for name in "${invalid_fixtures[@]}"; do
    fixture="$ROOT/scripts/oracle/m5/testdata/invalid/$name.txt"
    for run in 1 2; do
        if "$WORK/go-oracle" fixture "$name" "$fixture" > "$WORK/go-invalid-$name-$run.out" 2> "$WORK/go-invalid-$name-$run.err"; then
            printf 'Go accepted malformed directive fixture %s\n' "$name" >&2
            exit 1
        fi
        if "$WORK/blood-oracle" fixture "$name" "$fixture" > "$WORK/blood-invalid-$name-$run.out" 2> "$WORK/blood-invalid-$name-$run.err"; then
            printf 'Blood accepted malformed directive fixture %s\n' "$name" >&2
            exit 1
        fi
        [[ ! -s "$WORK/go-invalid-$name-$run.out" ]]
        [[ ! -s "$WORK/blood-invalid-$name-$run.out" ]]
        [[ -s "$WORK/go-invalid-$name-$run.err" ]]
        [[ -s "$WORK/blood-invalid-$name-$run.err" ]]
    done
    cmp "$WORK/go-invalid-$name-1.err" "$WORK/go-invalid-$name-2.err"
    cmp "$WORK/blood-invalid-$name-1.err" "$WORK/blood-invalid-$name-2.err"
done
printf 'M5 malformed directives rejected by both drivers (%d cases)\n' "${#invalid_fixtures[@]}"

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
printf 'M5 differential passed: %d operations, %d lines; pinned reference verified and unchanged\n' "$operation_count" "$line_count"
