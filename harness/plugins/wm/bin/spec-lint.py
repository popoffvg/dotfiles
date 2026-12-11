#!/usr/bin/env python3
"""Run every countable `/code spec-verify` Phase 0 check over one wm notes dir, in one call.

`code:sub-spec-verify.md` § Phase 0 lists the checks a spec must pass before the adversarial
fan-out is worth paying for. Most of them are field inspection - a heading missing, a
frontmatter key out of range, an increment number skipped, an Autotest level left empty in
the test file.
A driver that reads the corpus and judges those by hand pays the whole corpus in context
and answers differently on two runs. This script is the same rules, parsed.

What stays for the agents: self-containment, over-statement, a body hiding in an increment
diff, and the three hunts (contradictions, missing parts, edge cases). Those are
judgments, and no parser reaches them.

Every check prints its verdict, pass or fail, so a clean run proves the check ran - the
same rule as the one verdict line per rule in a `reviewrules` report.

usage: spec-lint.py <notes-dir> [--json] [--quiet]
exit 0 every check passed - 1 at least one finding - 2 unusable notes dir
Tool index — every .notes tool and its flags: wm:TOOLS.md
"""
import importlib.util
import json
import os
import re
import subprocess
import sys

from stream_layout import STREAM_DIR, TODO_ID

BRICKS = {
    "command", "service", "flow", "gateway",
    "server", "consumer", "policy", "scheduler", "wiring",
}
MARKS = {"+", "~", "-"}
TYPES = {
    "new behavior", "signature change", "wiring", "call-site migration",
    "rename", "move", "deletion", "test", "generated",
}
APPROVALS = {"inherit", "increment", "todo", "none"}
# `size` - the PR the TODO becomes, read off two counts in the agent half. The letter is the
# first band holding BOTH counts, so the wider dimension wins. `L` has no ceiling: the ceilings
# that stop a TODO growing are the 10-increment budget and the 550-line human half.
SIZE_BANDS = [("S", 3, 3), ("M", 8, 6), ("L", None, None)]
SIZES = {letter for letter, _, _ in SIZE_BANDS}
WORKSPACES = {"inherit", "in-place", "worktree"}
RISK_COLORS = {"red", "yellow", "green"}
LEGACY_RISK_SCORES = {"1", "2", "3", "4", "5"}
MAX_INCREMENTS = 10

HUMAN_ORDER = ["Outcome", "Components", "Flow changes", "Increments"]
FLOW_MARKER = re.compile(r"#\s*(\+|~ was:|- \S|moved, was:)")
FLOW_STEP = re.compile(r"^\s*```python\s*$")
AGENT_ORDER = [
    "Files",
    "Pre-reads (MUST read before editing)", "Manual test",
    "Gotchas",
]
AGENT_OPTIONAL = {"Gotchas"}
AGENT_BANNED = ("Changes", "Increments", "Surface")
INCREMENT_KEYS = ("landed", "change", "extends", "surprises")
MAX_SUMMARY_SENTENCES = 3
READER_CHECK = "> **Check:**"
PACKAGE_LINE = re.compile(r"^\*`[^`]+`\*$")
SYMBOL_GROUP = re.compile(r"^#### +(?:func|type) +(`[^`]+`)")
MAX_SURPRISES = 7
FILES_INCREMENTS = re.compile(r"\binc\s+(\d+\.\d+(?:\s*,\s*\d+\.\d+)*)")
SPEC_BANNED = ["Design Decisions", "Open Questions", "Implementation Guidelines"]

# A skip or a `none` level that names no concrete reason. Lowercased substring match.
EMPTY_REASONS = [
    "covered by the unit test", "covered by unit test", "covered by unit tests",
    "covered by autotest", "covered by tests", "covered by existing tests",
    "no manual step needed", "trivial", "no e2e harness", "will add later",
    "not needed", "n/a",
]

H1 = re.compile(r"^# +(.+?)\s*$")
H2 = re.compile(r"^## +(.+?)\s*$")
H3 = re.compile(r"^### +(.+?)\s*$")
INCREMENT = re.compile(r"^### +(\d+\.\d+)\. +(.+?)\s*$")
COMMIT_HEAD = re.compile(r"^### +Commit +\d+\s*$")
BULLET_KEY = re.compile(r"^\s*[-*]\s*\*\*([^:*]+):?\*\*:?\s*(.*)$")
LEVEL = re.compile(r"^\s*[-*]?\s*\*\*?(Unit|E2E)\*?\*?:?\s*(.*)$", re.IGNORECASE)
TABLE_ROW = re.compile(r"^\s*\|(.+)\|\s*$")
TABLE_RULE = re.compile(r"^\s*\|[\s:|-]+\|?\s*$")
TODO_REF = re.compile(rf"\bTODO-({TODO_ID})\b")
TODO_FILE = re.compile(rf"TODO-({TODO_ID})(?:\.(agent|test))?\.md")
LEDGER_STREAM = re.compile(r"^### +Stream +S(\d+)\s+—\s+(\S+)\s*$")
LEDGER_TODO = re.compile(rf"^#### +TODO-({TODO_ID})\s*$")
PLAN_STREAM = re.compile(r"^S(\d+)\b")
PROGRESS = re.compile(r"^(\d+)\s*/\s*(\d+)$")
CODE_CALL = re.compile(r"`[A-Za-z_][\w.]*\([^`]*\)`")
LANDED = re.compile(r"^\s*[`*]*(yes|no)\b", re.IGNORECASE)


def todo_order(todo_id):
    """Sort key: the stream, then the position in its stack."""
    return tuple(int(x) for x in re.findall(r"\d+", todo_id))


def stream_of(todo_id):
    return todo_order(todo_id)[0]


def ledger_streams(lines):
    """The `### Stream S<s> — <slug>` blocks of the ledger, each with its TODO ids in stack order.

    A `#### TODO-` heading above the first stream heading lands in a stream with id None."""
    streams = [{"id": None, "slug": "", "scenario": False, "e2e": False, "todos": []}]
    fenced = False
    for line in lines:
        if line.lstrip().startswith("```"):
            fenced = not fenced
            continue
        if fenced:
            continue
        if m := LEDGER_STREAM.match(line):
            streams.append({"id": int(m.group(1)), "slug": m.group(2),
                            "scenario": False, "e2e": False, "todos": []})
        elif m := LEDGER_TODO.match(line):
            streams[-1]["todos"].append(m.group(1))
        elif line.startswith("**Scenario:**"):
            streams[-1]["scenario"] = True
        elif line.startswith("**E2E:**"):
            streams[-1]["e2e"] = True
    return [s for s in streams if s["id"] is not None or s["todos"]]


