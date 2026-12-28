#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
REF="$ROOT/reference/etcd-raft"
COMMIT=b867cf13f6bc0dae21204302df97bc2355c3af55
TAG=v3.7.0
TAG_OBJECT=5b12b7a153e856cc09c711679b36a0997bf38204

verify() {
    [[ $(git -C "$REF" rev-parse HEAD) == "$COMMIT" ]]
    [[ $(git -C "$REF" rev-parse "$TAG") == "$TAG_OBJECT" ]]
    [[ $(git -C "$REF" rev-parse "$TAG^{}") == "$COMMIT" ]]
    [[ -z $(git -C "$REF" status --porcelain) ]]
    (cd "$REF" && sha256sum -c ../checksums.sha256)
}

if [[ ${1:-} == --verify-only ]]; then
    if [[ ! -d "$REF/.git" ]]; then
        printf 'reference checkout missing; run bash reference/fetch.sh\n' >&2
        exit 1
    fi
    verify
    exit 0
fi
if [[ $# -ne 0 ]]; then
    printf 'usage: bash reference/fetch.sh [--verify-only]\n' >&2
    exit 2
fi
if [[ ! -d "$REF/.git" ]]; then
    gh repo clone etcd-io/raft "$REF" -- --depth 1
fi
git -C "$REF" fetch --depth 1 origin "refs/tags/$TAG:refs/tags/$TAG"
git -C "$REF" checkout --detach "$COMMIT"
verify
