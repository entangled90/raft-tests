#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-m7-oracle.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
mkdir -p "$WORK/reference"
cp -a "$REF/." "$WORK/reference/"
rm -rf "$WORK/reference/.git"
cp "$ROOT/scripts/oracle/m4/overlay/raft/oracle_overlay.go" "$WORK/reference/oracle_m4_overlay.go"
cp "$ROOT/scripts/oracle/m4/overlay/raft/oracle_seeded.go" "$WORK/reference/oracle_m4_seeded.go"
cp "$ROOT/scripts/oracle/m5/overlay/tracker/oracle_overlay.go" "$WORK/reference/tracker/oracle_overlay.go"
cp "$ROOT/scripts/oracle/m6/overlay/raft/oracle_overlay.go" "$WORK/reference/oracle_m6_overlay.go"
cp "$ROOT/scripts/oracle/m7/overlay/raft/oracle_overlay.go" "$WORK/reference/oracle_m7_overlay.go"
mkdir -p "$WORK/reference/cmd/m7oracle"
cp "$ROOT/scripts/oracle/m7/overlay/cmd/m7oracle/main.go" "$WORK/reference/cmd/m7oracle/main.go"
(cd "$WORK/reference" && go build -o "$WORK/go-m7-oracle" ./cmd/m7oracle)
(cd "$ROOT" && blood build raft.m7_oracle.main -o "$WORK/blood-m7-oracle")
(cd "$ROOT" && blood build raft.interaction_oracle.main -o "$WORK/blood-interaction-oracle")

operation_count=0
line_count=0
for scenario in sync messages confchange async; do
    case "$scenario" in
        sync) expected_operations=26 ;;
        messages) expected_operations=22 ;;
        confchange) expected_operations=33 ;;
        async) expected_operations=20 ;;
    esac
    fixture="$ROOT/scripts/oracle/m7/testdata/$scenario.scenario"
    for run in 1 2; do
        "$WORK/go-m7-oracle" differential "$fixture" > "$WORK/go-$scenario-$run.out" 2> "$WORK/go-$scenario-$run.err"
        (cd "$ROOT" && "$WORK/blood-m7-oracle" differential "$fixture") > "$WORK/blood-$scenario-$run.out" 2> "$WORK/blood-$scenario-$run.err"
        [[ ! -s "$WORK/go-$scenario-$run.err" ]]
        [[ ! -s "$WORK/blood-$scenario-$run.err" ]]
    done
    cmp "$WORK/go-$scenario-1.out" "$WORK/go-$scenario-2.out"
    cmp "$WORK/blood-$scenario-1.out" "$WORK/blood-$scenario-2.out"
    diff -u "$WORK/go-$scenario-1.out" "$WORK/blood-$scenario-1.out"
    operations=$(grep -c '^op=' "$WORK/go-$scenario-1.out" || true)
    [[ $operations -eq $expected_operations ]]
    lines=$(wc -l < "$WORK/go-$scenario-1.out")
    operation_count=$((operation_count + operations))
    line_count=$((line_count + lines))
    printf 'M7 %s differential outputs match and are repeatable (%d operations, %d lines)\n' "$scenario" "$operations" "$lines"
done
[[ $operation_count -eq 101 ]]
[[ $line_count -eq 255 ]]
printf 'M7 differential passed: %d operations, %d lines\n' "$operation_count" "$line_count"

for scenario in sync-start sync-api async-storage; do
    for run in 1 2; do
        (cd "$ROOT" && "$WORK/blood-m7-oracle" "$scenario") > "$WORK/blood-$scenario-$run.out" 2> "$WORK/blood-$scenario-$run.err"
        [[ ! -s "$WORK/blood-$scenario-$run.err" ]]
    done
    cmp "$WORK/blood-$scenario-1.out" "$WORK/blood-$scenario-2.out"
done

for run in 1 2; do
    (cd "$ROOT" && "$WORK/blood-interaction-oracle" all) > "$WORK/interaction-$run.out" 2> "$WORK/interaction-$run.err"
    [[ ! -s "$WORK/interaction-$run.err" ]]
done
cmp "$WORK/interaction-1.out" "$WORK/interaction-2.out"
[[ $(wc -l < "$WORK/interaction-1.out") -eq 28 ]]
awk '
    {
        for (i = 1; i <= NF; i++) {
            split($i, pair, "=")
            if (pair[1] == "cases") cases += pair[2]
            if (pair[1] == "behavioral-lines") behavioral += pair[2]
            if (pair[1] == "logger-lines") logger += pair[2]
            if (pair[1] == "read-state-lines") read_states += pair[2]
        }
    }
    END {
        if (cases != 558 || behavioral != 3979 || logger != 605 || read_states != 0) {
            printf "unexpected totals: cases=%d behavioral=%d logger=%d read-states=%d\n", cases, behavioral, logger, read_states > "/dev/stderr"
            exit 1
        }
        printf "M7 interaction replay passed: 28 fixtures, %d commands, %d behavioral lines, %d logger lines excluded, %d ReadState lines\n", cases, behavioral, logger, read_states
    }
' "$WORK/interaction-1.out"

if ! (cd "$REF" && go test . -run '^TestInteraction$' -count=1 -v) > "$WORK/go-interaction.out" 2> "$WORK/go-interaction.err"; then
    cat "$WORK/go-interaction.out" "$WORK/go-interaction.err" >&2
    exit 1
fi
[[ -z $(git -C "$REF" status --porcelain) ]]
printf 'M7 pinned Go TestInteraction passed; reference verified and unchanged\n'
