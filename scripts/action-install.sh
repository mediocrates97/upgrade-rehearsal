#!/usr/bin/env bash
# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

repository=mediocrates97/upgrade-rehearsal
case "$RUNNER_OS" in
  Linux) operating_system=linux ;;
  macOS) operating_system=darwin ;;
  Windows) echo 'Upgrade Rehearsal action supports Linux and macOS runners; Windows is not supported' >&2; exit 1 ;;
  *) echo "unsupported runner OS: $RUNNER_OS" >&2; exit 1 ;;
esac
case "$RUNNER_ARCH" in
  X64) architecture=amd64 ;;
  ARM64) architecture=arm64 ;;
  *) echo "unsupported runner architecture: $RUNNER_ARCH" >&2; exit 1 ;;
esac

tag=$ACTION_VERSION
if [[ "$tag" == latest ]]; then
  tag=$(gh release view -R "$repository" --json tagName --jq .tagName)
fi
if [[ ! "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "invalid release tag: $tag" >&2
  exit 1
fi

archive="rehearse_${tag#v}_${operating_system}_${architecture}.tar.gz"
directory=$(mktemp -d "${RUNNER_TEMP:-/tmp}/rehearse-action.XXXXXX")
gh release download "$tag" -R "$repository" -D "$directory" -p "$archive" -p checksums.txt
checksum=$(awk -v name="$archive" '$2 == name { print }' "$directory/checksums.txt")
if [[ -z "$checksum" || "$checksum" == *$'\n'* ]]; then
  echo "expected exactly one checksum for $archive" >&2
  exit 1
fi
if [[ "$operating_system" == linux ]]; then
  (cd "$directory" && printf '%s\n' "$checksum" | sha256sum -c -)
else
  (cd "$directory" && printf '%s\n' "$checksum" | shasum -a 256 -c -)
fi
tar -xzf "$directory/$archive" -C "$directory" rehearse
printf 'binary=%s/rehearse\n' "$directory" >> "$GITHUB_OUTPUT"
