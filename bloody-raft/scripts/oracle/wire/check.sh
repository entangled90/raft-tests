#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
DATA="$ROOT/scripts/oracle/wire/testdata"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-wire.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
cmp "$REF/raftpb/raft.proto" "$ROOT/raft/raft.proto"
(cd "$ROOT/scripts/oracle/wire/go" && go build -o "$WORK/go-oracle" .)
(cd "$ROOT" && blood build raft.wire_oracle.main -o "$WORK/blood-oracle")
GO="$WORK/go-oracle"
BLOOD="$WORK/blood-oracle"
case_count=0
edge_count=0
malformed_count=0

for run in 1 2; do
    while IFS='|' read -r name kind expected; do
        [[ -z "$name" ]] && continue
        if [[ $run == 1 ]]; then
            case_count=$((case_count + 1))
        fi
        "$GO" encode "$name" > "$WORK/go-encode"
        "$BLOOD" encode "$name" > "$WORK/blood-encode"
        printf '%s\n' "$expected" > "$WORK/expected"
        diff -u "$WORK/expected" "$WORK/go-encode"
        diff -u "$WORK/expected" "$WORK/blood-encode"
        gohex=$(cat "$WORK/go-encode")
        bloodhex=$(cat "$WORK/blood-encode")

        "$GO" roundtrip "$kind" "$gohex" > "$WORK/go-go"
        "$BLOOD" roundtrip "$kind" "$gohex" > "$WORK/blood-go"
        "$GO" roundtrip "$kind" "$bloodhex" > "$WORK/go-blood"
        "$BLOOD" roundtrip "$kind" "$bloodhex" > "$WORK/blood-blood"
        diff -u "$WORK/expected" "$WORK/go-go"
        diff -u "$WORK/expected" "$WORK/blood-go"
        diff -u "$WORK/expected" "$WORK/go-blood"
        diff -u "$WORK/expected" "$WORK/blood-blood"
    done < "$DATA/cases.psv"

    while IFS='|' read -r kind input expected; do
        [[ -z "$kind" ]] && continue
        if [[ $run == 1 ]]; then
            edge_count=$((edge_count + 1))
        fi
        "$GO" roundtrip "$kind" "$input" > "$WORK/go-edge"
        "$BLOOD" roundtrip "$kind" "$input" > "$WORK/blood-edge"
        printf '%s\n' "$expected" > "$WORK/expected"
        diff -u "$WORK/expected" "$WORK/go-edge"
        diff -u "$WORK/expected" "$WORK/blood-edge"
    done < "$DATA/edges.psv"

    while IFS='|' read -r kind input; do
        [[ -z "$kind" ]] && continue
        if [[ $run == 1 ]]; then
            malformed_count=$((malformed_count + 1))
        fi
        if "$GO" roundtrip "$kind" "$input" > "$WORK/go-malformed" 2> "$WORK/go-error"; then
            printf 'Go accepted malformed input: %s %s\n' "$kind" "$input" >&2
            exit 1
        fi
        if "$BLOOD" roundtrip "$kind" "$input" > "$WORK/blood-malformed" 2> "$WORK/blood-error"; then
            printf 'Blood accepted malformed input: %s %s\n' "$kind" "$input" >&2
            exit 1
        fi
    done < "$DATA/malformed.psv"
done

[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
printf 'Wire compatibility passed: %d cases, %d edge cases, %d malformed inputs; repeated byte-for-byte\n' \
    "$case_count" "$edge_count" "$malformed_count"
