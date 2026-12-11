---
name: code
description: >
  Manage spec writing, implementation, and bug fixing.
argument-hint: help
disable-model-invocation: true
---

# Code — subcommand router

> **Read first**: § Pipeline below — the stages and the gate. The hard rules every subcommand obeys: @references/ref-subcommand-rules.md. The notes structure and the spec contract: `arch:ref-write.md`.
> **Map**: @../../INDEX.md — which of the five skills owns which file, and what that file owns. This router restates none of it.
> **Vocabulary**: @../../GLOSSARY.md — the leading words (the gate, ADR, open question, outcome, ledger, stream, layer, constraints, trace, drift…) every reference below runs on. Read once; the words are used verbatim everywhere.
> **Notes history**: @references/ref-jj-notes.md — the notes-dir is a symlink to its own jj repo under `~/.notes`; declaring one is `bin/note-declare.sh`, history is `jj log`.
> **Notes workspaces**: before you spawn an agent that writes to the notes (`architector`, `spec-reviser`, `implementer`, `implementer-heavy`, `verifier`, `tester`, `explorer`, `researcher`), run `bin/notes-workspace.sh add <agent>-<id>`, and pass the printed dir as the agent's `<notes-dir>`. When the agent returns, run `bin/notes-workspace.sh land <dir>`. Exit 2 = a conflict: resolve it in that dir, then land again. Read-only agents get the session's own `<notes-dir>`. Rules: `ref-jj-notes.md` § Workspaces.

`/code <subcommand>`. Pick the operation, read its reference, follow it. Default is `new`.

TODO comments in source belong to the user's request alone — write them only when asked.

## Subcommands

Reference-type slugs in the last column name the skill that owns the file: **`sub:`** this skill's `commands/` · **`arch:`** the `arch` skill (design — the spec corpus and the brick roster) · **`impl:`** the `impl` skill (writes source or git history) · **`review:`** the `review` skill (judges code, writes none — its own router, `/review`) · **`teach:`** the `teach` skill (the human's understanding) · **`ref`** a shared reference here · **`skill`** a model-invocable skill, loaded by name · **`self`** this SKILL.