def ledger_rows(notes):
    """The TODO ids spec.md's ledger declares — None when it has no ledger."""
    lines = read(os.path.join(notes, "spec.md"))
    if lines is None:
        return None
    found = {n for s in ledger_streams(lines) for n in s["todos"]}
    return found or None


def pastes_code(text):
    """A summary that pastes a declaration, not one that names a call in a sentence."""
    if "```" in text:
        return True
    for snippet in re.findall(r"`([^`]+)`", text):
        if re.search(r"\b(func|def|fn|class|interface|type)\s+\w+", snippet):
            return True
    return False


class Findings:
    """Every check registers here — a pass leaves a row too."""

    def __init__(self):
        self.checks = []

    def check(self, cid, title):
        row = {"id": cid, "title": title, "findings": []}
        self.checks.append(row)
        return row

    def fail(self, row, where, message, remedy=""):
        row["findings"].append({"where": where, "message": message, "remedy": remedy})

    @property
    def failed(self):
        return [c for c in self.checks if c["findings"]]


def read(path):
    try:
        return open(path, encoding="utf-8", errors="replace").read().splitlines()
    except OSError:
        return None


def frontmatter(lines):
    if not lines or lines[0].strip() != "---":
        return {}, lines
    for i in range(1, len(lines)):
        if lines[i].strip() == "---":
            body = lines[i + 1:]
            fm = {}
            for line in lines[1:i]:
                if ":" in line:
                    k, _, v = line.partition(":")
                    fm[k.strip()] = v.strip()
            return fm, body
    return {}, lines


def headings(lines, pattern=H2):
    """[(lineno, title)] — outside fenced code."""
    out, fenced = [], False
    for n, line in enumerate(lines, 1):
        if line.lstrip().startswith("```"):
            fenced = not fenced
            continue
        if fenced:
            continue
        m = pattern.match(line)
        if m:
            out.append((n, m.group(1).strip()))
    return out


def section(lines, name):
    """The body lines under `## name`, up to the next H2."""
    out, inside, fenced = [], False, False
    for line in lines:
        if line.lstrip().startswith("```"):
            fenced = not fenced
            if inside:
                out.append(line)
            continue
        if not fenced:
            m = H2.match(line)
            if m:
                inside = m.group(1).strip() == name
                continue
        if inside:
            out.append(line)
    return out


def section_span(lines, name):
    """The 0-based indexes of the lines under `## name`, up to the next H2."""
    out, inside, fenced = [], False, False
    for i, line in enumerate(lines):
        if line.lstrip().startswith("```"):
            fenced = not fenced
        elif not fenced and (m := H2.match(line)):
            inside = m.group(1).strip() == name
            continue
        if inside:
            out.append(i)
    return out


def table_rows(lines):
    """Body rows of the first markdown table in `lines`, each a list of cells."""
    rows, seen_rule = [], False
    for line in lines:
        if TABLE_RULE.match(line):
            seen_rule = True
            continue
        m = TABLE_ROW.match(line)
        if not m:
            if rows and seen_rule:
                break
            continue
        cells = [c.strip() for c in m.group(1).split("|")]
        if seen_rule:
            rows.append(cells)
    return rows


def has_reason(text):
    body = text.split("—", 1)[-1] if "—" in text else text
    body = body.split("-", 1)[-1] if body is text and "-" in text else body
    body = body.strip(" .:")
    if len(body) < 12:
        return False
    low = body.lower()
    return not any(bad in low for bad in EMPTY_REASONS)


# ---------------------------------------------------------------- corpus

def todo_pairs(notes):
    """Every TODO file under the notes dir, wherever it sits; B17 judges the place."""
    pairs = {}
    for root, dirs, names in os.walk(notes):
        dirs[:] = sorted(d for d in dirs if d != "archived" and not d.startswith("."))
        for name in sorted(names):
            m = TODO_FILE.fullmatch(name)
            if not m:
                continue
            slot = m.group(2) or "human"
            pairs.setdefault(m.group(1), {})[slot] = os.path.join(root, name)
    return pairs


def stream_dirs(notes):
    """{stream number: folder path} for every `stream-<s>-<slug>` folder of the notes dir."""
    found = {}
    for name in sorted(os.listdir(notes)):
        m = STREAM_DIR.fullmatch(name)
        if m and os.path.isdir(os.path.join(notes, name)):
            found.setdefault(int(m.group(1)), []).append(os.path.join(notes, name))
    return found


# ---------------------------------------------------------------- checks

def check_budgets(notes, f):
    row = f.check("A1", "budgets and misplaced sections (budget-sweep.sh)")
    root = os.environ.get("CLAUDE_PLUGIN_ROOT") or os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    sweep = os.path.join(root, "bin", "budget-sweep.sh")
    if not os.path.isfile(sweep):
        f.fail(row, sweep, "budget-sweep.sh not found", "check CLAUDE_PLUGIN_ROOT")
        return
    proc = subprocess.run([sweep, notes], capture_output=True, text=True)
    if proc.returncode != 0:
        for line in (proc.stdout + proc.stderr).splitlines():
            if line.strip():
                f.fail(row, notes, line.strip())


