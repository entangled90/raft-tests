#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH='' cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
bash "$ROOT/reference/fetch.sh"
bash "$ROOT/scripts/setup.sh"
bash "$ROOT/reference/fetch.sh" --verify-only >/dev/null
printf 'Repository initialized. Run blood test to verify the setup.\n'
