#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/blood-dyn-refusal.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT
cp "$SCRIPT_DIR/dyn_trait_refusal.blood" "$WORK/dyn_trait_refusal.blood"
printf 'Package { name: "dyn_refusal" }\n' > "$WORK/package.blood"
set +e
OUTPUT=$(cd "$WORK" && blood check dyn_trait_refusal.blood 2>&1)
STATUS=$?
set -e
printf '%s\n' "$OUTPUT"
if [[ $STATUS -eq 0 ]]; then
    printf '%s\n' 'expected dyn trait refusal but check passed' >&2
    exit 1
fi
if [[ "$OUTPUT" != *"Blood has no trait objects yet"* ]]; then
    printf '%s\n' 'check failed without the expected trait-object diagnostic' >&2
    exit 1
fi
printf '%s\n' 'expected dyn trait refusal observed'