def check_rules(notes, f):
    row = f.check("A2", "every live ADR passes wm-constraints.py --check")
    script = os.path.expanduser("~/.claude/scripts/wm-constraints.py")
    adr = os.path.join(notes, "adr")
    if not os.path.isfile(script) or not os.path.isdir(adr):
        row["skipped"] = "no adr/ dir" if not os.path.isdir(adr) else "wm-constraints.py absent"
        return
    proc = subprocess.run(["python3", script, adr, "--check"], capture_output=True, text=True)
    if proc.returncode == 3:
        fixes = {
            "is not proposed or approved": "ask the operator to set status: proposed or approved; the agent never writes the status",
            "has a ## Question section": "move the question to QUESTIONS.md and delete the ADR, or answer it and delete the section",
            "is not architecture or feature": "set kind to architecture or feature",
            "no Property": "add at least one `| Pn | ... |` row to the table under `## Properties`",
            "has a todo: key": "remove the todo: key; write a choice inside one TODO in that TODO (arch:sub-todo.md § Implementation decisions)",
        }
        for line in proc.stdout.splitlines():
            line = line.strip()
            if not line or line.startswith("---"):
                continue
            fix = next((v for k, v in fixes.items() if k in line), "fix the ADR frontmatter (arch:ref-adr-format.md)")
            f.fail(row, adr, line, fix)


def check_open_questions(notes, f):
    row = f.check("A3", "QUESTIONS.md has no open question")
    path = os.path.join(notes, "QUESTIONS.md")
    lines = read(path)
    if lines is None:
        row["skipped"] = "no QUESTIONS.md"
        return
    for line in lines:
        if line.startswith("## "):
            f.fail(row, "QUESTIONS.md", f"open question {line[3:].strip()}", "get the human to answer it, write the answer as an ADR, then delete the section")


def check_spec(notes, pairs, f):
    path = os.path.join(notes, "spec.md")
    lines = read(path)
    row = f.check("A4", "spec.md carries no section that belongs elsewhere")
    if lines is None:
        f.fail(row, path, "spec.md missing", "write the spec before verifying it")
        return
    for _, title in headings(lines):
        if title in SPEC_BANNED:
            f.fail(row, f"spec.md § {title}",
                   "section belongs outside spec.md",
                   "decisions → adr/, patterns → PATTERNS.md")

    row = f.check("A5", "spec.md `approve` is a level impl can read")
    fm, _ = frontmatter(lines)
    if "size" in fm:
        letter = fm["size"].split("#")[0].strip()
        if letter not in SIZES:
            f.fail(row, "spec.md", f"size `{letter}` is not S, M or L", "band the PR")
    if "approve" in fm:
        value = fm["approve"].split("—")[0].split("#")[0].strip()
        if value == "inherit":
            f.fail(row, "spec.md", "approve `inherit` on the spec",
                   "the spec is the level with nothing to inherit from — increment, todo, or none")
        elif value not in APPROVALS:
            f.fail(row, "spec.md", f"approve `{value}` outside {sorted(APPROVALS - {'inherit'})}",
                   "pick one")

    row = f.check("A6", "spec.md `where` names a checkout impl can enter")
    if "where" in fm:
        value = fm["where"].split("—")[0].split("#")[0].strip()
        if value == "inherit":
            f.fail(row, "spec.md", "where `inherit` on the spec",
                   "the spec is the level with nothing to inherit from — in-place or worktree")
        elif value not in WORKSPACES:
            f.fail(row, "spec.md", f"where `{value}` outside {sorted(WORKSPACES - {'inherit'})}",
                   "pick one")

    plan = f.check("B2", "the stream table has one row per ledger stream, its TODOs in stack order, its Waits for the cross-stream depends_on")
    body = section(lines, "Plan")
    if not body:
        f.fail(plan, "spec.md § Plan", "no ## Plan section", "add the stream table")
        return
    rows = {}
    for cells in table_rows(body):
        m = PLAN_STREAM.match(cells[0]) if len(cells) >= 3 else None
        if m:
            rows[int(m.group(1))] = (TODO_REF.findall(cells[1]), set(TODO_REF.findall(cells[2])))
    for stream in ledger_streams(lines):
        s = stream["id"]
        if s is None:
            continue
        if s not in rows:
            f.fail(plan, f"Stream S{s}", "no row in the stream table", f"add `| S{s} {stream['slug']} | ... |`")
            continue
        listed, waits = rows.pop(s)
        if listed != stream["todos"]:
            f.fail(plan, f"Stream S{s}", f"lists {', '.join(listed) or 'no TODO'}, the ledger has {', '.join(stream['todos'])}",
                   "copy the ledger order")
        expected = {ref for n in stream["todos"] if n in pairs
                    for ref in depends_on(pairs[n]) if stream_of(ref) != s}
        if waits != expected:
            f.fail(plan, f"Stream S{s}", f"Waits for {', '.join(sorted(waits, key=todo_order)) or '—'}, the depends_on say "
                   f"{', '.join(sorted(expected, key=todo_order)) or '—'}", "copy the cross-stream depends_on")
    for s in sorted(rows):
        f.fail(plan, f"Stream S{s}", "row in the stream table with no ledger stream", "drop the row, or add the stream")


def depends_on(pair):
    """The TODO ids in the `depends_on` frontmatter of a pair's human half."""
    lines = read(pair["human"]) if "human" in pair else None
    fm, _ = frontmatter(lines or [])
    return TODO_REF.findall(fm.get("depends_on", ""))


def check_streams(notes, pairs, f):
    row = f.check("B15", "ledger streams — each TODO under its own `### Stream S<s>` heading, positions 1..n in stack order, Scenario and E2E lines")
    lines = read(os.path.join(notes, "spec.md")) or []
    seen = set()
    for stream in ledger_streams(lines):
        s = stream["id"]
        if s is None:
            f.fail(row, "spec.md § TODO List", f"{', '.join(stream['todos'])} above the first `### Stream` heading",
                   "put each TODO under its stream heading")
            continue
        where = f"Stream S{s}"
        if s in seen:
            f.fail(row, where, "two ledger headings for one stream", "merge them")
        seen.add(s)
        if not stream["scenario"]:
            f.fail(row, where, "no `**Scenario:**` line", "name the user scenario the stream covers")
        if not stream["e2e"]:
            f.fail(row, where, "no `**E2E:**` line", "name the E2E test that proves the scenario")
        wrong = [n for n in stream["todos"] if stream_of(n) != s]
        if wrong:
            f.fail(row, where, f"{', '.join(wrong)} sit under the heading of another stream", "move them, or renumber")
        positions = [todo_order(n)[1] for n in stream["todos"] if stream_of(n) == s]
        if positions != list(range(1, len(positions) + 1)):
            f.fail(row, where, f"positions {positions} are not 1..{len(positions)} in order",
                   "number the TODOs of a stream from 1 in stack order")

    row = f.check("B17", "stream folders — each has todos/AGENTS.md, each TODO file sits in `stream-<s>-<slug>/todos/`")
    folders = stream_dirs(notes)
    for s, paths in sorted(folders.items()):
        if len(paths) > 1:
            f.fail(row, f"S{s}", f"{len(paths)} folders for one stream: {', '.join(os.path.basename(p) for p in paths)}", "keep one")
        for path in paths:
            if not os.path.isfile(os.path.join(path, "todos", "AGENTS.md")):
                f.fail(row, os.path.relpath(path, notes), "no todos/AGENTS.md", "write the stream's todos/AGENTS.md")
    for n in sorted(pairs, key=todo_order):
        for path in pairs[n].values():
            todos_dir = os.path.dirname(path)
            m = STREAM_DIR.fullmatch(os.path.basename(os.path.dirname(todos_dir)))
            placed = (os.path.basename(todos_dir) == "todos" and m and int(m.group(1)) == stream_of(n)
                      and os.path.dirname(os.path.dirname(todos_dir)) == os.path.normpath(notes))
            if not placed:
                f.fail(row, os.path.relpath(path, notes), f"not in stream-{stream_of(n)}-<slug>/todos/",
                       "move the file into its stream folder")


