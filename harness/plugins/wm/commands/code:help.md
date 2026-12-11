---
name: code:help
description: Show all /code subcommands with one-line descriptions.
---

Print the following table verbatim. No preamble, no commentary, no tool calls — output only the markdown below.

## `/code <subcommand>` — full list

| Subcommand | You need to… |
|---|---|
| `new` *(default)* | Spec pipeline: init the corpus (`AGENTS.md`, `RULES.md` — ask the three rule questions plus the spec's `approve` depth — `PATTERNS.md`), write `spec.md` (if missing) → grill until `QUESTIONS.md` has no open question → group the rows into **streams** and compile the plan with its stream table → **stop at the gate**. Does not write TODO bodies. |
| `todo` | Author the self-contained `todos/TODO-N.md` + `TODO-N.agent.md` pair — human half (frontmatter — including `approve`, `inherit` unless this TODO needs its own review depth — Outcome, Components, **Flow changes**, **Increments** — numbered `<c>.<i>`, each self-contained for review, with its own diff and no file path, grouped into commits by `### Commit` sections), test file (Unit **and** E2E tests, no budget), and agent half (the `wm-constraints.py` pointer line + Files keyed to increments, no diff, unlimited length). Two stages: stage 1 writes the human half with its increments, the test file, and the `GLOSSARY.md` entries, then runs the Goldfish review — fresh reviewers find gaps, the author fixes or contests each one until the reviews converge; each row keeps its result, with the reviewer's paraphrase, in `goldfish/TODO-N/resolve.md` — then stops for human approval; stage 2 writes the agent half. Settles a decision by recording it as an ADR — the rule set is generated from the `adr/` Properties, so nothing is appended anywhere. From a reviewed `spec.md` + `adr/`; runs only past the gate. |
| `spec-verify` | Audit the spec before impl in a separate read-only `spec-verifier` agent — contradictions, missing parts, edge cases, plus the completeness / test-honesty floor. Returns READY / NEEDS REVISION. |
| `revise` | Settle drift from a delta manifest, patching only stale ADRs and spec sections; resets the spec `status` to `review`. Notes-only. |
| `quiz` | Test the human's understanding — build a multiple-choice quiz over the spec (`status` init/review) or the code changes (`status` impl), grade the answers, report a score. Read-only; edits no artifact. |
| `teach` | Teach the human this codebase step by step, across sessions. Stateful workspace `<notes-dir>/teach/` — MISSION.md, numbered HTML lessons, reference cheat sheets, learning records that set the level for the next session. Subject follows `status`: the code the change lands in (init/review) or the branch diff (impl); `/code teach <path-or-symbol>` targets one unit. Read-only over source. |
| `prototype` | Settle an open question of `QUESTIONS.md` with a small, visible demonstrative diff. |
| `code-map` | Produce a single-panel planned-architecture HTML map (package or component/type) for the spec — via `/dive explain`. |
| `diff` | Show what changed as one self-contained HTML page (opened): before/after architecture panels + interfaces/signatures rendered as diffs. `diff arch` *(default)* — current vs proposed architecture. `diff impl` — what the branch shipped, `git diff <target>...<current-branch>`. No mermaid. |
| `impl` | Execute one TODO — read context, replan guard, apply the increments and show them for approval as the `approve` key asks, autotest, commit, report. Works in the checkout the `where` key names — the current one, or this TODO's own worktree; the TODO's value wins over the spec's. `implementer` ({medium}, bg) or `implementer-heavy` ({heavy}, red risk, bg) writes + commits; the review is `review`. |
| `auto` | Run the whole ledger unattended: arm the `/goal` Stop hook, then loop every open TODO through read `LESSONS.md` → implement → the review → `squash` the round's fixups → append `LESSONS.md` → `capture-gotcha`, then the optional deploy, then run the E2E command of each stream. No per-increment approval. |
| `deliver` | Drive the current version — the branch plus its uncommitted changes — to an open PR without a stop: arm the `/goal` Stop hook → commit → the review → quality gate → push and open the PR → fix red CI until green. Never merges. |
| `review` | Alias for `/review` — full list `/review:help`. One `reviewrules` run in the background over the rules of the repo, the `wm` rule dir, and the ADR Properties, plus the correctness hypotheses — is it built right, never whether it is the right thing. `review todo` judges the commits of one TODO; `review diff` judges a loose diff, branch, PR, or working tree. Read-only — every FAIL routes back to a fixup. |
| `squash` | Analyze the fixup commits → distill gotchas into `GOTCHAS.md` (`capture-gotcha`) → `git` fold each fixup into the commit it fixes, one commit per `### Commit` section, then restack the later TODOs of the stream. Called by hand once per TODO branch, and by `auto` per TODO. |
| `fix` | Close a gap — bug, missing part, or adjustment. Edit or supersede the wrong ADR (or record a new one), then fix the code. |
| `commit` | When to commit and how a correction lands (fixups) — shared by `impl`, `auto`, `fix`. The message itself: the `commit-message` skill. |
| `help` | This page. |

Flow: `new → [human reviews spec] → todo → spec-verify → impl → revise`
