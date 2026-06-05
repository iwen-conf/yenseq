#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TAGS_FILE="${SCRIPT_DIR}/tags"

if [ ! -f "${TAGS_FILE}" ]; then
  echo "error: ctags index is missing. Run .ai-code-index/reindex.sh first." >&2
  exit 1
fi

if [ "$#" -eq 0 ]; then
  awk 'BEGIN { FS = "\t" } $1 !~ /^!/ { print $1 "\t" $2 "\t" $3 }' "${TAGS_FILE}"
  exit 0
fi

awk -v q="$*" 'BEGIN { FS = "\t"; IGNORECASE = 1 } $1 !~ /^!/ && ($1 ~ q || $2 ~ q) { print $1 "\t" $2 "\t" $3 }' "${TAGS_FILE}"