def check_glossary(notes, f):
    """GL1-GL6 from glossary-lint.py, without code roots: the notes corpus alone."""
    path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "glossary-lint.py")
    spec = importlib.util.spec_from_file_location("glossary_lint", path)
    glossary_lint = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(glossary_lint)
    found, _ = glossary_lint.lint(os.path.abspath(notes), f=f)
    if found is None:
        f.check("GL", "GLOSSARY.md checks")["skipped"] = "no GLOSSARY.md"


def check_pairs_exist(notes, pairs, f):
    row = f.check("B1", "every ledger row is a pair on disk, and every pair a ledger row")
    if not pairs:
        f.fail(row, notes, "no TODO-S<s>-<n>.md found", "write the ledger rows")
        return
    for n in sorted(pairs, key=todo_order):
        if "human" not in pairs[n]:
            f.fail(row, f"TODO-{n}", "agent half with no human half", "the work nobody approved")
        if "agent" not in pairs[n]:
            f.fail(row, f"TODO-{n}", "human half with no agent half", "unimplementable as written")
        if "test" not in pairs[n]:
            f.fail(row, f"TODO-{n}", "no test file", f"write TODO-{n}.test.md with the ## Autotest section")
    ledger = ledger_rows(notes)
    if ledger is None:
        return
    for missing in sorted(ledger - set(pairs), key=todo_order):
        f.fail(row, f"TODO-{missing}", "ledger row with no pair on disk", "write the pair, or drop the row")
    for extra in sorted(set(pairs) - ledger, key=todo_order):
        f.fail(row, f"TODO-{extra}", "pair on disk with no ledger row", "add the row, or delete the pair")


