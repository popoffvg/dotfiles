#!/usr/bin/env python3
"""PostToolUse hook for Read and Bash: past the read budget of a session, a whole-file read of a source file returns its outline.

An outline is the file with each function body replaced by the line range of that body.
A subagent has no read budget: it does the research that the main session delegates.
"""

import json
import re
import shlex
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

READ_BUDGET_TOKENS = 20_000
CHARS_PER_TOKEN = 4
SPENT_DIR = Path.home() / ".cache" / "claude-read-budget"

OUTLINE_NOTICE = (
    f"read-budget: this session read more than {READ_BUDGET_TOKENS} tokens of tool output, so this result is an outline. "
    "Each `{ … lines A-B }` stands for a function body at those lines of the file. "
    "For research across files, start an Explore agent and ask for conclusions with file:line. "
    "Read a line range only for the lines that you will edit, test, or dispute."
)
DELEGATE_NOTICE = (
    f"read-budget: this session read more than {READ_BUDGET_TOKENS} tokens of tool output. "
    "For research across files, start an Explore agent and ask for conclusions with file:line. "
    "Read a line range only for the lines that you will edit, test, or dispute."
)

SEGMENT_SPLIT = re.compile(r"&&|\|\||[;|\n]")


@dataclass(frozen=True)
class OutlineLanguage:
    suffixes: tuple[str, ...]
    ast_grep_language: str
    body_kind: str
    function_kinds: tuple[str, ...]


ECMASCRIPT_FUNCTION_KINDS = (
    "function_declaration",
    "generator_function_declaration",
    "function_expression",
    "arrow_function",
    "method_definition",
)

OUTLINE_LANGUAGES = [
    OutlineLanguage((".go",), "Go", "block", ("function_declaration", "method_declaration", "func_literal")),
    OutlineLanguage((".rs",), "Rust", "block", ("function_item",)),
    OutlineLanguage((".js", ".jsx", ".mjs", ".cjs"), "JavaScript", "statement_block", ECMASCRIPT_FUNCTION_KINDS),
    OutlineLanguage((".ts", ".mts", ".cts"), "TypeScript", "statement_block", ECMASCRIPT_FUNCTION_KINDS),
    OutlineLanguage((".tsx",), "Tsx", "statement_block", ECMASCRIPT_FUNCTION_KINDS),
]


def main() -> None:
    event = json.load(sys.stdin)
    if event.get("agent_id"):
        return
    spent_chars = add_to_spent(event.get("session_id") or "unknown", len(output_text(event)))
    if spent_chars <= READ_BUDGET_TOKENS * CHARS_PER_TOKEN:
        return
    outline_reply = {"Read": outline_whole_file_read, "Bash": outline_cat}[event["tool_name"]]
    reply = outline_reply(event)
    if reply:
        print(json.dumps({"hookSpecificOutput": {"hookEventName": "PostToolUse", **reply}}))


def output_text(event: dict) -> str:
    response = event.get("tool_response")
    if not isinstance(response, dict):
        return ""
    if event["tool_name"] == "Read":
        return (response.get("file") or {}).get("content") or ""
    return response.get("stdout") or ""


def add_to_spent(session_id: str, chars: int) -> int:
    spent_file = SPENT_DIR / f"{session_id}.chars"
    spent_chars = chars + (int(spent_file.read_text()) if spent_file.is_file() else 0)
    SPENT_DIR.mkdir(parents=True, exist_ok=True)
    spent_file.write_text(str(spent_chars))
    return spent_chars


def outline_whole_file_read(event: dict) -> dict | None:
    tool_input = event["tool_input"]
    if "offset" in tool_input or "limit" in tool_input:
        return None
    outline = outline_of(Path(tool_input["file_path"]))
    if outline is None:
        return None
    response = event["tool_response"]
    line_count = outline.count("\n") + 1
    outlined_file = {**response["file"], "content": outline, "numLines": line_count, "totalLines": line_count}
    return {"updatedToolOutput": {**response, "file": outlined_file}, "additionalContext": OUTLINE_NOTICE}


