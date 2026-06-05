#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INDEX_DIR="${SCRIPT_DIR}/index"

if [ "$#" -lt 1 ]; then
  echo "usage: .ai-code-index/search.sh <zoekt-query> [zoekt-options...]" >&2
  echo "example: .ai-code-index/search.sh 'NewApplication file:go'" >&2
  exit 2
fi

if ! command -v zoekt >/dev/null 2>&1; then
  echo "error: zoekt is not installed or not on PATH" >&2
  exit 1
fi

if ! compgen -G "${INDEX_DIR}/*.zoekt" >/dev/null; then
  echo "error: Zoekt index is missing. Run .ai-code-index/reindex.sh first." >&2
  exit 1
fi

zoekt -index_dir "${INDEX_DIR}" "$@"
