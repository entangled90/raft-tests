#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(CDPATH='' cd -- "$SCRIPT_DIR/.." && pwd)
SETUP_SCRIPT="$SCRIPT_DIR/setup.sh"
BLOOD_VERSION="${BLOOD_VERSION:-0.0.22}"
BLOOD_REPO="${BLOOD_REPO:-anomalyco/blood}"
BLOOD_ROOT="${BLOOD_ROOT:-$HOME/.blood}"
WORKSPACE_ROOT="${WORKSPACE_ROOT:-$ROOT}"
STATE_DIR="${BLOOD_SETUP_STATE_DIR:-$WORKSPACE_ROOT/.blood-setup}"
SKILL_DIR="$STATE_DIR/skill"
SESSION_HOOK="$STATE_DIR/blood-session.sh"

log() {
    printf 'blood-setup: %s\n' "$*"
}

fail() {
    printf 'blood-setup: %s\n' "$*" >&2
    exit 1
}

install_prerequisites() {
    local -a packages=()
    local -a elevate=()
    local clang_major=""

    command -v curl >/dev/null 2>&1 || packages+=(curl)
    if command -v clang >/dev/null 2>&1; then
        clang_major=$(clang --version 2>/dev/null | sed -n 's/.*clang version \([0-9][0-9]*\).*/\1/p' | head -n 1)
    fi
    if [[ ! "$clang_major" =~ ^[0-9]+$ ]] || ((clang_major < 16)); then
        packages+=(clang)
    fi
    command -v ld.lld >/dev/null 2>&1 || packages+=(lld)
    command -v java >/dev/null 2>&1 || packages+=(default-jre-headless)

    if ((${#packages[@]} == 0)); then
        return
    fi
    command -v apt-get >/dev/null 2>&1 || fail "missing packages (${packages[*]}) and no supported apt-get installer"
    if ((EUID != 0)); then
        if command -v sudo >/dev/null 2>&1 && sudo -n true 2>/dev/null; then
            elevate=(sudo -n)
        else
            fail "installing ${packages[*]} requires root or passwordless sudo"
        fi
    fi
    log "installing prerequisites: ${packages[*]}"
    "${elevate[@]}" apt-get update
    "${elevate[@]}" apt-get install -y --no-install-recommends "${packages[@]}"
    command -v curl >/dev/null 2>&1 || fail "curl is still unavailable"
    command -v clang >/dev/null 2>&1 || fail "clang is still unavailable"
    command -v ld.lld >/dev/null 2>&1 || fail "ld.lld is still unavailable"
    command -v java >/dev/null 2>&1 || fail "java is still unavailable"
}

install_blood() {
    local current=""
    local work=""
    local installer=""

    if [[ -x "$BLOOD_ROOT/bin/blood" ]]; then
        current=$("$BLOOD_ROOT/bin/blood" --version 2>/dev/null | awk 'NR == 1 { print $2 }' || true)
    fi
    if [[ "$current" == "$BLOOD_VERSION" ]]; then
        log "Blood $BLOOD_VERSION is already installed"
        return
    fi

    work=$(mktemp -d "${TMPDIR:-/tmp}/blood-setup.XXXXXX")
    installer="$work/install.sh"
    log "installing Blood $BLOOD_VERSION from $BLOOD_REPO"
    if ! curl -q --proto '=https' --tlsv1.2 -fsSL --retry 3 \
        "https://raw.githubusercontent.com/$BLOOD_REPO/v$BLOOD_VERSION/tools/install/install.sh" \
        -o "$installer"; then
        rm -rf -- "$work"
        fail "could not download the Blood $BLOOD_VERSION installer"
    fi
    if ! sh "$installer" --version "$BLOOD_VERSION" --repo "$BLOOD_REPO" --root "$BLOOD_ROOT"; then
        rm -rf -- "$work"
        fail "the Blood installer failed"
    fi
    rm -rf -- "$work"
}

link_blood() {
    local link="$HOME/.local/bin/blood"
    local target="$BLOOD_ROOT/bin/blood"

    [[ -x "$target" ]] || fail "missing Blood executable at $target"
    mkdir -p "$HOME/.local/bin"
    if [[ -L "$link" ]]; then
        [[ "$(readlink "$link")" == "$target" ]] || fail "$link points to an unmanaged Blood installation"
    elif [[ -e "$link" ]]; then
        fail "$link exists and is not the managed Blood symlink"
    else
        ln -s "$target" "$link"
    fi
    export PATH="$HOME/.local/bin:$BLOOD_ROOT/bin:$PATH"
}

install_startup_hook() {
    local staging=""
    local startup_line="[ ! -r \"$SESSION_HOOK\" ] || . \"$SESSION_HOOK\""
    local file=""

    mkdir -p "$STATE_DIR"
    staging=$(mktemp "$STATE_DIR/.session-hook.XXXXXX")
    cat > "$staging" <<EOF
if [ -z "\${BLOOD_SESSION_READY:-}" ] && [ -r "$SETUP_SCRIPT" ]; then
    if BLOOD_VERSION="$BLOOD_VERSION" BLOOD_REPO="$BLOOD_REPO" BLOOD_ROOT="$BLOOD_ROOT" WORKSPACE_ROOT="$WORKSPACE_ROOT" BLOOD_SETUP_STATE_DIR="$STATE_DIR" bash "$SETUP_SCRIPT" >/dev/null; then
        BLOOD_SESSION_READY=1
        PATH="\$HOME/.local/bin:$BLOOD_ROOT/bin\${PATH:+:\$PATH}"
        export PATH
    else
        printf '%s\\n' 'blood-setup: automatic setup failed; run bash $SETUP_SCRIPT manually' >&2
    fi
fi
EOF
    chmod 0644 "$staging"
    if [[ -f "$SESSION_HOOK" ]] && cmp -s "$staging" "$SESSION_HOOK"; then
        rm -f -- "$staging"
    else
        mv "$staging" "$SESSION_HOOK"
    fi

    for file in "$HOME/.profile" "$HOME/.bashrc"; do
        if [[ ! -f "$file" ]]; then
            printf '%s\n' "$startup_line" > "$file"
        elif ! grep -Fqx "$startup_line" "$file"; then
            printf '\n%s\n' "$startup_line" >> "$file"
        fi
    done
}

sync_skill() {
    local source="$BLOOD_ROOT/default/share/skill"
    local staging=""
    local skill_version=""

    [[ -f "$source/SKILL.md" ]] || fail "missing installed skill at $source/SKILL.md"
    mkdir -p "$STATE_DIR"
    staging=$(mktemp -d "$STATE_DIR/.skill.XXXXXX")
    if ! cp -aL "$source/." "$staging/"; then
        rm -rf -- "$staging"
        fail "could not copy the installed Blood skill"
    fi
    chmod 0755 "$staging"
    if [[ -e "$SKILL_DIR" || -L "$SKILL_DIR" ]]; then
        rm -rf -- "$SKILL_DIR"
    fi
    mv "$staging" "$SKILL_DIR"
    skill_version=$(cat "$SKILL_DIR/.version")
    [[ "$skill_version" == "$BLOOD_VERSION" ]] || fail "skill version $skill_version does not match Blood $BLOOD_VERSION"
}

smoke_test() {
    local work=""
    local path="$HOME/.local/bin:/usr/bin:/bin"

    work=$(mktemp -d "${TMPDIR:-/tmp}/blood-setup-smoke.XXXXXX")
    mkdir -p "$work/home" "$work/tmp" "$work/project"
    log "running the native hello-world smoke test"
    if ! (
        export HOME="$work/home" TMPDIR="$work/tmp" PATH="$path"
        cd "$work/project"
        blood new hello
        cd hello
        blood test
        blood build hello.main -o hello
        [[ "$(./hello)" == "hello from hello" ]]
    ); then
        rm -rf -- "$work"
        fail "the native Blood smoke test failed"
    fi
    rm -rf -- "$work"
}

main() {
    install_prerequisites
    install_blood
    link_blood
    sync_skill
    install_startup_hook
    blood --version | head -n 1
    log "skill ready at $SKILL_DIR/SKILL.md"
    log "automatic shell hook ready at $SESSION_HOOK"
    if [[ "${BLOOD_SETUP_SMOKE:-0}" == "1" ]]; then
        smoke_test
    fi
    log "session setup complete"
}

main "$@"
