#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
: "${BLOOD_SRC:?Set BLOOD_SRC to the pinned anomalyco/blood v0.0.22 checkout}"
COMMIT=0d07ddcf89721ce27cff19f8a346029fc0f28937
TAG=v0.0.22

[[ $(git -C "$BLOOD_SRC" rev-parse HEAD) == "$COMMIT" ]]
[[ $(git -C "$BLOOD_SRC" describe --tags --exact-match) == "$TAG" ]]
[[ -z $(git -C "$BLOOD_SRC" status --porcelain) ]]

files=(package.blood types.blood reader.blood reader/packed_fixed.blood reader/packed_varint.blood writer.blood writer/packed.blood README.md)
for file in "${files[@]}"; do
    cmp "$BLOOD_SRC/pkg/proto/$file" "$ROOT/vendor/blood-proto/$file"
done
cmp "$BLOOD_SRC/LICENSE" "$ROOT/vendor/blood-proto/LICENSE"
cmp "$ROOT/reference/etcd-raft/raftpb/raft.proto" "$ROOT/raft/raft.proto"
printf '%s  %s\n' 'bd0fcbc7b76b85843c038af64bc6ea6ef0863d06335ecab79cb66144ad1aebd1' "$ROOT/raft/raft.proto" | sha256sum -c -
printf 'Vendored proto runtime and raft.proto match their pinned sources\n'