def check_human(n, path, lines, pairs, f, checks):
    label = os.path.basename(path)
    fm, body = frontmatter(lines)

    row = checks["B3"]
    for key in ("status", "type", "depends_on", "risk", "size", "approve", "where"):
        if key not in fm:
            f.fail(row, label, f"frontmatter key `{key}` missing", "required always")
    if "risk" in fm:
        color = fm["risk"].split("#")[0].strip()
        if color not in RISK_COLORS | LEGACY_RISK_SCORES:
            f.fail(row, label, f"risk `{color}` is not red, yellow, or green", "take the worst of reach, flow, recovery")
    if "size" in fm:
        letter = fm["size"].split("#")[0].strip()
        if letter not in SIZES:
            f.fail(row, label, f"size `{letter}` is not S, M or L", "band the PR")
    if "approve" in fm:
        value = fm["approve"].split("—")[0].split("#")[0].strip()
        if value not in APPROVALS:
            f.fail(row, label, f"approve `{value}` outside {sorted(APPROVALS)}", "pick one")
    if "where" in fm:
        value = fm["where"].split("—")[0].split("#")[0].strip()
        if value not in WORKSPACES:
            f.fail(row, label, f"where `{value}` outside {sorted(WORKSPACES)}", "pick one")
    if "type" in fm:
        kind = fm["type"].split("#")[0].strip()
        if kind not in TYPES:
            f.fail(row, label, f"type `{kind}` outside {sorted(TYPES)}", "pick one change kind")
    for ref in TODO_REF.findall(fm.get("depends_on", "")):
        if ref not in pairs:
            f.fail(row, label, f"depends_on names TODO-{ref}, which is not in the ledger", "fix the edge")
        if ref == n:
            f.fail(row, label, "depends_on names itself", "remove the edge")
        elif stream_of(ref) == stream_of(n) and todo_order(ref) >= todo_order(n):
            f.fail(checks["B16"], label, f"depends_on names TODO-{ref} of the same stream, which is not earlier in the stack",
                   "move the symbol to an earlier TODO, or reorder the stack")

    row = checks["B4"]
    found = [t for _, t in headings(body)]
    order = [t for t in found if t in HUMAN_ORDER]
    for name in HUMAN_ORDER:
        if name not in found:
            f.fail(row, label, f"`## {name}` missing", "required always")
    if order != [t for t in HUMAN_ORDER if t in order]:
        f.fail(row, label, f"sections out of order: {' → '.join(order)}",
               " → ".join(HUMAN_ORDER))
    for ref in TODO_REF.findall("\n".join(section(body, "Prerequisites"))):
        if ref not in pairs:
            f.fail(row, label, f"Prerequisites names TODO-{ref}, which is not in the ledger", "fix the From cell")
        elif ref not in TODO_REF.findall(fm.get("depends_on", "")):
            f.fail(row, label, f"Prerequisites names TODO-{ref}, absent from depends_on",
                   "add the edge to depends_on")
        elif stream_of(ref) == stream_of(n) and todo_order(ref) >= todo_order(n):
            f.fail(row, label, f"Prerequisites names TODO-{ref}, which is not earlier in the stack",
                   "move the symbol to an earlier TODO, or reorder the stack")
    for name in HUMAN_ORDER + ["New terms", "Prerequisites"]:
        if name in found:
            first = next((l.strip() for l in section(body, name) if l.strip()), "")
            if not first.startswith(READER_CHECK):
                f.fail(row, label, f"`## {name}` does not open with a `{READER_CHECK}` line",
                       "copy the section's reader check from the change-review skill")
    if "Deviations" in found and fm.get("status") == "todo":
        f.fail(row, label, "`## Deviations` written at status todo", "impl writes it, never arch")
    if "Deviations" in found:
        for i, line in enumerate(section(body, "Deviations"), 1):
            text = line.strip()
            if not text.startswith("|") or set(text) <= set("|- "):
                continue
            cells = [c.strip() for c in text.strip("|").split("|")]
            if cells[:1] == ["What"]:
                continue
            if len(cells) < 3 or not cells[2]:
                f.fail(row, label, f"`## Deviations` row {i} has no Why: {cells[0]}",
                       "write the reason the approved version lost in the Why column")
    tail = [l for l in body if l.strip()]
    if not tail or f"TODO-{n}.agent.md" not in tail[-1]:
        f.fail(row, label, "last line is not the link to the agent half",
               f"**Agent:** [TODO-{n}.agent.md](TODO-{n}.agent.md)")
    if not any(f"TODO-{n}.test.md" in l for l in tail[-3:]):
        f.fail(row, label, "no link to the test file above the agent-half link",
               f"**Tests:** [TODO-{n}.test.md](TODO-{n}.test.md)")

    row = checks["B5"]
    comps, mains, roots, fenced = 0, 0, 0, False
    for line in section(body, "Components"):
        if line.lstrip().startswith("```"):
            fenced = not fenced
            continue
        if not fenced or "#" not in line:
            continue
        name = line.split("#", 1)[0].strip(" │├└─|+~`-").strip()
        note = line.split("#", 1)[1].strip()
        if note.startswith("OWNS"):
            roots += 1
            continue
        if "·" not in note:
            continue  # a member line: one method, field, or case, and no brick/part
        head = note.split("—", 1)
        fields = [line[:1]] + [c.strip().lower() for c in head[0].split("·")]
        comps += 1
        if len(fields) != 3 or len(head) < 2 or not head[1].strip():
            f.fail(row, label, f"{name}: line is not `<mark> <tree> # brick · part — role`",
                   "~ ├── Handler  # server · main — one sentence on its slice of the job")
            continue
        mark, brick, part = fields
        if mark not in MARKS:
            f.fail(row, label, f"{name}: mark `{mark}` outside {sorted(MARKS)}", "the `## Flow changes` marker: + new, ~ changed, - gone")
        if brick not in BRICKS:
            f.fail(row, label, f"{name}: `{brick}` is not a brick", f"one of {sorted(BRICKS)}")
        if part == "main":
            mains += 1
        elif part != "supporting":
            f.fail(row, label, f"{name}: part `{part}` is not main/supporting", "")
    if not comps:
        f.fail(row, label, "`## Components` draws no component tree",
               "one tree per package, one node per symbol touched")
    elif not roots:
        f.fail(row, label, "no package root carries `# OWNS`",
               "the root is the package path, and says what the package owns")
    if comps and mains != 1:
        f.fail(row, label, f"{mains} components marked `main`", "exactly one component carries the Outcome")

    check_increments(label, body, f, checks)

    row = checks["B12"]
    flow = [l for l in section(body, "Flow changes") if l.strip() and not l.lstrip().startswith(">")]
    head = flow[0].strip() if flow else ""
    if head.lower().startswith("none"):
        if not has_reason(head):
            f.fail(row, label, f"Flow changes: `none` with no concrete reason — `{head[:60]}`",
                   "name why no running path changes")
    elif not any(H3.match(l) for l in flow):
        f.fail(row, label, "`## Flow changes` has no `### <flow>` heading", "one H3 per flow, or `none — <reason>`")
    elif not any(FLOW_STEP.match(l) for l in flow):
        f.fail(row, label, "`## Flow changes` has no ```python pseudocode block", "one ```python block per flow")
    elif not any(FLOW_MARKER.search(l) for l in flow):
        f.fail(row, label, "`## Flow changes` marks no line as changed",
               "end each changed line with `# +`, `# ~ was: …`, `# - …`, or `# moved, was: …` — or write `none — <reason>`")


def increment_blocks(body):
    """Map each `### <c>.<i>.` under `## Increments` to its lines, in file order.

    A `### Commit <c>` section ends the increment before it and belongs to no increment.
    """
    numbers, blocks, current = [], {}, None
    for line in section(body, "Increments"):
        m = INCREMENT.match(line)
        if m:
            current = m.group(1)
            numbers.append(current)
            blocks[current] = []
        elif COMMIT_HEAD.match(line):
            current = None
        elif current is not None:
            blocks[current].append(line)
    return numbers, blocks


def check_increments(label, body, f, checks):
    row = checks["B6"]
    if any(t == "Surface" for _, t in headings(body)):
        f.fail(row, label, "`## Surface` present", "each increment carries its own diff under `## Increments`")
    inside = set(section_span(body, "Increments"))
    for i, line in enumerate(body):
        if line.strip().startswith("```diff") and i not in inside:
            f.fail(row, label, f"```diff outside `## Increments` at line {i + 1}",
                   "move it under the increment that lands it")

    numbers, blocks = increment_blocks(body)
    for k, lines in blocks.items():
        check_symbol_groups(lines, row, f"{label} § increment {k}", f)

    row = checks["B9"]
    if not numbers:
        f.fail(row, label, "`## Increments` has no increments", "one H3 per increment")
    per_commit = {}
    for k in numbers:
        per_commit.setdefault(k.split(".")[0], []).append(k)
    for c, ks in per_commit.items():
        if len(ks) > MAX_INCREMENTS:
            f.fail(row, label, f"commit {c} has {len(ks)} increments, budget is {MAX_INCREMENTS}",
                   "cut a second commit, or split the TODO")
    for k, lines in blocks.items():
        keys = {}
        for line in lines:
            m = BULLET_KEY.match(line)
            if m:
                keys.setdefault(m.group(1).strip().lower(), m.group(2).strip())
        where = f"{label} § increment {k}"
        for needed in INCREMENT_KEYS:
            if not any(key.startswith(needed) for key in keys):
                f.fail(row, where, f"no **{needed.title()}**", "required per increment")
        if any(key.startswith("files") for key in keys):
            f.fail(row, where, "**Files** in an increment", "paths live in the agent half's `## Files`")
        landed = next((v for key, v in keys.items() if key.startswith("landed")), "")
        if landed and not LANDED.match(landed):
            f.fail(row, where, f"Landed `{landed}` is not yes or no",
                   "`no` until the increment is in the commit, then `yes`")
        kind = next((v for key, v in keys.items() if key.startswith("change")), "").strip(" .`*").lower()
        if kind and kind not in TYPES:
            f.fail(row, where, f"Change `{kind}` outside {sorted(TYPES)}",
                   "pick one change kind (impl:ref-change-types.md)")
        extends = next((v for key, v in keys.items() if key.startswith("extends")), "").strip(" .`*")
        if extends.lower().startswith("new") and "checked" not in extends.lower():
            f.fail(row, where, f"Extends `{extends}` is `new` with no symbol checked",
                   "`new — checked <A>, <B>: <why none fits>`, or name the existing symbol it grows")
        check_summary(lines, row, where, f)
        check_surprises(lines, row, where, f)


