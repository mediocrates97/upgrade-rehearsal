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
    names = subprocess.check_output([
        'git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard',
        '--', 'README.md', 'docs',
    ]).split(b'\0')
    files = [Path(name.decode()) for name in names if name]

# These pages record decisions or observed results, rather than current usage.
history = ('docs/project/', 'docs/adr/', 'docs/findings/')
version = re.compile(
    r'(?<![A-Za-z0-9.])v?0\.[0-9]+\.[0-9]+(?![0-9])'
    r'|(?:upgrade-rehearsal@|rehearse@|rehearse_)[v]?[0-9]+\.[0-9]+\.[0-9]+'
    r'|/upgrade-rehearsal/releases/(?:tag|download)/v[0-9]+\.[0-9]+\.[0-9]+'
)
errors = []
action_examples = {
    ('README.md', '- uses: mediocrates97/upgrade-rehearsal@v0.6.2'),
    ('docs/ci/github-actions.md', '- uses: mediocrates97/upgrade-rehearsal@v0.6.2'),
}
for path in files:
    name = path.as_posix()
    if (name != 'README.md' and not name.startswith('docs/')) or name.startswith(history):
        continue
    if path.suffix != '.md' or not path.is_file():
        continue
    for number, line in enumerate(path.read_text().splitlines(), 1):
        if (name, line.strip()) in action_examples:
            continue
        if version.search(line):
            errors.append(f'{name}:{number}: replace the hand-written project release with a latest-release lookup or one page variable')

if errors:
    print('\n'.join(errors), file=sys.stderr)
    sys.exit(1)
PY
