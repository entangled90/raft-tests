#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
WORK=$(mktemp -d "${TMPDIR:-/tmp}/bloody-raft-overlay.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT

bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
mkdir -p "$WORK/raft"
cp -a "$REF/." "$WORK/raft/"
rm -rf "$WORK/raft/.git"
cp "$ROOT/scripts/oracle/overlay/raft/oracle_overlay.go" "$WORK/raft/oracle_overlay.go"
mkdir -p "$WORK/raft/cmd/oracleoverlay"
cp "$ROOT/scripts/oracle/overlay/cmd/oracleoverlay/main.go" "$WORK/raft/cmd/oracleoverlay/main.go"
(cd "$WORK/raft" && go run ./cmd/oracleoverlay) > "$WORK/actual.out"
cat > "$WORK/expected.out" <<'EOF'
log.committed=0 log.applied=0 log.applying=0 log.unstable.offset=1 raft.id=1 raft.term=0 raft.state=StateFollower raft.lead=0 raft.commit=0
EOF
diff -u "$WORK/expected.out" "$WORK/actual.out"
[[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
[[ -z $(git -C "$REF" status --porcelain) ]]
cat "$WORK/actual.out"
printf 'package-local overlay observed unexported raftLog and raft state; reference remained unchanged\n'
