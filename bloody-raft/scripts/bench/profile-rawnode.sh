#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
BLOOD_SRC=${BLOOD_SRC:?"set BLOOD_SRC to the pinned Blood source checkout"}
SIGPROF_ITERATIONS=${SIGPROF_ITERATIONS:-1000000}
ALLOC_ITERATIONS=${ALLOC_ITERATIONS:-1000000}
SIGPROF_RUNS=${SIGPROF_RUNS:-6}
SIGPROF_WARMUP=${SIGPROF_WARMUP:-1}
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-rawnode-profile.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

cd "$ROOT"
BLOOD_SRC="$BLOOD_SRC" bash "$ROOT/scripts/proto/check-vendor.sh" >/dev/null
"$BLOOD_SRC/tools/prof/build.sh" "$WORK/prof"
printf 'SIGPROF_ITERATIONS=%s ALLOC_ITERATIONS=%s SIGPROF_RUNS=%s SIGPROF_WARMUP=%s\n' \
    "$SIGPROF_ITERATIONS" "$ALLOC_ITERATIONS" "$SIGPROF_RUNS" "$SIGPROF_WARMUP"
printf '%s\n' '--- Blood SIGPROF functions ---'
PROF_DIR="$WORK/prof" blood --db .blood profile raft.rawnode_profile.main \
    --release --sample --sampler=sigprof --runs "$SIGPROF_RUNS" --warmup "$SIGPROF_WARMUP" \
    --limit 30 -- "$SIGPROF_ITERATIONS"
printf '%s\n' '--- Blood allocations ---'
blood --db .blood profile raft.rawnode_profile.main \
    --release --alloc --limit 30 -- "$ALLOC_ITERATIONS"
