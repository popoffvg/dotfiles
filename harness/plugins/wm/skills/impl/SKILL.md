---
name: impl
description: >
  The coding half of the wm flow — every operation that writes source or git history: execute one
  TODO increment by increment (impl), run the whole ledger unattended (auto), close a gap in the
  ADR and then the code (fix), distill a fixup trail and squash-merge (squash), and the commit
  rules all three share (commit). Load it when the `code` skill routes to impl, auto, fix, squash,
  or commit, or when writing code against a TODO body. The message text itself: `commit-message`.
user-invocable: false
background: false
---

# impl — the source-editing operations

The `code` skill routes here; it holds no procedure of its own for these five. Pick the operation,
read its file in `commands/`, follow it.

Before writing any commit message, load the `commit-message` skill — the message contract is not in
this skill.

| Operation | Does | File |
|---|---|---|
| `impl` | Execute one TODO — read context, replan guard, apply the increments and show them for approval as the `approve` key asks, autotest, commit, report. | `commands/sub-impl.md` |
| — | How a shown diff is announced: the nine change types, the typed table per increment, the start point for a whole-TODO read. | `references/ref-change-types.md` |
| `auto` | Unattended run of the whole ledger: arm the `/goal` Stop hook → per TODO (read `LESSONS.md` → impl → the `review:sub-todo.md` review → `squash` the round's fixups → append `LESSONS.md` → `capture-gotcha`) → optional deploy → verify E2E. No per-increment approval. | `commands/sub-auto.md` |
| `fix` | Close a gap (bug / missing / adjust) by fixing the ADR, then the code. | `commands/sub-fix.md` |
| `deliver` | Drive the current version to an open PR without a stop: `/goal` → commit → the review → quality gate → push and open the PR → fix red CI until green. Never merges. | `commands/sub-deliver.md` |
| `squash` | Read the fixup trail → distill gotchas into `GOTCHAS.md` (`capture-gotcha`) → fold each fixup into the commit it fixes, one commit per `### Commit` section, and merge one TODO branch back when `impl` ran under `where: worktree`. Called by hand once per such branch, and by `auto` per TODO. | `commands/sub-squash.md` |
| `commit` | When to commit and how a correction lands (fixups) — shared by `impl`, `auto`, `fix`. The message itself: the `commit-message` skill. | `commands/sub-commit.md` |

## Examples

`examples/change-table.md` is the finished artifact filled with real content — the per-increment
table and the whole-TODO table — and every column and required line carries its own rules as a `>`
block underneath: what it must contain, and when it is wrong. Copy the table the resolved `approve`
key asks for, replace the content, delete the `>` lines. A rule about one column is written there
and nowhere else.

## What these five read

They write source; they design nothing. Everything they read is owned by another skill, and this
skill restates none of it — the map is `wm:INDEX.md`.
