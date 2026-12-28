#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-network.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

cd "$ROOT"
blood --db .blood build raft.network_oracle.main -o "$WORK/blood-network-oracle"

for run in 1 2; do
    "$WORK/blood-network-oracle" memory > "$WORK/memory-$run.out"
    grep -Fx 'leader=1 term=1 election_rounds=2 replication_rounds=2 seen=7' "$WORK/memory-$run.out"
done
cmp "$WORK/memory-1.out" "$WORK/memory-2.out"

for run in 1 2; do
    timeout 60s "$WORK/blood-network-oracle" tcp > "$WORK/tcp-$run.out"
    grep -E '^leader=1 term=1 election_rounds=[0-9]+ replication_rounds=[0-9]+ seen=7$' "$WORK/tcp-$run.out"
done

printf 'Network smoke passed: deterministic memory cluster and two bounded loopback TCP clusters\n'
