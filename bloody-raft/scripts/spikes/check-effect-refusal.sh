#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/blood-effect-refusal.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT
cp "$SCRIPT_DIR/effect_refusal.blood" "$WORK/effect_refusal.blood"
printf 'Package { name: "effect_refusal" }\n' > "$WORK/package.blood"
set +e
OUTPUT=$(cd "$WORK" && blood check effect_refusal.blood 2>&1)
STATUS=$?
set -e
printf '%s\n' "$OUTPUT"
if [[ $STATUS -eq 0 ]]; then
    printf '%s\n' 'expected hidden effect refusal but check passed' >&2
    exit 1
fi
if [[ "$OUTPUT" != *"rejected service_wiring"* || "$OUTPUT" != *'needs `std.sys.Fs`'* ]]; then
    printf '%s\n' 'check failed without the expected effect diagnostic' >&2
    exit 1
fi
printf '%s\n' 'expected hidden effect refusal observed'
