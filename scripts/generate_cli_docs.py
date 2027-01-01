# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Generate the CLI reference from the current rehearse help output."""

import argparse
from pathlib import Path
import re
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parent.parent
PAGE = ROOT / "docs/cli.md"

COMMAND_EXAMPLES = {
    "": "rehearse --help",
    "completion": "rehearse completion --help",
    "completion bash": "rehearse completion bash > rehearse.bash",
    "completion fish": "rehearse completion fish > rehearse.fish",
    "completion powershell": "rehearse completion powershell > rehearse.ps1",
    "completion zsh": "rehearse completion zsh > rehearse.zsh",
    "doctor": "rehearse doctor",
    "help": "rehearse help run",
    "plan": "rehearse plan -f rehearsal.yaml",
    "report": "rehearse report --from rehearsal-out/result.json",
    "run": "rehearse run -f rehearsal.yaml",
    "validate": "rehearse validate -f rehearsal.yaml",
    "version": "rehearse version",
}

FLAG_EXAMPLES = {
    "help": "--help",
    "file": "-f rehearsal.yaml",
    "candidate": "--candidate nightly",
    "candidate-compose-file": "--candidate nightly --candidate-compose-file compose.nightly.yaml",
    "candidate-env": "--candidate nightly --candidate-env APP_IMAGE=app:nightly",
    "variant": "--variant postgres",
    "clone-from": "--clone-from notes",
    "kube-context": "--kube-context kind-test",
    "fail-fast": "--fail-fast",
    "format": "--format junit",
    "keep-on-failure": "--keep-on-failure",
    "no-descriptions": "--no-descriptions",
    "out": "--out rehearsal-out",
    "path": "--path path-0-1",
    "from": "--from rehearsal-out/result.json",
    "output": "-o json",
}


def help_text(binary, command):
    return subprocess.check_output(
        [str(binary), *command.split(), "--help"], text=True,
    )


def commands(binary, command=""):
    output = help_text(binary, command)
    yield command, output
    if "Available Commands:\n" not in output:
        return
    block = output.split("Available Commands:\n", 1)[1].split("\n\n", 1)[0]
    for line in block.splitlines():
        match = re.match(r"  (\S+)\s{2,}", line)
        if match:
            child = f"{command} {match.group(1)}".strip()
            yield from commands(binary, child)


def flags(output):
    if "Flags:\n" not in output:
        return []
    block = output.split("Flags:\n", 1)[1].split("\n\n", 1)[0]
    found = []
    for line in block.splitlines():
        match = re.match(r"\s+(?:-(\w), )?--([\w-]+)(?:\s+\S+)?\s{2,}(.+)", line)
        if match:
            found.append(match.groups())
    return found


def render(binary):
    lines = [
        "# Command reference", "",
        "This page lists every rehearse command and its flags, and what each exit code means. The descriptions are the CLI's own help text.", "",
        "The examples assume a `rehearsal.yaml` manifest in the current directory.",
        "Run `rehearse plan` to find path IDs and variant names for your manifest.", "",
        "## Unreleased candidates", "",
        "Use `--candidate NAME` with `plan` or `run` to append an unreleased version as the target.",
        "The previous last version may become a source path. The candidate inherits its Compose",
        "file and environment. Use `--candidate-compose-file` to replace that file or repeat",
        "`--candidate-env KEY=VALUE` to override values. Those overrides require a Compose target.",
        "The manifest on disk stays unchanged; `validate` checks its listed versions only.", "",
        "## Exit codes", "",
        "`rehearse` returns 0 when the command succeeds and all run paths pass.",
        "Code 1 means at least one path failed an application check.",
        "Code 2 means the command or manifest is invalid.",
        "Code 3 means an environment or execution error prevented a reliable result.", "",
    ]
    for command, output in commands(binary):
        if command == "help" or command == "completion" or command.startswith("completion "):
            continue
        if command not in COMMAND_EXAMPLES:
            raise ValueError(f"add an example for command: {command}")
        title = f"rehearse {command}".strip()
        description = output.splitlines()[0]
        lines.extend([f"## `{title}`", "", description, "", "```sh",
                      COMMAND_EXAMPLES[command], "```", ""])
        entries = flags(output)
        if entries:
            lines.extend(["| Flag | Help text | Example |", "|---|---|---|"])
            for short, name, meaning in entries:
                if name not in FLAG_EXAMPLES:
                    raise ValueError(f"add an example for flag: {command} --{name}")
                example = FLAG_EXAMPLES[name]
                if command == "report" and name == "output":
                    example = "-o report.html"
                flag = f"`-{short}`, `--{name}`" if short else f"`--{name}`"
                lines.append(f"| {flag} | {meaning} | `{example}` |")
            lines.append("")
    return "\n".join(lines)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as temporary:
        binary = Path(temporary) / "rehearse"
        subprocess.run(["go", "build", "-o", str(binary), "./cmd/rehearse"],
                       cwd=ROOT, check=True)
        generated = render(binary)
    if args.check:
        if PAGE.read_text() != generated:
            raise SystemExit("docs/cli.md differs from CLI help; run python3 scripts/generate_cli_docs.py")
    else:
        PAGE.write_text(generated)


if __name__ == "__main__":
    main()
