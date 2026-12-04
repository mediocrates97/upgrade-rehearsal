#!/usr/bin/env bash
set -euo pipefail

check_file() {
  local file=$1
  local expected=$'// Copyright The Upgrade Rehearsal Authors\n// SPDX-License-Identifier: Apache-2.0'
  if [[ ! -f "$file" ]] || [[ "$(head -n 2 "$file")" != "$expected" ]]; then
    printf 'missing license header: %s\n' "$file" >&2
    return 1
  fi
}

status=0
if (( $# )); then
  for file in "$@"; do
    check_file "$file" || status=1
  done
else
  while IFS= read -r -d '' file; do
    check_file "$file" || status=1
  done < <(git ls-files -z --cached --others --exclude-standard -- '*.go')
fi
exit "$status"
