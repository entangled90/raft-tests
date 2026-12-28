#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
GO_BENCHTIME=${GO_BENCHTIME:-2000x}
GO_COUNT=${GO_COUNT:-3}
BLOOD_SAMPLES=${BLOOD_SAMPLES:-7}
BLOOD_WARMUP_MS=${BLOOD_WARMUP_MS:-50}
BLOOD_MIN_MS=${BLOOD_MIN_MS:-100}
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-rawnode-bench.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
cp -a "$REF/." "$WORK/reference/"
rm -rf "$WORK/reference/.git"
cp "$ROOT/scripts/bench/go/rawnode_compare_bench_test.go" "$WORK/reference/rawnode_compare_bench_test.go"

printf '%s\n' '--- environment ---'
printf 'blood: '; blood --version
printf 'go: '; go version
printf 'arch: '; uname -m
printf 'GO_BENCHTIME=%s GO_COUNT=%s BLOOD_SAMPLES=%s BLOOD_WARMUP_MS=%s BLOOD_MIN_MS=%s\n' \
    "$GO_BENCHTIME" "$GO_COUNT" "$BLOOD_SAMPLES" "$BLOOD_WARMUP_MS" "$BLOOD_MIN_MS"
printf '%s\n' '--- Go ---'
(cd "$WORK/reference" && go test . -run '^$' -bench 'BenchmarkCompareRawNode' \
    -benchtime="$GO_BENCHTIME" -benchmem -count="$GO_COUNT")
printf '%s\n' '--- Blood ---'
(cd "$ROOT" && blood --db .blood bench -k rawnode --samples "$BLOOD_SAMPLES" \
    --warmup-ms "$BLOOD_WARMUP_MS" --min-ms "$BLOOD_MIN_MS" raft/rawnode_bench_tests.blood)
[[ -z $(git -C "$REF" status --porcelain) ]]
