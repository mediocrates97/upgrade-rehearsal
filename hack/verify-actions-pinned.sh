#!/usr/bin/env bash
set -euo pipefail

python3 - "$@" <<'PY'
from pathlib import Path
import re
import subprocess
import sys

if len(sys.argv) > 1:
    files = [Path(name) for name in sys.argv[1:]]
else:
    names = subprocess.check_output(
        ['git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', '.github', 'action.yml']
    ).split(b'\0')
    files = [Path(name.decode()) for name in names if name]

uses = re.compile(r'^\s*(?:-\s*)?uses:\s*["\']?([^"\'#\s]+)')
pinned = re.compile(r'^[^@\s]+@[0-9a-fA-F]{40}$')
errors = []
for path in files:
    if path.suffix not in ('.yml', '.yaml') or not path.is_file():
        continue
    for number, line in enumerate(path.read_text().splitlines(), 1):
        match = uses.match(line)
        if match and not (match[1].startswith('./') or pinned.fullmatch(match[1])):
            errors.append(f'{path}:{number}: unpinned action: {match[1]}')

if errors:
    print('\n'.join(errors), file=sys.stderr)
    sys.exit(1)
PY
