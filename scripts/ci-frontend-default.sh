#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$ROOT_DIR/web"
bun install --frozen-lockfile

cd default
bun run typecheck
bun run lint -- --quiet
bun run format:check
bun run i18n:sync

if [[ "${SKIP_I18N_DIFF_CHECK:-0}" != "1" ]]; then
  git diff --exit-code -- src/i18n/locales
fi

bun run build
