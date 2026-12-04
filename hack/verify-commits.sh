#!/usr/bin/env bash
set -euo pipefail

range=${1:-${COMMIT_RANGE:-origin/main..HEAD}}
pattern='^(feat|fix|docs|test|refactor|perf|build|ci|chore|revert)(\([[:alnum:]_./-]+\))?!?: [^[:space:]].*$'
status=0

while IFS= read -r commit; do
  subject=$(git show -s --format=%s "$commit")
  author=$(git show -s --format=%an "$commit")
  if [[ ! "$subject" =~ $pattern || "$subject" == *. ]]; then
    printf 'invalid Conventional Commit subject: %s\n' "$subject" >&2
    status=1
  fi
  if [[ "$author" != 'dependabot[bot]' && ${#subject} -gt 72 ]]; then
    printf 'commit subject exceeds 72 characters: %s\n' "$subject" >&2
    status=1
  fi
done < <(git rev-list --reverse --no-merges "$range")

exit "$status"
