#!/usr/bin/env python3
"""PreToolUse hook for Bash: blocks a heavy build, test, or lint command that does not run through `background`.

The hook blocks and does not rewrite: a rewritten command needs "allow", and "allow" skips the permission checks of the whole command.
"""

import json
import re
import subprocess
import sys
from pathlib import Path

HEAVY_COMMANDS = [
    ("go build, test, vet, install, generate", r"go\s+(test|build|vet|install|generate)\b"),
    ("golangci-lint", r"(go\s+tool\s+)?golangci-lint\b"),
    ("make test, build, check, lint", r"make\b.*\b(test|build|check|lint)[\w-]*\b"),
    ("npm, pnpm, yarn scripts", r"(npm|pnpm|yarn)\s+(run\s+)?(test|build|lint|typecheck)\b"),
    ("npx test runners and tsc", r"(npx|pnpm\s+exec)\s+(vitest|jest|tsc|playwright)\b"),
    ("cargo build, test, clippy, check", r"cargo\s+(build|test|clippy|check)\b"),
]

OPT_OUT = "BG_HOOK=off"

SEGMENT_SPLIT = re.compile(r"&&|\|\||[;|\n]")
SEGMENT_PREFIX = re.compile(r"^(\s*([A-Za-z_][A-Za-z0-9_]*=\S*|time|nice(\s+-n\s*\d+)?|command|exec)\s+)*")
REDIRECTION = re.compile(r"\s+\d*[<>]+&?\s*\S+")
MAKE_DRY_RUN = re.compile(r"make\b.*\s(-\w*n\w*|--dry-run|--just-print|--recon)\b")
CHANGE_DIR = re.compile(r"cd\s+(\S+)$")


def main() -> None:
    event = json.load(sys.stdin)
    command = event.get("tool_input", {}).get("command", "")
    if OPT_OUT in command or re.search(r"(^|[\s;&|(])background\s", command):
        return
    cwd = Path(event.get("cwd") or ".")
    for segment in SEGMENT_SPLIT.split(command):
        program = REDIRECTION.sub("", SEGMENT_PREFIX.sub("", segment)).strip()
        change_dir = CHANGE_DIR.match(program)
        if change_dir:
            cwd = cwd / Path(change_dir.group(1).strip("'\"")).expanduser()
            continue
        name = heavy_command_name(program)
        if name and not routes_itself(program, cwd):
            block(name, program)


def heavy_command_name(program: str) -> str:
    if MAKE_DRY_RUN.match(program):
        return ""
    for name, pattern in HEAVY_COMMANDS:
        if re.match(pattern, program):
            return name
    return ""


def routes_itself(program: str, cwd: Path) -> bool:
    """A make lint target routes itself when the repo GNUmakefile starts it through `background` (pl does)."""
    if not re.match(r"make\b.*\blint", program):
        return False
    top = subprocess.run(["git", "-C", str(cwd), "rev-parse", "--show-toplevel"], capture_output=True, text=True)
    gnumakefile = Path(top.stdout.strip()) / "GNUmakefile"
    return top.returncode == 0 and gnumakefile.is_file() and "background" in gnumakefile.read_text()


def block(name: str, program: str) -> None:
    print(
        f"BLOCKED: {name} must run through the bg queue.\n\n"
        f"Run this segment as:\n  background -w -q -- {program}\n\n"
        "Keep the Bash call in the background (run_in_background: true). "
        f"Prefix the command with {OPT_OUT} only for a run that must start at once.",
        file=sys.stderr,
    )
    sys.exit(2)


if __name__ == "__main__":
    main()
