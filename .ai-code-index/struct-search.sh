#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [ "$#" -lt 2 ]; then
  echo "usage: .ai-code-index/struct-search.sh <language> '<pattern>' [paths...]" >&2
  echo "example: .ai-code-index/struct-search.sh typescript 'console.log($$$)' ui/src" >&2
  exit 2
fi

if ! command -v sg >/dev/null 2>&1; then
  echo "error: ast-grep CLI 'sg' is not installed or not on PATH" >&2
  exit 1
fi

LANGUAGE="$1"
PATTERN="$2"
shift 2

cd "${ROOT_DIR}"

if [ "$#" -eq 0 ]; then
  set -- .
fi

sg run --lang "${LANGUAGE}" --pattern "${PATTERN}" "$@"