def check_symbol_groups(lines, row, where, f):
    """One `#### func <name>` or `#### type <name>` group per changed symbol, each with its Surface."""
    if any((m := BULLET_KEY.match(l)) and m.group(1).strip().lower().startswith("surface") for l in lines):
        f.fail(row, where, "a **Surface** bullet",
               "one `#### func <name>` or `#### type <name>` group per changed symbol, each with its diff")
    groups = symbol_groups(lines)
    if not groups:
        f.fail(row, where, "no symbol group",
               "one `#### func <name>` or `#### type <name>` group per changed symbol")
    for name, group in groups.items():
        group_where = f"{where} § {name}"
        text = " ".join(l.strip() for l in group if l.strip())
        diffs = [l for l in group if l.strip().startswith("```diff")]
        fences = [l for l in group if l.strip().startswith("```")]
        if len(diffs) > 1:
            f.fail(row, group_where, "more than one ```diff block", "one diff per symbol")
        if fences:
            continue
        none_at = text.lower().find("surface: none")
        if none_at < 0:
            f.fail(row, group_where, "no Surface",
                   "one ```diff, a plain contract block, or `Surface: none — <reason>`")
        elif not has_reason(text[none_at + len("surface: none"):]):
            f.fail(row, group_where, "Surface `none` with no concrete reason", "`Surface: none — <reason>`")


def symbol_groups(lines):
    """Map each `#### func <name>` or `#### type <name>` heading of one increment to its lines."""
    groups, current = {}, None
    for line in lines:
        m = SYMBOL_GROUP.match(line)
        if m:
            current = m.group(1).strip()
            groups[current] = []
        elif current is not None:
            groups[current].append(line)
    return groups


def check_summary(lines, row, where, f):
    """The italic package line under the heading, then a paragraph of one to three sentences, no code."""
    rest = [l for l in lines if l.strip()]
    if not rest or not PACKAGE_LINE.match(rest[0].strip()):
        f.fail(row, where, "no package line under the heading",
               "the package as italic code: *`pkg/auth`*")
    else:
        lines = lines[lines.index(rest[0]) + 1:]
    text = []
    for line in lines:
        s = line.strip()
        if not s:
            if text:
                break
            continue
        if s.startswith((">", "-", "*", "```", "|")):
            break
        text.append(s)
    summary = " ".join(text)
    if not summary:
        f.fail(row, where, "no summary paragraph under the heading",
               "one to three sentences: what the increment brings; `Before, … Now, …` for a change")
        return
    sentences = [s for s in re.split(r"(?<=[.!?])\s+", summary) if s]
    if len(sentences) > MAX_SUMMARY_SENTENCES:
        f.fail(row, where, f"summary has {len(sentences)} sentences, budget is {MAX_SUMMARY_SENTENCES}",
               "move the detail into **Surprises**")
    if pastes_code(summary):
        f.fail(row, where, "summary carries a signature",
               "the signature belongs to the increment's **Surface** diff")


def check_surprises(lines, row, where, f):
    """`**Surprises:**` holds one to seven nested bullets, or `none — <reason>`."""
    at = next((i for i, l in enumerate(lines)
               if (m := BULLET_KEY.match(l)) and m.group(1).strip().lower().startswith("surprises")), None)
    if at is None:
        return
    value = BULLET_KEY.match(lines[at]).group(2).strip()
    items = []
    for line in lines[at + 1:]:
        if re.match(r"^\s{2,}[-*] +\S", line):
            items.append(line.strip()[2:].strip())
        elif line.strip():
            break
    if value.lower().startswith("none") or (len(items) == 1 and items[0].lower().startswith("none")):
        reason = value if value else items[0]
        if not has_reason(reason):
            f.fail(row, where, "Surprises `none` with no concrete reason", "`none — <why nothing reads the new code yet>`")
        return
    if not items:
        f.fail(row, where, "**Surprises** has no nested bullet",
               "one to seven details a reader would otherwise find only in the code")
    elif len(items) > MAX_SURPRISES:
        f.fail(row, where, f"{len(items)} surprises, budget is {MAX_SURPRISES}",
               f"keep the {MAX_SURPRISES} a reader would miss first, or split the increment")


