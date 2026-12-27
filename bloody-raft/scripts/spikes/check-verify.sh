#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
PROJECT_ROOT=$(CDPATH='' cd -- "$SCRIPT_DIR/../.." && pwd)
WORKSPACE_ROOT=$(CDPATH='' cd -- "$PROJECT_ROOT/.." && pwd)
SOURCE_ROOT=${BLOOD_SOURCE_ROOT:-$WORKSPACE_ROOT/github__anomalyco__blood}
BLOOD_VERSION=${BLOOD_VERSION:-0.0.22}

if [[ ! -f "$SOURCE_ROOT/pkg/verify/package.blood" ]]; then
    printf 'set BLOOD_SOURCE_ROOT to a Blood %s checkout with pkg/verify\n' "$BLOOD_VERSION" >&2
    exit 2
fi
if [[ $(git -C "$SOURCE_ROOT" describe --tags --exact-match 2>/dev/null) != "v$BLOOD_VERSION" ]]; then
    printf 'Blood source checkout must be tagged v%s\n' "$BLOOD_VERSION" >&2
    exit 2
fi

WORK=$(mktemp -d "${TMPDIR:-/tmp}/blood-verify-spike.XXXXXX")
trap 'rm -rf -- "$WORK"' EXIT
mkdir -p "$WORK/app" "$WORK/pkg"
cp -R "$SOURCE_ROOT/pkg/verify" "$WORK/pkg/verify"
cp "$SCRIPT_DIR/verify_spike_tests.blood" "$WORK/app/verify_spike_tests.blood"
cat > "$WORK/workspace.blood" <<'EOF'
Workspace { members: ["app", "pkg/verify"] }
EOF
cat > "$WORK/app/package.blood" <<'EOF'
Package {
    name: "verify_spike"
    test_deps: [
        Dep { name: "verify", source: .Path { path: "../pkg/verify" } }
    ]
}
EOF
cd "$WORK"
blood pkg lock --offline
blood test app/verify_spike_tests.blood
