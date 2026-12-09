#!/usr/bin/env python3
"""Print the TODOs of a wm spec as streams, and the git graph of their branches with each TODO on its commit, as JSON for the wm-graph TUI.

A stream is one user scenario: its TODOs sit in `stream-<s>-<slug>/todos/` and form one git-spice stack in position order.
The JSON key `waves` repeats the streams as plain TODO lists, one per stream, for the TUI.
A TODO finds its commit by the `landed as <sha>` of its ledger row, or by a commit subject of its ledger row.
The branches are the spec branch, the branches the ledger names, and the branches of the worktrees in the project dir.

Exit 0 = JSON printed · 1 = no notes dir with stream folders · 2 = usage.
"""

from __future__ import annotations

import argparse
import importlib.util
import json
import re
import subprocess
import sys
from dataclasses import dataclass, field
from pathlib import Path


def load_wm_constraints():
    path = Path(__file__).resolve().with_name("wm-constraints.py")
    spec = importlib.util.spec_from_file_location("wm_constraints", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


WM_CONSTRAINTS = load_wm_constraints()
NOTES_DIR_NAMES = (".notes", "_notes")
TODO_ID = r"S\d+-\d+"
STREAM_DIR = re.compile(r"stream-(\d+)-([a-z0-9][a-z0-9-]*)")
STREAM_TODOS_GLOB = "stream-*/todos"
GRAPH_LINE_LIMIT = 80
FIRST_PARENT_SCAN_LIMIT = 300
UNLABELED_LINE_LIMIT = 10
TODO_LABEL_MARK = "◆ "



@dataclass
class Todo:
    id: str
    title: str
    status: str
    depends_on: list[str]
    increment: str
    prs: list[str]
    stream_slug: str
    commit_subjects: list[str] = field(default_factory=list)
    landed_shas: list[str] = field(default_factory=list)
    ledger_branches: list[str] = field(default_factory=list)
    branch: str = ""

    @property
    def name(self) -> str:
        return f"TODO-{self.id}"

    @property
    def sort_key(self) -> tuple[int, ...]:
        return tuple(int(part) for part in re.findall(r"\d+", self.id))

    @property
    def stream(self) -> int:
        return self.sort_key[0]


@dataclass
class Spec:
    branch: str
    status: str
    drives: str


@dataclass
class Commit:
    sha: str
    subject: str


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("notes_dir", nargs="?", help="wm notes dir with stream-<s>-<slug>/todos/ (default: found from the current dir)")
    parser.add_argument("--repo", help="git checkout of the TODO branches (default: found in the project dir)")
    args = parser.parse_args()
    notes_dir = Path(args.notes_dir) if args.notes_dir else find_notes_dir(Path.cwd())
    if not has_streams(notes_dir):
        sys.exit(f"wm-graph: no {STREAM_TODOS_GLOB}/ dir in {notes_dir}")
    project_dir = project_dir_of(notes_dir)
    repo = Path(args.repo) if args.repo else find_repo(project_dir)

    spec = read_spec(notes_dir / "spec.md")
    todos = read_todos(notes_dir)
    add_ledger_rows(notes_dir / "spec.md", todos)
    graph_scope, graph = commit_graph(repo, project_dir, spec, todos) if repo else ("", [])

    print_json(notes_dir, repo, spec, todos, graph_scope, graph)
    return 0


def find_notes_dir(start: Path) -> Path:
    """The newest notes dir with stream folders: in the start dir, in a notes dir below it or above it, or in a phase dir of one."""
    for base in notes_bases(start.resolve()):
        candidates = [base] if has_streams(base) else [d for d in base.glob("*") if has_streams(d)]
        if candidates:
            return max(candidates, key=lambda d: max(p.stat().st_mtime for p in d.glob(STREAM_TODOS_GLOB)))
    sys.exit(f"wm-graph: no wm notes dir with {STREAM_TODOS_GLOB}/ in or above {start}")


def has_streams(notes_dir: Path) -> bool:
    return any(p.is_dir() for p in notes_dir.glob(STREAM_TODOS_GLOB))


def notes_bases(start: Path) -> list[Path]:
    above = [parent / name for parent in [start, *start.parents] for name in NOTES_DIR_NAMES]
    return [start, *[base for base in above if base.is_dir()]]


def project_dir_of(notes_dir: Path) -> Path:
    resolved = notes_dir.resolve()
    notes_root = next((p for p in [resolved, *resolved.parents] if p.name in NOTES_DIR_NAMES), resolved)
    return notes_root.parent


def find_repo(project_dir: Path) -> Path | None:
    """The project dir or a checkout in it that tracks a remote default branch; the notes dir is a repo of its own and never one."""
    children = sorted(d for d in project_dir.iterdir() if d.is_dir() and d.name not in NOTES_DIR_NAMES)
    return next((d for d in [project_dir, *children] if git(d, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD")), None)


def read_spec(path: Path) -> Spec:
    fields = read_frontmatter(path) if path.is_file() else {}
    return Spec(fields.get("branch", ""), fields.get("status", "?"), fields.get("drives", ""))


def read_todos(notes_dir: Path) -> dict[str, Todo]:
    todos = []
    for path in notes_dir.glob(f"{STREAM_TODOS_GLOB}/TODO-*.md"):
        match = re.fullmatch(rf"TODO-({TODO_ID})\.md", path.name)
        stream_dir = STREAM_DIR.fullmatch(path.parent.parent.name)
        if not match or not stream_dir:
            continue
        fields = read_frontmatter(path)
        todo_id = match.group(1)
        todos.append(Todo(
            id=todo_id,
            title=read_title(path, todo_id),
            status=fields.get("status", "?"),
            depends_on=re.findall(rf"TODO-({TODO_ID})", fields.get("depends_on", "")),
            increment=fields.get("increment", ""),
            prs=re.findall(r"https://\S+/pull/\d+", fields.get("prs", "")),
            stream_slug=stream_dir.group(2),
        ))
    return {todo.id: todo for todo in sorted(todos, key=lambda t: t.sort_key)}


def read_frontmatter(path: Path) -> dict[str, str]:
    return WM_CONSTRAINTS.frontmatter(path.read_text(encoding="utf-8"))


def read_title(path: Path, todo_id: str) -> str:
    heading = re.search(rf"^# TODO-{re.escape(todo_id)}:\s*(.+)$", path.read_text(encoding="utf-8"), re.M)
    return heading.group(1).strip() if heading else ""


def add_ledger_rows(spec_path: Path, todos: dict[str, Todo]) -> None:
    if not spec_path.is_file():
        return
    rows = re.split(rf"^#### TODO-({TODO_ID})\s*$",spec_path.read_text(encoding="utf-8"), flags=re.M)
    for todo_id, body in zip(rows[1::2], rows[2::2]):
        todo = todos.get(todo_id)
        if todo is None:
            continue
        for commit_line in re.findall(r"^\*\*Commit:\*\*(.*)$", body, re.M):
            subjects_part, _, notes_part = commit_line.partition(" — ")
            todo.commit_subjects += re.findall(r"`([^`]+)`", subjects_part)
            todo.landed_shas += re.findall(r"landed as `([0-9a-f]{6,40})`", notes_part)
            todo.ledger_branches += re.findall(r"branch `([^`\s]+)`", notes_part)


def streams_of(todos: dict[str, Todo]) -> dict[int, list[Todo]]:
    """{stream number: its TODOs in stack order}; `todos` is already sorted by stream, then position."""
    streams: dict[int, list[Todo]] = {}
    for todo in todos.values():
        streams.setdefault(todo.stream, []).append(todo)
    return streams


def commit_graph(repo: Path, project_dir: Path, spec: Spec, todos: dict[str, Todo]) -> tuple[str, list[str]]:
    """Label the TODO commits, set each TODO branch, and return what the graph covers and its lines."""
    base = git(repo, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
    branches = candidate_branches(repo, project_dir, spec, todos)
    unmerged = {b: branch_commits(repo, b, base) for b in branches}
    unmerged = {b: commits for b, commits in unmerged.items() if commits}
    labels = todo_labels(repo, todos)
    for branch, commits in sorted(unmerged.items(), key=lambda item: -len(item[1])):
        for commit in commits:
            todo = todo_of_commit(commit, labels)
            if todo:
                todo.branch = branch
    todo_branches = sorted({t.branch for t in todos.values() if t.branch})
    if todo_branches:
        return graph_of_branches(repo, todo_branches, base, labels)
    return first_parent_graph(repo, spec.branch, labels) if spec.branch and git_ref_exists(repo, spec.branch) else ("", [])


def candidate_branches(repo: Path, project_dir: Path, spec: Spec, todos: dict[str, Todo]) -> list[str]:
    named = [spec.branch, *(b for t in todos.values() for b in t.ledger_branches)]
    worktrees = git(repo, "worktree", "list", "--porcelain").split("\n\n")
    in_project = [w for w in worktrees if w.startswith(f"worktree {project_dir}/")]
    worktree_branches = re.findall(r"^branch refs/heads/(.+)$", "\n".join(in_project), re.M)
    return [b for b in dict.fromkeys(named + worktree_branches) if b and git_ref_exists(repo, b)]


def branch_commits(repo: Path, branch: str, base: str) -> list[Commit]:
    if not base:
        return []
    log = git(repo, "log", "--format=%H%x00%s", branch, "--not", base)
    return [Commit(*line.split("\x00", 1)) for line in log.splitlines() if "\x00" in line]


def todo_labels(repo: Path, todos: dict[str, Todo]) -> dict[str, Todo]:
    """Map a full commit sha and a ledger commit subject to its TODO."""
    labels = {}
    for todo in todos.values():
        for sha in todo.landed_shas:
            labels[git(repo, "rev-parse", "--verify", "--quiet", f"{sha}^{{commit}}") or sha] = todo
        for subject in todo.commit_subjects:
            labels[subject] = todo
    return labels


def todo_of_commit(commit: Commit, labels: dict[str, Todo]) -> Todo | None:
    """A subject matches when it ends with the ledger subject: the repo may prefix a ticket, such as `[MILAB-7260]: `."""
    if commit.sha in labels:
        return labels[commit.sha]
    return next((todo for subject, todo in labels.items() if commit.subject.endswith(subject)), None)


def graph_of_branches(repo: Path, branches: list[str], base: str, labels: dict[str, Todo]) -> tuple[str, list[str]]:
    graph = git(repo, "log", "--graph", "--color=always", f"--max-count={GRAPH_LINE_LIMIT}", GRAPH_FORMAT, *branches, "--not", base, "--boundary")
    scope = f"the TODO branches ({len(branches)}), not in {base}, down to the oldest TODO commit"
    return scope, cut_below_oldest_todo([label_graph_line(line, labels) for line in graph.splitlines()])


def first_parent_graph(repo: Path, branch: str, labels: dict[str, Todo]) -> tuple[str, list[str]]:
    graph = git(repo, "log", "--graph", "--first-parent", "--color=always", f"--max-count={FIRST_PARENT_SCAN_LIMIT}", GRAPH_FORMAT, branch)
    scope = f"{branch}, first parent, down to the oldest TODO commit"
    return scope, cut_below_oldest_todo([label_graph_line(line, labels) for line in graph.splitlines()])


def cut_below_oldest_todo(lines: list[str]) -> list[str]:
    labeled = [index for index, line in enumerate(lines) if TODO_LABEL_MARK in line]
    return lines[: labeled[-1] + 2] if labeled else lines[:UNLABELED_LINE_LIMIT]


GRAPH_FORMAT = "--format=%x00%H%x00%s%x00%C(yellow)%h%Creset%x00%C(auto)%d%Creset %C(dim)%ar%Creset"


def label_graph_line(line: str, labels: dict[str, Todo]) -> str:
    """Put the plain label `◆ TODO-S<s>-<n>` before the subject of a TODO commit; the TUI colors it by the TODO status."""
    parts = line.split("\x00")
    if len(parts) != 5:
        return line
    graph_prefix, sha, subject, short_sha, refs_and_age = parts
    todo = todo_of_commit(Commit(sha, subject), labels)
    label = f"{TODO_LABEL_MARK}{todo.name} " if todo else ""
    return f"{graph_prefix}{short_sha} {label}{subject}{refs_and_age}"


def print_json(notes_dir: Path, repo: Path | None, spec: Spec, todos: dict[str, Todo], graph_scope: str, graph: list[str]) -> None:
    streams = [
        {"id": stream, "slug": stack[0].stream_slug, "todos": [{
            "id": t.id, "title": t.title, "status": t.status, "depends_on": t.depends_on,
            "other_spec_deps": [d for d in t.depends_on if d not in todos],
            "increment": t.increment, "prs": t.prs, "branch": t.branch,
        } for t in stack]}
        for stream, stack in streams_of(todos).items()
    ]
    document = {
        "notes_dir": str(notes_dir.resolve()), "repo": str(repo or ""),
        "spec": {"branch": spec.branch, "status": spec.status, "drives": spec.drives},
        "streams": streams, "waves": [s["todos"] for s in streams],
        "graph_scope": graph_scope, "graph": graph,
    }
    json.dump(document, sys.stdout)


def git_ref_exists(repo: Path, ref: str) -> bool:
    return bool(git(repo, "rev-parse", "--verify", "--quiet", ref))


def git(repo: Path, *args: str) -> str:
    result = subprocess.run(["git", "-C", str(repo), *args], capture_output=True, text=True)
    return result.stdout.strip() if result.returncode == 0 else ""


if __name__ == "__main__":
    sys.exit(main())