def check_tests(n, path, lines, pairs, f, checks):
    label = os.path.basename(path)
    row = checks["B13"]
    if lines and lines[0].strip() == "---":
        f.fail(row, label, "test file has frontmatter", "status lives in the human half alone")
    first = next((l for l in lines if l.strip() and not l.startswith("# ")), "")
    if f"TODO-{n}.md" not in first:
        f.fail(row, label, "first line under the title is not the link back to the human half",
               f"**Design:** [TODO-{n}.md](TODO-{n}.md)")
    if not any(t == "Autotest" for _, t in headings(lines)):
        f.fail(row, label, "`## Autotest` missing", "the test file holds it, always")

    row = checks["E1"]
    auto = section(lines, "Autotest")
    levels = {}
    current = None
    for line in auto:
        head = H3.match(line)
        m = head or LEVEL.match(line)
        name = (m.group(1) if m else "").strip().rstrip(":").lower()
        if m and name in ("unit", "e2e"):
            current = name.upper()
            levels[current] = ["" if head else m.group(2)]
        elif head:
            current = None
        elif current:
            levels[current].append(line)
    for level in ("UNIT", "E2E"):
        key = "Unit" if level == "UNIT" else "E2E"
        if level not in levels:
            f.fail(row, label, f"Autotest has no `{key}` level", "both levels, always")
            continue
        first = next((l.strip() for l in levels[level] if l.strip()), "")
        if not first.lower().startswith("none") and not first.startswith(READER_CHECK):
            f.fail(row, label, f"Autotest {key} does not open with a `{READER_CHECK}` line",
                   "copy the level's reader check from arch:examples/todo-test.md")
        text = "\n".join(levels[level])
        head = levels[level][0].strip()
        if head.lower().startswith("none"):
            if not has_reason(head):
                f.fail(row, label, f"Autotest {key}: `none` with no concrete reason — `{head[:60]}`",
                       "name what makes the level impossible")
            for ref in TODO_REF.findall(head):
                if ref not in pairs:
                    f.fail(row, label, f"Autotest {key} defers to TODO-{ref}, which is not in the ledger", "")
            continue
        keys = {m.group(1).strip().lower() for m in
                (BULLET_KEY.match(l) for l in levels[level]) if m}

        def has_key(name):
            return any(k.startswith(name) for k in keys)

        if not has_key("command"):
            f.fail(row, label, f"Autotest {key} has no **Command**", "one runnable shell command")
        if not has_key("cases"):
            f.fail(row, label, f"Autotest {key} has no **Cases**", "≥1 input → expected sentence")
        elif not re.search(r"→|->", text):
            f.fail(row, label, f"Autotest {key} Cases carry no `input → expected`", "write the case")
        if re.search(r"\bTBD\b", text, re.IGNORECASE) or any(
                l.strip().strip("-* ") in ("...", "…") for l in levels[level]):
            f.fail(row, label, f"Autotest {key} left as TBD", "fill it")


def increment_count(human_lines):
    return len(increment_ids(human_lines))


def increment_ids(human_lines):
    return {m.group(1) for m in (INCREMENT.match(l) for l in section(human_lines, "Increments")) if m}


def landed_count(human_lines):
    """How many increments carry `**Landed:** yes` — the markers `<approved>` indexes."""
    done = 0
    for line in section(human_lines, "Increments"):
        m = BULLET_KEY.match(line)
        if m and m.group(1).strip().lower().startswith("landed"):
            if LANDED.match(m.group(2)) and m.group(2).strip(" `*").lower().startswith("yes"):
                done += 1
    return done


def files_count(agent_lines):
    """Paths in the agent half `## Files` - one of the two counts `size` bands."""
    return len([l for l in section(agent_lines, "Files") if re.match(r"^\s*[-*]\s*`", l)])


def size_band(files, increments):
    for letter, max_files, max_increments in SIZE_BANDS:
        if max_files is None or (files <= max_files and increments <= max_increments):
            return letter
    return "L"


def check_size(human_path, human_lines, agent_lines, f, checks):
    row = checks["B14"]
    where = os.path.basename(human_path)
    fm, _ = frontmatter(human_lines)
    letter = fm.get("size", "").split("#")[0].strip()
    if letter not in SIZES:
        return
    files, increments = files_count(agent_lines), increment_count(human_lines)
    if not files or not increments:
        return
    counted = size_band(files, increments)
    if counted != letter:
        f.fail(row, where,
               f"size `{letter}` but the agent half carries {files} file(s) and "
               f"{increments} increment(s), which band `{counted}`",
               f"write `size: {counted}`, or cut the row until it is a {letter}")


def check_progress(n, human_path, human_lines, agent_lines, f, checks):
    where = os.path.basename(human_path)
    row = checks["B11"]
    fm, _ = frontmatter(human_lines)
    total = increment_count(human_lines)

    if "increment" not in fm:
        f.fail(row, where, "frontmatter key `increment` missing",
               f"`increment: 0/{total}` at authoring, then one step per approved increment")
        return
    value = fm["increment"].split("#")[0].strip()
    m = PROGRESS.match(value)
    if not m:
        f.fail(row, where, f"increment `{value}` is not `<done>/<total>`", "count the approved increments")
        return

    done, claimed = int(m.group(1)), int(m.group(2))
    if total and claimed != total:
        f.fail(row, where, f"increment total {claimed} but `## Increments` has {total}",
               "set the total to the increment count")
    if done > claimed:
        f.fail(row, where, f"increment {done}/{claimed} counts more done than there are", "")

    marked = landed_count(human_lines)
    if total and marked != done:
        f.fail(row, where,
               f"increment says {done} approved, `## Increments` marks {marked} `**Landed:** yes`",
               "impl writes both in the same step — one of them was missed")

    for line in section(agent_lines, "Files"):
        m = FILES_INCREMENTS.search(line)
        ids = increment_ids(human_lines)
        for ref in (x.strip() for x in (m.group(1).split(",") if m else [])):
            if ids and ref not in ids:
                f.fail(checks["B10"], where, f"Files names inc {ref}, which `## Increments` does not have",
                       "map each path to an increment that exists")

    status = fm.get("status", "").split("#")[0].strip()
    if status == "todo" and done != 0:
        f.fail(row, where, f"status todo with increment {done}/{claimed}",
               "no increment is applied before impl starts")
    if status in ("verify", "done") and done != claimed:
        f.fail(row, where, f"status {status} with increment {done}/{claimed}",
               "every increment is in the commit before the TODO leaves impl")


