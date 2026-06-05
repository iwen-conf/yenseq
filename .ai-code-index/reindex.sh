#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
INDEX_DIR="${SCRIPT_DIR}/index"
TAGS_FILE="${SCRIPT_DIR}/tags"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "error: required command not found: $1" >&2
    exit 1
  fi
}

require_cmd zoekt-index
require_cmd ctags

mkdir -p "${INDEX_DIR}"
rm -f "${INDEX_DIR}"/*

cd "${ROOT_DIR}"

zoekt-index \
  -index "${INDEX_DIR}" \
  -ignore_dirs ".git,node_modules,dist,build,target,.next,.nuxt,coverage,tmp,vendor,.ai-code-index/index" \
  -parallelism "${ZOEKT_PARALLELISM:-4}" \
  .

CTAGS_ERR="$(mktemp)"
if ! ctags \
  --recurse=yes \
  --languages=Go,JavaScript,TypeScript,CSS,HTML,JSON,Yaml,Markdown,Make \
  --exclude=.git \
  --exclude=node_modules \
  --exclude=dist \
  --exclude=build \
  --exclude=target \
  --exclude=.next \
  --exclude=.nuxt \
  --exclude=coverage \
  --exclude=tmp \
  --exclude=vendor \
  --exclude=.ai-code-index/index \
  -f "${TAGS_FILE}" \
  . 2>"${CTAGS_ERR}"; then
  cat "${CTAGS_ERR}" >&2
  rm -f "${CTAGS_ERR}"
  exit 1
fi

grep -v \
  -e "ctags: Warning: Enabling Cargo subparser may enable TOML parser." \
  -e "ctags: Warning: The current implementation of the TOML parser is broken." \
  "${CTAGS_ERR}" >&2 || true
rm -f "${CTAGS_ERR}"

echo "Zoekt index: ${INDEX_DIR}"
echo "Ctags file: ${TAGS_FILE}"