def outline_cat(event: dict) -> dict | None:
    cat = cat_command(event["tool_input"].get("command", ""), Path(event.get("cwd") or "."))
    if not any(outline_language(path) for path in cat.paths):
        return None
    if not cat.is_whole_command or not all(path.is_file() for path in cat.paths):
        return {"additionalContext": DELEGATE_NOTICE}
    outlines = [outline_of(path) for path in cat.paths]
    if not any(outlines):
        return None
    shown_files = [
        f"==> {path} <==\n{outline or path.read_text(errors='replace')}" for path, outline in zip(cat.paths, outlines)
    ]
    outlined_response = {**event["tool_response"], "stdout": "\n".join(shown_files)}
    return {"updatedToolOutput": outlined_response, "additionalContext": OUTLINE_NOTICE}


def cat_command(command: str, cwd: Path) -> "CatCommand":
    paths: list[Path] = []
    is_whole_command = True
    for segment in SEGMENT_SPLIT.split(command):
        try:
            words = shlex.split(segment)
        except ValueError:
            return CatCommand([], False)
        if not words:
            continue
        if words[0] == "cd" and len(words) == 2:
            cwd = cwd / Path(words[1]).expanduser()
        elif words[0] == "cat" and all(is_plain_path(word) for word in words[1:]):
            paths += [cwd / Path(word).expanduser() for word in words[1:]]
        else:
            is_whole_command = False
    return CatCommand(paths, is_whole_command)


def is_plain_path(word: str) -> bool:
    return not word.startswith("-") and not re.search(r"[<>*?$]", word)


def outline_of(path: Path) -> str | None:
    """Returns None when the outline does not halve the file: a small or body-free file is cheaper to show whole."""
    language = outline_language(path)
    if language is None or not path.is_file():
        return None
    source = path.read_bytes()
    outline = collapse_bodies(source, function_bodies(path, language))
    if len(outline) * 2 > len(source):
        return None
    return outline.decode(errors="replace")


def outline_language(path: Path) -> OutlineLanguage | None:
    for language in OUTLINE_LANGUAGES:
        if path.suffix in language.suffixes:
            return language
    return None


def function_bodies(path: Path, language: OutlineLanguage) -> list["FunctionBody"]:
    rule = {
        "id": "function-body",
        "language": language.ast_grep_language,
        "rule": {"kind": language.body_kind, "inside": {"any": [{"kind": kind} for kind in language.function_kinds]}},
    }
    try:
        scan = subprocess.run(
            ["ast-grep", "scan", "--inline-rules", json.dumps(rule), "--json=compact", str(path)],
            capture_output=True,
            text=True,
            timeout=5,
        )
        matches = json.loads(scan.stdout)
    except (OSError, subprocess.TimeoutExpired, ValueError):
        return []
    return [
        FunctionBody(
            start_byte=match["range"]["byteOffset"]["start"],
            end_byte=match["range"]["byteOffset"]["end"],
            first_line=match["range"]["start"]["line"] + 1,
            last_line=match["range"]["end"]["line"] + 1,
        )
        for match in matches
    ]


def collapse_bodies(source: bytes, bodies: list["FunctionBody"]) -> bytes:
    outline = b""
    kept_until = 0
    for body in sorted(bodies, key=lambda body: body.start_byte):
        is_nested = body.start_byte < kept_until
        if is_nested or body.first_line == body.last_line:
            continue
        placeholder = f"{{ … lines {body.first_line}-{body.last_line} }}".encode()
        outline += source[kept_until : body.start_byte] + placeholder
        kept_until = body.end_byte
    return outline + source[kept_until:]


@dataclass(frozen=True)
class CatCommand:
    paths: list[Path]
    is_whole_command: bool


@dataclass(frozen=True)
class FunctionBody:
    start_byte: int
    end_byte: int
    first_line: int
    last_line: int


if __name__ == "__main__":
    main()