| `/code …` | You need to… | Reference |
|---|---|---|
| `new` *(default)* | Spec pipeline: init the corpus (`AGENTS.md`, `RULES.md` — ask the three rule questions plus the spec's `approve` depth — `PATTERNS.md`), write `spec.md` (if missing) → grill until `QUESTIONS.md` has no open question → group the rows into **streams** and compile the plan with its stream table → **stop at the gate**. Does not write TODO bodies. | `arch:sub-new.md` · `skill:show-me` |
| `todo` | Author the self-contained `todos/TODO-N.md` + `TODO-N.agent.md` pair — human half (frontmatter — including `approve`, `inherit` unless this TODO needs its own review depth — Outcome, Components, **Flow changes**, **Increments** — numbered `<c>.<i>`, each self-contained for review, with its own diff and no file path, grouped into commits by `### Commit` sections), test file (Unit **and** E2E tests, no budget), and agent half (the `wm-constraints.py` pointer line + Files keyed to increments, no diff, unlimited length). Two stages: stage 1 writes the human half with its increments, the test file, and the `GLOSSARY.md` entries, then runs the Goldfish review — fresh reviewers find gaps, the author fixes or contests each one until the reviews converge; each row keeps its result, with the reviewer's paraphrase, in `goldfish/TODO-N/resolve.md` — then stops for human approval; stage 2 writes the agent half. Settles a decision by recording it as an ADR — the rule set is generated from the `adr/` Properties, so nothing is appended anywhere. From a reviewed `spec.md` + `adr/`; runs only past the gate. | `arch:sub-todo.md` · `skill:show-me` · `skill:change-review` |
| `spec-verify` | Audit the spec before impl in a separate read-only `spec-verifier` agent — contradictions, missing parts, edge cases, plus the completeness / test-honesty floor. Returns READY / NEEDS REVISION. | `sub:spec-verify.md` |
| `revise` | Settle drift from a delta manifest, patching only stale ADRs and spec sections; resets the spec `status` to `review`. Notes-only. | `sub:revise.md` |
| `quiz` | Test **the human's** understanding: build a multiple-choice quiz — over the spec (`status` `init`/`review`) or the code changes (`status` `impl`) — grade the answers, report a score. Read-only; edits no artifact. | `teach:sub-quiz.md` |
| `teach` | Build **the human's** understanding of the codebase and the branch change, step by step across sessions. Stateful workspace `<notes-dir>/teach/` — mission, HTML lessons, reference sheets, learning records. Read-only over source. | `teach:sub-teach.md` · `skill:lessons` |
| `prototype` | Settle an open question of `QUESTIONS.md` with the smallest visible code diff — read the diff, not a report. | `arch:sub-prototype.md` |
| `code-map` | Single-panel planned-architecture HTML map (package or component) as a visual aid — via `/dive explain`. | `sub:code-map.md` |
| `diff` | Show change as one self-contained HTML page (opened): before/after arch panels + signatures-as-diffs. `diff arch` *(default)*: current vs proposed. `diff impl`: what the branch shipped. | `sub:diff.md` · `sub:code-map.md` |
| `impl` | Execute one TODO — read context, replan guard, apply the increments and show them for approval as the `approve` key asks, autotest, commit, report. Works in the checkout the `where` key names — the pair's, then the spec's. | `impl:sub-impl.md` · `skill:impl-background` — load it instead of `impl` when `approve` resolves to `none` |
| `auto` | Unattended run of the whole ledger: arm the `/goal` Stop hook → per TODO (read `LESSONS.md` → impl → the review → `squash` the round's fixups → append `LESSONS.md` → `capture-gotcha`) → optional deploy → the E2E command of each stream. No per-increment approval. | `impl:sub-auto.md` · `impl:sub-impl.md` · `impl:sub-squash.md` · `review:sub-todo.md` · `skill:capture-gotcha` |
| `deliver` | Drive the current version — the branch plus its uncommitted changes — to an open PR without a stop: arm the `/goal` Stop hook → commit → the review → quality gate → push and open the PR → fix red CI until green. Never merges. | `impl:sub-deliver.md` · `skill:git-spice` |
| `review` | **Alias for `/review`** — the judging skill owns the modes and the run. One `reviewrules` run in the background over the rules of the repo, the `wm` rule dir, and the ADR Properties, plus the correctness hypotheses — is it built right, never whether it is the right thing. `review todo` judges the commits of one TODO; `review diff` judges a loose diff, branch, PR, or working tree. Read-only. | `review:SKILL.md` · `review:ref-reviewrules.md` |
| `squash` | Read the fixup trail → distill gotchas into `GOTCHAS.md` (`capture-gotcha`) → fold each fixup into the commit it fixes, one commit per `### Commit` section, then restack the later TODOs of the stream. Called by hand once per TODO branch, and by `auto` per TODO. | `impl:sub-squash.md` |
| `fix` | Close a gap (bug / missing / adjust) by fixing the ADR, then the code. Edits source. | `impl:sub-fix.md` |
| `commit` | When to commit and how a correction lands (fixups) — shared by `impl`, `auto`, `fix`. The message itself: the `commit-message` skill. | `impl:sub-commit.md` · `skill:commit-message` |
| `help` | This page. | `self:SKILL.md` |

## Pipeline

```
research → new → ┃ the gate ┃ → todo → spec-verify → impl → revise (iterate)
                 ┗ human review ┛
```

The gate is a human read, not a command: `new` stops at a reviewable spec; the human runs `todo` when satisfied. `auto` is `impl` looped over the whole ledger, stream by stream, with the review replacing the human, then deploy + the E2E test of each stream. Each TODO is one git-spice branch stacked on the previous TODO of its stream. Which checkout `impl` writes into is the `where` key — the current one, or one worktree per stream, set on the spec and overridable per TODO (`arch:ref-write.md` § Where the work happens); `squash` collapses a fixup trail — one TODO branch, or one `auto` round. `revise` settles drift notes-only; `fix` corrects the ADR **and** the code. `prototype`, `code-map`, `diff` are mid-spec aids.

The spec contract — layout, the `status` metadata (spec phase `init → review → impl`; TODO lifecycle `todo → impl → verify → done`, both in YAML frontmatter), output shape, and the gate — lives in one place: `arch:ref-write.md`. This router does not restate it.
