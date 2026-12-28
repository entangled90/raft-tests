#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
for directory in "$ROOT" "$ROOT/raft" "$ROOT/scripts/oracle/quorum/go"; do
    printf 'blood test with cwd=%s\n' "$directory"
    (cd "$directory" && BLOOD_NO_VERDICT_CACHE=1 blood --db "$ROOT/.blood" test --engine native)
done