def check_agent(n, path, lines, f, checks):
    where = os.path.basename(path)

    row = checks["B7"]
    if lines and lines[0].strip() == "---":
        f.fail(row, where, "agent half has frontmatter", "status lives in the human half alone")
    first = next((l for l in lines if l.strip()), "")
    if f"TODO-{n}.md" not in first and not first.startswith("# "):
        f.fail(row, where, "first line is not the link back to the human half",
               f"**Design:** [TODO-{n}.md](TODO-{n}.md)")
    found = [t for _, t in headings(lines)]
    for name in AGENT_ORDER:
        if name not in found and name not in AGENT_OPTIONAL:
            alt = name.split(" (")[0]
            if alt not in found:
                f.fail(row, where, f"`## {name}` missing", "required always")
    present = [t for t in found if t in AGENT_ORDER]
    if present != [t for t in AGENT_ORDER if t in present]:
        f.fail(row, where, f"sections out of order: {' → '.join(present)}", " → ".join(AGENT_ORDER))
    for name in AGENT_BANNED:
        if name in found:
            f.fail(row, where, f"`## {name}` in the agent half", "increments live in the human half's `## Increments`")
    if any(l.strip().startswith("```diff") for l in lines):
        f.fail(row, where, "```diff in the agent half", "every diff sits under its increment in `## Increments`")

    row = checks["B8"]
    if "Constraints" in found:
        f.fail(row, where, "`## Constraints` in the agent half", "delete it — `todos/AGENTS.md` names wm-constraints.py once")

    row = checks["B10"]
    for line in section(lines, "Files"):
        m = re.match(r"^\s*[-*]\s*`([^`]+)`", line)
        if m and ("*" in m.group(1) or m.group(1).rstrip().endswith("/")):
            f.fail(row, where, f"Files entry `{m.group(1)}` is a glob or a directory", "concrete paths only")
        if m and not FILES_INCREMENTS.search(line):
            f.fail(row, where, f"Files entry `{m.group(1)}` names no increment",
                   "`- `path` — create|modify — inc <c>.<i>[, <c>.<i>…]`")

    row = checks["E2"]
    manual = "\n".join(section(lines, "Manual test")).strip()
    low = manual.lower()
    if not manual:
        f.fail(row, where, "`## Manual test` empty", "steps + expected, or `skip — reason: <concrete>`")
    elif "skip" in low.split("\n")[0][:40]:
        if not has_reason(manual.split("\n")[0]):
            f.fail(row, where, f"Manual test skipped with no concrete reason — `{manual.splitlines()[0][:60]}`",
                   "name the reason a human step buys nothing")
    elif "tbd" in low:
        f.fail(row, where, "Manual test left as TBD", "fill it")


def run(notes, as_json=False, quiet=False):
    if not os.path.isdir(notes):
        print(f"spec-lint: no notes dir at '{notes}'", file=sys.stderr)
        return 2

    notes = os.path.normpath(notes)
    f = Findings()
    pairs = todo_pairs(notes)

    check_budgets(notes, f)
    check_rules(notes, f)
    check_open_questions(notes, f)
    check_spec(notes, pairs, f)
    check_pairs_exist(notes, pairs, f)
    check_streams(notes, pairs, f)
    check_glossary(notes, f)

    checks = {
        "B3": f.check("B3", "human half frontmatter — keys, risk color, size S/M/L, approve, where, type, depends_on"),
        "B4": f.check("B4", "human half sections — present, ordered, link out, each deviation has a Why"),
        "B5": f.check("B5", "Components — one tree per package, brick, mark, exactly one main"),
        "B6": f.check("B6", "every increment carries its surface — one diff, a contract block, or `none` with a reason; no diff outside `## Increments`"),
        "B12": f.check("B12", "Flow changes — flows as ```python pseudocode with a marked change, or `none` with a reason"),
        "B13": f.check("B13", "test file — no frontmatter, link back, holds ## Autotest"),
        "E1": f.check("E1", "Autotest — Unit and E2E, command + cases or a real reason"),
        "B7": f.check("B7", "agent half sections — present, ordered, no frontmatter, link back, no increments, no diff"),
        "B8": f.check("B8", "no `## Constraints` in the agent half — the rules command lives in the stream's todos/AGENTS.md"),
        "B9": f.check("B9", "increments in `## Increments` — ≤10 per commit (numbering and commit sections: A1), a summary of ≤3 sentences and five keys each, ≤7 Surprises, no Files, valid Landed + Change, no signature in the summary"),
        "B10": f.check("B10", "Files are concrete paths, each mapped to an existing increment"),
        "E2": f.check("E2", "Manual test filled, or skipped with a concrete reason"),
        "B11": f.check("B11", "increment progress — `<done>/<total>`, total matches `## Increments`, done matches the Landed markers and fits status"),
        "B14": f.check("B14", "size — S/M/L, matching the file and increment counts"),
        "B16": f.check("B16", "a depends_on edge of the same stream points to an earlier TODO"),
    }
    for n in sorted(pairs, key=todo_order):
        human, agent = pairs[n].get("human"), pairs[n].get("agent")
        if human:
            lines = read(human) or []
            check_human(n, human, lines, pairs, f, checks)
        if agent:
            lines = read(agent) or []
            check_agent(n, agent, lines, f, checks)
        tests = pairs[n].get("test")
        if tests:
            check_tests(n, tests, read(tests) or [], pairs, f, checks)
        if human and agent:
            human_lines, agent_lines = read(human) or [], read(agent) or []
            check_progress(n, human, human_lines, agent_lines, f, checks)
            check_size(human, human_lines, agent_lines, f, checks)

    if as_json:
        print(json.dumps(f.checks, indent=2))
        return 1 if f.failed else 0

    width = max(len(c["title"]) for c in f.checks) + 2
    print(f"spec-lint {notes} — {len(pairs)} ledger row(s)\n")
    for c in f.checks:
        if c.get("skipped"):
            verdict = f"n/a — {c['skipped']}"
        elif c["findings"]:
            verdict = f"{len(c['findings'])} finding(s)"
        else:
            verdict = "clean"
        print(f"  [{c['id']:>3}] {c['title']:<{width}} {verdict}")
    if f.failed and not quiet:
        print("\nFindings\n")
        for c in f.failed:
            for hit in c["findings"]:
                remedy = f" — {hit['remedy']}" if hit["remedy"] else ""
                print(f"  [{c['id']}] {hit['where']}: {hit['message']}{remedy}")
    return 1 if f.failed else 0


if __name__ == "__main__":
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    if not args:
        print(__doc__)
        sys.exit(2)
    sys.exit(run(args[0], as_json="--json" in sys.argv, quiet="--quiet" in sys.argv))
