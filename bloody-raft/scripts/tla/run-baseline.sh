#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)
REF="$ROOT/reference/etcd-raft"
JAVA_BIN=${JAVA_BIN:-java}
TLA2TOOLS_JAR=${TLA2TOOLS_JAR:-$ROOT/reference/tools/tla2tools.jar}
COMMUNITY_MODULES_JAR=${COMMUNITY_MODULES_JAR:-$ROOT/reference/tools/CommunityModules-deps.jar}
RESULT_DIR=${RESULT_DIR:-$ROOT/reference/tla-baseline}
TLC_WORKERS=${TLC_WORKERS:-1}
TLA2TOOLS_SHA256=${TLA2TOOLS_SHA256:-b6cd3c359d6b9f5ee8af6699fb8e0e87606cbbff644954fbe79fd8f4b68da6f7}
COMMUNITY_MODULES_SHA256=${COMMUNITY_MODULES_SHA256:-60d010f11a2711cd9848d52add7cee0493e235e6b67f00b078c594626cf48eb8}

missing=0
if ! command -v "$JAVA_BIN" >/dev/null 2>&1; then
    printf 'missing Java runtime: set JAVA_BIN to the supplied runtime\n' >&2
    missing=1
fi
if [[ ! -f "$TLA2TOOLS_JAR" ]]; then
    printf 'missing tla2tools.jar: set TLA2TOOLS_JAR to the supplied jar\n' >&2
    missing=1
fi
if [[ ! -f "$COMMUNITY_MODULES_JAR" ]]; then
    printf 'missing CommunityModules-deps.jar: set COMMUNITY_MODULES_JAR to the supplied jar\n' >&2
    missing=1
fi
if [[ $missing -ne 0 ]]; then
    printf 'TLC baseline not run; this script does not provision tools\n' >&2
    exit 2
fi

printf '%s  %s\n' \
    "$TLA2TOOLS_SHA256" "$TLA2TOOLS_JAR" \
    "$COMMUNITY_MODULES_SHA256" "$COMMUNITY_MODULES_JAR" | sha256sum -c -
bash "$ROOT/reference/fetch.sh" --verify-only
mkdir -p "$RESULT_DIR/states"
{
    printf 'Java: '
    "$JAVA_BIN" -version 2>&1
    printf 'Workers: %s\n' "$TLC_WORKERS"
    sha256sum "$TLA2TOOLS_JAR" "$COMMUNITY_MODULES_JAR"
    printf 'Command: %q -XX:+UseParallelGC -cp %q:%q tlc2.TLC -config MCetcdraft.cfg MCetcdraft.tla -lncheck final -metadir %q -fpmem 0.9 -workers %q\n' \
        "$JAVA_BIN" "$TLA2TOOLS_JAR" "$COMMUNITY_MODULES_JAR" "$RESULT_DIR/states" "$TLC_WORKERS"
} > "$RESULT_DIR/environment.txt"
cd "$REF/tla"
set +e
"$JAVA_BIN" -XX:+UseParallelGC -cp "$TLA2TOOLS_JAR:$COMMUNITY_MODULES_JAR" tlc2.TLC \
    -config MCetcdraft.cfg MCetcdraft.tla -lncheck final -metadir "$RESULT_DIR/states" -fpmem 0.9 -workers "$TLC_WORKERS" \
    2>&1 | tee "$RESULT_DIR/tlc.log"
STATUS=${PIPESTATUS[0]}
set -e
printf '%s\n' "$STATUS" > "$RESULT_DIR/exit-status.txt"
exit "$STATUS"
