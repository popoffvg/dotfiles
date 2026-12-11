# spec — write (the contract)

The single source for the spec contract: artifacts, layout, the **status** metadata (spec phase
+ TODO lifecycle), **the gate**, TODO ordering, and readiness.
Vocabulary: `wm:GLOSSARY.md`.

## Role

Architector, not executor. Write and edit only under `<notes-dir>/` (`AGENTS.md`, `RULES.md`,
`spec.md`, `GLOSSARY.md`, `PATTERNS.md`, `CONCEPTS.md`, `adr/`, `todos/`). Read any file for planning. "add X" / "fix Y" → capture as a ledger row,
never as a code edit.

## Artifacts

```
<notes-dir>/
├── AGENTS.md       # how to work with this corpus — map, read order, write rules (example: examples/notes-agents.md)
├── RULES.md        # what to discuss directly at each step (example: examples/rules.md)
├── spec.md         # the target picture + the ledger (example: examples/spec.md)
├── GLOSSARY.md     # project ubiquitous language (owner: terms skill)
├── PATTERNS.md     # implementation patterns + reference files the implementer follows (example: examples/patterns.md)
├── CONCEPTS.md     # app architecture, data flow, the flow — drawn with `show-me` (example: examples/concepts.md)
├── adr/            # NNNN-slug.md — one ADR per decision or open question (format: ref-adr-format.md)
│   └── archived/   # deprecated and superseded ADRs — kept for the trail
├── research/       # the research artifacts, and every fact with its source
├── stream-<s>-<slug>/  # one folder per stream of the ledger (§ Streams)
│   └── todos/          # one pair per ledger row of this stream (authored by `todo`, past the gate)
│       ├── AGENTS.md   # the pair convention — two files per row, read order, write rules (example: examples/todos-agents.md)
│       └── TODO-S<s>-<n>.md + TODO-S<s>-<n>.agent.md + TODO-S<s>-<n>.test.md
├── .reviewrules/   # config.json — the ADR rules for reviewrules, written by `wm-constraints.py --reviewrules` before each review
├── goldfish/       # TODO-N/round-<k>.md + resolve.md + corrections.md — the Goldfish review of one TODO draft (written by `todo` Step 5)
└── review/         # <target>/report.md + reviewrules.json + reviewrules.log — one dir per judged target (written by the `review` run)
```

- **`AGENTS.md`** and **`RULES.md`** are written once, by `new` Step 0, and are never rewritten by a later subcommand. `AGENTS.md` tells any agent entering the folder how to read and write it; `RULES.md` says which choices go to the human at each step. Every subcommand reads `RULES.md` before it starts and obeys it over its own defaults — a rule there never lowers a hard gate (the `review→impl` read, destructive-git confirmation).
- **The ADR rules every TODO obeys are stored in no file.** `~/.claude/scripts/wm-constraints.py <notes-dir>/adr` prints them from the Properties of the live ADRs (`ref-todo-sections.md` § Constraints). No TODO copies a rule or the command; `todos/AGENTS.md` names the command once. `.reviewrules/config.json` is a generated copy for `reviewrules`, replaced before each review; never edit it.
- An ADR that stops being live — its last changelog line is `Superseded by [ADR-NNNN]` or `Deprecated:` — moves to `adr/archived/`. Never deleted; the `adr-archive.sh` hook performs the move (`ref-adr-format.md` § Location and archive).

- **`review/`** holds one directory per judged target — `TODO-N`, `TODO-N/inc-<k>`, or a resolved range slug — with the `report.md`, `reviewrules.json`, and `reviewrules.log` of the last `reviewrules` run. Each run overwrites them. Owned by the `review` skill (`review:ref-reviewrules.md` § Report files); no other subcommand writes there.
- **`goldfish/`** holds one directory per TODO row with the round files and `resolve.md` of its Goldfish review. Owned by `todo` (`sub-todo.md` Step 5 and Step 6); the layout is `code:ref-goldfish-review.md` § The report.

- **`spec.md`** is read by humans + the audit — the **target picture** plus the **ledger** plus the **Plan**. No bodies, no checkboxes, no file paths.
- **Decisions and open questions are not spec sections.** Every choice and every unresolved question is an ADR in `adr/`, and every fact sits in the research artifact that established it — `spec.md` has no `Design Decisions` and no `Open Questions` section, and the Plan carries no decision-trail table. One place per decision; `spec.md` says what the world will look like, `adr/` says why.
- **ledger** = the TODO List, an index of **outcomes** grouped by stream, one `#### TODO-S<s>-<n>` entry each (the line roster: § Spec-Readiness Checklist). The outcome is the discussion object — the user aligns on outcomes here before any body exists. Unclear or contested outcome → the spec is not ready. An outcome the user cannot *read* is contested by default, which is what `Concretely` exists to prevent (§ spec.md shape).
- **`CONCEPTS.md`** carries every diagram — app architecture, data flow, and the flow this work changes — drawn with the `show-me` skill. It is the human's first read, and `spec.md` carries no diagram. Written when a picture changes a layer, a stream, or where a row splits; a change with no structure to draw has none (example: `examples/concepts.md`).
- **`PATTERNS.md`** is read by the implementer, not the human — the patterns and reference files a TODO's increments follow. `spec.md` mentions `@PATTERNS.md` and carries none of the content.
- **`todos/TODO-N.md` + `todos/TODO-N.agent.md`** are one **pair** per ledger row, split by audience: `TODO-N.md` is the human's gate read, and `TODO-N.agent.md` is the context-free {medium} implementer's. `todos/TODO-N.test.md` holds the row's `## Autotest` alone. What each file holds and its budget: `sub-todo.md` § One ledger row, three files. Written in two stages with a human gate between them (`sub-todo.md` § Execution); all three are renumbered and deleted together. Owned by `todo` (`sub-todo.md`). They live in the folder of their stream, `stream-<s>-<slug>/todos/`. Each such folder carries `AGENTS.md`, which states the pair convention for any agent entering it — copied from `examples/todos-agents.md` by `new` when it adds the stream to the ledger, written once, never rewritten.
- **ADR** — one file per decision; its `status` (`proposed` | `approved`) is set by the operator alone (`ref-adr-format.md` § Status). An open question is a section of `QUESTIONS.md` (`ref-adr-format.md` § An open question is a section of QUESTIONS.md); filled example: `examples/questions.md`. ADRs cite each other with markdown links. Format: `ref-adr-format.md`; filled example: `examples/adr.md`.
- History lives in the notes' jj repo (`jj log`) — `code:ref-jj-notes.md`.

## Status — metadata, not prose

Every `status` lives in **YAML frontmatter**, never as a body header line. `TODO-N.agent.md`
carries **no frontmatter at all** — the pair has one `status`, in the human half. Two machines:

### Spec phase — `spec.md` frontmatter `status`

```
init (research)  →  review (spec + ledger)  →  impl
                         ▲                       │
                         └──────── revise ───────┘
```

- `init` — research; spec is a stub.
- `review` — spec + ledger authored, under human review. `todo`, `spec-verify`, `revise` run here.
- `impl` — TODOs implemented, one commit per `### Commit` section. Any `revise` returns the spec `status` to `review`.

Set by: `new` (`init → review`), `impl` (`review → impl`), `revise` (`→ review`).

### TODO lifecycle — `todos/TODO-N.md` frontmatter `status` (one per pair)

```
todo  →  impl  →  verify  →  done  →  deliver
  ▲        │         │
  │        └── blocked ──┘   (dep unmet, or verify DEVIATES)
  └──────────────┘           (revise reopens a diverged TODO)
```

- `todo` — body authored past the gate; not started.
- `impl` — the implementer is executing it (set at `impl` start once every `depends_on` TODO is `done`).
- `verify` — committed + autotest green; awaiting the review (`review:sub-todo.md`).
- `done` — review passed; the ledger entry's Commit is filled with the title of the commit that holds the `main` component's `new behavior` increment.
- `deliver` — the operator asked to deliver the TODO; a prompt with the word `deliver` sets it in TODO phase mode.
- `blocked` — a `depends_on` TODO is not `done`, **or** the review returned FAIL / DEVIATES. Routes back to `impl`.

Set by: `todo` (writes `todo`, or `blocked` if a dep is unmet), `impl` (`todo → impl`, then `→ verify` on green; `→ blocked` if a dep is unmet), the review (`verify → done` on exit 0, `→ blocked` when the budget of red runs is spent), `revise` (`→ todo` when it reopens a diverged TODO). The machine is the table `bin/todo-moves.tsv`; write a move with `bin/todo-move.sh set`. With `"todo_phase": true` in `<notes-dir>/settings.json`, the `guard.sh` hook refuses every other move.

**The gate** sits at the spec's `review→impl` boundary. `new` produces a reviewable spec and stops; a
human reads Goal, `adr/`, GLOSSARY.md, the ledger, and the Plan; only then does `todo` author bodies.
Bodies are never auto-written — a wrong spec authored into TODOs becomes wrong code.

**One half of the gate is enforced, not trusted.** The `guard.sh` PreToolUse hook reads every
`Edit`/`Write` on a `spec.md`. When the new text sets `status: impl` and the sibling `QUESTIONS.md`
still has a section, the hook denies the edit and prints those questions — so implementation cannot
start on an unanswered spec, whatever the agent believes. An open question binds nothing: the
constraint set comes from the live ADRs alone. Get the human's answer, write it as an ADR, and
delete the section (`ref-adr-format.md` § An open question is a section of QUESTIONS.md).

## Approval — the `approve` key

How much of `impl` the human approves. The key lives at two levels: `spec.md` frontmatter sets it
for every TODO the spec drives, and `todos/TODO-N.md` frontmatter overrides it for that one TODO.
`impl` reads both and no other file restates the values.

| Value | What `impl` does |
|-------|------------------|
| `increment` | Show the real diff after **each** increment and wait. |
| `todo` | Apply every increment without stopping, run the full `review:sub-todo.md` chain once over the whole TODO, then show its diff **once** and wait, before the autotest. |
| `none` | Never stop. The full `review:sub-todo.md` chain runs once over the whole TODO, before the autotest, and is the only review the change gets. |
| `inherit` | **TODO only** — take the spec's value. |

**Two defaults, one per level.** A missing key on `spec.md` reads as `increment`; a missing key on a
`TODO-N.md` reads as `inherit`. A spec set to `inherit` is invalid — the spec is the level that has nothing to inherit from.

**The TODO wins where the two disagree**, and it wins in both directions: a risky TODO under an
`approve: none` spec can ask for `increment`, and a mechanical one under an `approve: increment` spec
can ask for `none`. Write the reason as a trailing comment on the key, the way `risk` carries its
justification — an override with no reason is the one a reviewer cannot judge.

**`risk: red` raises the result to `increment`**, whatever either key says: a red TODO breaks the
main user flow or core code, so the human reads each step. Only `auto` still runs as `none`,
as below.

Neither level lowers a hard gate: the human still reads the spec at the `review→impl` boundary, and
destructive git actions are still confirmed. `auto` runs as `none` whatever either key says, because
nobody is watching it.

Where it bites: `impl:sub-impl.md` Step 5.

Two gates hold the enum, because a value outside it silently gives the human every diff or none
of them. `bin/guard.sh` rule 3 refuses the Edit or Write that puts a foreign value — or `inherit`
on `spec.md` — into either file; `bin/spec-lint.py` checks A5 and B3 catch one already on disk.

## Where the work happens — the `where` key

Which checkout `impl` writes into. The key lives at two levels, like `approve`: `spec.md`
frontmatter sets it for every TODO the spec drives, and `todos/TODO-N.md` frontmatter overrides it
for that one TODO.

| Value | What `impl` does |
|-------|------------------|
| `in-place` | Write into the current checkout, on the spec's `branch`. |
| `worktree` | Create **this stream's own** worktree first, and do every increment and commit there. |
| `inherit` | **TODO only** — take the spec's value. |

**Two defaults, one per level.** A missing key on `spec.md` reads as `in-place`; a missing key on a
`TODO-N.md` reads as `inherit`. A spec set to `inherit` is invalid — the spec is the level with
nothing to inherit from.

**The TODO wins where the two disagree**, in both directions — a wide TODO under an `in-place` spec
can ask for its own worktree, and a mechanical one under a `worktree` spec can stay put. Write the
reason as a trailing comment on the key.

Pick `worktree` when the work must not disturb the current checkout — a long ledger run beside other
work, or an `auto` run nobody is watching. Each tree costs a checkout and a merge the human runs
later, so `in-place` is the answer everywhere else, and it is the answer for a ledger whose rows
depend on each other.

**`worktree` means one worktree per stream, at both levels.** The TODOs of one stream run one after
another, so they share one tree; two streams run at once, so each needs its own. A spec on
`worktree` gives every stream its own tree; a single TODO on `worktree` uses the tree of its stream.

**Each TODO is one git-spice branch in the stack of its stream.** Load the `git-spice` skill.
`TODO-S<s>-1` branches off the spec's `branch`; `TODO-S<s>-<n>` branches off the branch of
`TODO-S<s>-<n-1>` (`gs branch create`). The streams are sibling stacks on the spec's `branch`.
The same holds under `in-place`: the stack lives in the current checkout.

**The tree lives in the task folder, at `<task folder>/stream-<s>`** — `stream-2` for stream S2. The task folder is the directory that holds the `.notes` the session uses: the parent of `<notes-dir>` as the session names it, not the target of a `.notes` symlink. The first TODO of the stream creates it with `git -C <checkout> worktree add --detach <task folder>/stream-<s> <spec branch>`, then `gs branch create` for its own branch; a later TODO of the stream reuses the tree. Never use `wt switch --create`: `wt` puts the tree at its own path, outside the task folder. Run `mise trust` in the new tree when it has a `.mise.toml`. Copy `<checkout>/.reviewrules/` into the new tree when it exists (`cp -R <checkout>/.reviewrules <task folder>/stream-<s>/`): it holds the local review settings, git ignores it, so `worktree add` does not bring it, and without it `reviewrules` loads only the user rules. Add `{"path": "stream-<s>"}` to the `"folders"` list of every `*.code-workspace` file in the task folder: the editor starts gopls and the other language servers only for the folders in that list. Then re-root the session with `EnterWorktree`, or work through absolute paths when it is refused.

**The stack stays unmerged until the human acts.** `impl` reports the path and the branch and stops
there; `gs stack submit` opens one PR per TODO with the correct base. The previous TODO of the
stream is always in the base. A cross-stream `depends_on` TODO whose dep is still unmerged starts
from a base without the dep's code — merge the dep first, or `gs upstack onto` its branch.

Where it bites: `impl:sub-impl.md` Step 3.

Two gates hold the enum, because a foreign value silently sends the work into the wrong checkout.
`bin/guard.sh` rule 4 refuses the Edit or Write that puts one — or `inherit` on `spec.md` — into
either file; `bin/spec-lint.py` checks A6 and B3 catch one already on disk.

## Session — the `session` key

`session: <id>` in `todos/TODO-N.md` frontmatter names the Claude session that runs `impl` on the TODO. Nobody writes it by hand: `bin/todo-session.sh` stamps it when a prompt or a `code` / `impl` skill call says `impl TODO-N`, and a later `impl` of the same TODO in another session overwrites it. While the TODO is `status: impl`, the same script reminds that session, on each prompt and after each `git commit --fixup` (also in its subagents), to write each trap it meets to `TODO-N.agent.md` `## Gotchas`. Other sessions get no reminder.

## Pull requests — the `prs` key

`prs: [<url>, …]` in `todos/TODO-N.md` frontmatter lists the PRs that ship the TODO. `todo` authors `prs: []`. Nobody adds a link by hand: after a Bash call with `gh pr create` or a `gs` submit, `bin/todo-session.sh pr` reads each `…/pull/<n>` link from the output and appends it to the TODO whose `session:` is this session (the newest file when several match). A link that is already in the list is not added again, so a second submit of the same branch changes nothing. A stack of branches gives several links.

## Progress — the `increment` key

Where `impl` got to inside one TODO, written in two shapes for two readers.

| Shape | Where | Says |
|---|---|---|
| `**Landed:** yes` / `no` | `TODO-N.md` § Increments, one bullet per increment | **which** increments are in their commits |
| `increment: <approved>/<total>` | `TODO-N.md` frontmatter | **how many** — the index over the markers |

- `<total>` — the number of `### <c>.<i>.` increments in `TODO-N.md` § Increments, across all commits. Fixed when stage 1 writes the half.
- `<approved>` — how many increments are already in their commits, counted in apply order. `0` until implementation starts.

A resuming session reads the counter first, then the markers, which point at the next increment.

**Who writes them.** `todo` authors `increment: 0/<total>` beside the other keys and `**Landed:** no`
on every increment. `impl` flips one marker to `yes` and raises the counter by one in the same step
that appends the increment to its commit (`impl:sub-impl.md` Step 5.5), at every `approve` level — a
run under `none` is the one most likely to be interrupted with nobody watching.

**What it buys.** A session that dies mid-TODO resumes at the increment after the last `**Landed:** yes` — the next `c.i`, or `c+1.1` when commit `c` is complete. Without the key
the next session reads the diff and guesses which increments already landed, and a re-applied
increment lands twice.

**Both are facts about the commit, not claims about the work.** `impl:sub-impl.md` step 5.5 says when to write them.

`bin/spec-lint.py` check B11 fails unless every count agrees: `<total>` against the human half's
increment count, `<approved>` against `<total>`, `<approved>` against the number of `**Landed:** yes`
markers, and all of them against `status` — `todo` means `0/<total>` with every marker `no`, and
`verify` or `done` means `<total>/<total>` with every marker `yes`.

## Reading chain — what the understanding must capture

Not a recipe for reading order — investigate however the code forces. It is the criterion the
resulting spec is graded on: capture these six, in order, so a reader follows the chain from
entry to trace **without reopening the codebase**. Tests (front) and the one-sentence **trace**
(end) are completeness gates — miss either and the understanding is incomplete.

| # | Element | spec.md section | Must show |
|---|---------|-----------------|-----------|
| 1 | **Entry point** | Description / Goal | The exact line the request enters — handler, dispatch, subscriber — not the top of the file. |
| 2 | **Tests** *(front gate)* | Goal + `adr/` | The happy-path test stating the contract, and the intent each test pins. No test on the path → mark **UNTESTED**. |
| 3 | **Follow data** | GLOSSARY.md | One value's lifecycle — born, mutated, transformed, exits. The flow falls out of the data. |
| 4 | **Skip noise** | What we're NOT doing | What was walked past (rate limiters, audit logs) — stated so gaps read as intentional. |
| 5 | **Failure path** | GLOSSARY.md + `adr/` | One failure path the spec depends on: does the response leak cause (different message or timing)? |
| 6 | **One-sentence trace** *(end gate)* | Goal → feeds ordering | Entry→exit in one line. Can't state it in one sentence → the flow wasn't understood. |

If `<notes-dir>/research/` exists, consume those artifacts — they already encode this chain (owned by `dive-docs`) — rather than re-deriving.

## spec.md shape

The filled artifact, with the rules for every section written beside it:
[`examples/spec.md`](../examples/spec.md). Copy it, replace the content, delete the `>` lines.

One audience: the human at the gate. A section belongs there only if a human must verify it; what
only an agent consumes goes to `PATTERNS.md` (example: `examples/patterns.md`).

## Write it for a reader who does not hold your context

A spec that is correct and unreadable fails the gate: the reviewer cannot tell whether it is right.

- **Name a symbol in words at first use.** `α`/`β`, `w_struct`, `k`, `top-k` mean nothing to a reader
  who has not read the atom that minted them. Write what the quantity *is* — "how well the fold
  tolerates the edits (`α`) and how human it became (`β`), both defaulting to `1.0`, so they count
  equally" — then use the symbol. A bullet whose meaning lives in a cited line number is a bullet the
  reviewer will skip.
- **Turn rationale prose into an ordered list.** Three or more reasons chained through "and … so …
  because" is unreadable at review speed. One numbered line per step, each with its own reason, beats
  one dense paragraph containing the same words. If the order matters, the list *shows* the order.
- **State the parameter surface as a table when the work adds one.** `| Parameter | Default | What it
  moves |`. Then say what is **not** added and why — an absent knob is a design decision, and a
  reviewer cannot check a decision that was never written down.
- **Draw the change when it is structural.** A pipeline gaining a step, a new branch, a moved
  boundary: one mermaid diagram with the new parts marked, plus one sentence naming **what does not
  move**. The unchanged part is the half a reviewer needs in order to bound the blast radius, and it is
  the half prose always omits.

**The test.** Hand the spec to someone who has not read `adr/`. Every row should let them say what
will happen to the repo and how they would know it worked. If they cannot, the spec is not ready — and
no amount of citation density fixes it.

## Spec ownership by branch

The frontmatter `branch` ties a spec to the work it was written for. Set it once, at init, to the
current git branch (`git rev-parse --abbrev-ref HEAD`); never rewrite it afterward.

On any `new` where `spec.md` already exists, decide iteration vs. a fresh spec by the branch match:

- **Current branch shares part of `branch`** (either contains the other as a substring — e.g. meta `feat/auth-refresh` and current `feat/auth-refresh-fix`) → same work, **iterate** the existing spec.
- **No shared part** → the notes belong to unrelated work; treat this as a **new spec** — author a fresh minimal spec and set `branch` to the current branch. The prior spec is not lost: it stays in the notes jj history (`code:ref-jj-notes.md`).


## Streams

A **stream** is one user scenario covered end to end by a chain of TODOs: for snapshots, "snapshot
create" and "snapshot restore". Each TODO ships as one PR, and the PRs of a stream are one
git-spice stack in TODO order.

1. List the user scenarios the spec delivers. Each scenario is one stream: `S1`, `S2`, … in the order
   the human reads them. Give each a slug (`snapshot-create`). Done when every ledger outcome serves
   exactly one scenario.
2. For each stream, write the **Scenario** (`<actor> can <capability>`, GLOSSARY terms only) and the
   **E2E** check that proves it through the real entry point. Which TODO lands the E2E test is a
   choice of this spec; the stream is not done until that test passes.
3. Number the TODOs of a stream `TODO-S<s>-1`, `TODO-S<s>-2`, … in stack order, contiguous from 1.
   The position is the order: `TODO-S<s>-<n>` builds on `TODO-S<s>-<n-1>`. The position does not
   replace `depends_on`: a TODO lists every TODO whose code it needs, in this stream and in others.
4. Create `<notes-dir>/stream-<s>-<slug>/todos/AGENTS.md` from `examples/todos-agents.md` for each
   new stream.

A component two streams need lands in the first stream that needs it. The later stream records the
edge as `depends_on: [TODO-S<s>-<n>]` in its first TODO that uses it.

## TODO ordering inside a stream

Sort so each commit touches only its own **layer** and layers below it. Dependency edges point
upward (callers depend on callees); commits land the same direction — leaf → trunk → wiring.

1. Sketch the call graph of the stream's scenario from entry to deepest dependency (use the Description / research artifacts).
2. Assign each touched component a depth `Ln`: `L0` = leaf (talks to DB/RPC/OS/IdP, or an interface nothing in the change set calls); `Ln` = calls one or more `L<n`; `Lmax` = startup / `main.go` / wiring.
3. Group outcomes into commits per layer; sort the rows of the stream by ascending depth.
4. A TODO never precedes the TODO introducing a lower-layer component it depends on. If it must, merge them.


### Merges that fall out of this rule
- A type split + the call site depending on the new types = **one** TODO. Two would force a dead intermediate state where the type exists but nothing populates it.
- Wiring that branches on one config flag = **one** TODO. The branch is mechanism, not outcome.
- An **enabler** with exactly one consumer — a shared package, an asset, a fixture, a taxonomy — is **not its own ledger row**. It is the first increments of the slice that consumes it — often a commit of its own there, by the same rule: alone it is a dead intermediate state, it cannot state an Outcome as a capability, and its `E2E` can only be `none`. Two exceptions keep it a row: it lives in **another repo**, so it cannot share the TODO's commits; or it has **two or more consumers**, where it lands in the first stream that needs it (§ Streams).

**Reject:** ordering by "easiest first" or "most visible first" — that compiles only after every TODO lands, breaking the per-TODO commit contract.

### Fit each row to the repo's PR reviewer

Each row ships as one PR. When the repo has Greptile settings, Greptile reviews that PR, so its PR-level rules shape the ledger before the review does.

1. Look for `.greptile/` (`config.json`, `rules.md`, `files.json`) and `greptile.json`, at the repo root and in the directories the work touches. None found → skip this section.
2. Read the `rules` in `config.json` and the `Always check` part of `rules.md`. Read each doc in `files.json` whose description covers planning, refactoring, or PR shape. Skip the line-level rules (style, error handling, test idioms): `impl` and the review own them.
3. Apply each PR-level rule to the rows:

| The rule says | The ledger does |
|---|---|
| Two changes MUST NOT ship in one PR (a released CLI flag is deprecated first and deleted in a later release) | Two rows with a `depends_on` edge, or the second step goes to What we're NOT doing when it waits for a release |
| Every PR of a kind MUST carry an artifact (a changelog entry or a skip label) | The row's `Done when` names the artifact and its kind |
| One artifact per distinct change (a feature and an unrelated fix are two changelog entries) | Two rows; a ride-along refactor stays inside the row it enables |
| A later change amends an earlier unreleased one (revise the sibling changelog entry, do not stack a new one) | The later row's `Done when` names the entry it amends |
| A routine change MUST apply the same way at every occurrence | One row for all occurrences, never one row per occurrence |
| A migration runs in fixed steps (add a `V2` method, implement it, move the callers, remove the old method) | The steps are the rows or the `### Commit` sections, in that order |

Done when every PR-level rule either shaped a row or is out of the scope of this spec, and each row a rule shaped names the rule `id` in its `Why`.

### The stream table — the execution order

The streams run in parallel; the TODOs of one stream run in stack order. Only a cross-stream edge
holds a stream back:

1. Compute the cross-stream edges: TODO-B depends on TODO-A of another stream if B's **Files** include a file A creates, B calls a symbol A introduces, or B's test cannot pass until A lands. Record each edge as `depends_on` in B's frontmatter. Record an edge to an earlier TODO of the same stream the same way, by the same test: `depends_on` shows every dependency, and only the cross-stream ones go to the stream table.
2. Write the stream table into `## Plan`: one row per stream with its TODOs in stack order and the TODOs of other streams it waits for.
3. A stream that waits for another at its first TODO is often one scenario split in two. Check if the two streams merge.

`Ln` stays: it proves each edge inside a stream points downward (a TODO never precedes the TODO
introducing a lower-layer component it uses). The stream table says what can run at once; layers
say the edges are legal.

## Stop at the gate

`new` writes the ledger and stops. It does not write
bodies and does not chain into `todo`: full bodies bury the outcome discussion in implementer-grade
detail. The user decides when the outcomes are right.

## Spec-Readiness Checklist

The definition of READY. `spec-verify` Phase 0 runs these; `new`/`revise` self-check against them.

- [ ] `spec.md` opens with a `---` frontmatter block (`status`, `approve`, `where`, `branch`, `drives`); `approve` is one of `increment` / `todo` / `none` — never `inherit`, which is the TODO-level default (§ Approval); `where` is `in-place` or `worktree` (§ Where the work happens); no `Status`/phase-rules prose in the body
- [ ] `## Plan` carries the target-picture summary (absent only while `status: init`)
- [ ] `spec.md` body has Description, Goal, What we're NOT doing, the ledger, and the Plan — nothing else. No `Design Decisions`, no `Open Questions` section, no `Implementation Guidelines`, no decision-trail table
- [ ] Implementation patterns sit in `PATTERNS.md` and every diagram sits in `CONCEPTS.md`; `spec.md` mentions `@PATTERNS.md` and `@CONCEPTS.md` and carries neither
- [ ] `spec.md` is ≤ 200 lines — over budget → move detail to `adr/` or split the spec, never shrink the ledger. The `budget-check` hook warns on every write and `code:sub-spec-verify.md` Phase 0 fails on it (`arch:sub-todo.md` § Budget)
- [ ] `GLOSSARY.md` exists (sibling), holds every domain term the spec, the TODOs, and the live ADRs use, and `bin/glossary-lint.py <notes-dir>` is clean
- [ ] `AGENTS.md`, `RULES.md`, and `PATTERNS.md` exist in the notes dir; `RULES.md` carries the three answered knobs, no `<…>` placeholder left
- [ ] Every rule is well formed: `~/.claude/scripts/wm-constraints.py <notes-dir>/adr --check` exits 0 (`ref-adr-format.md` § Frontmatter)
- [ ] Every deprecated and superseded ADR sits in `adr/archived/` — marked, and moved by the hook; no live ADR links to an archived one
- [ ] **No open question in `QUESTIONS.md`** (hard block) — `~/.claude/scripts/wm-open-questions.sh <notes-dir>` exits 0. The `guard.sh` hook re-checks this the moment an edit sets `spec.md` to `status: impl`, and denies the edit
- [ ] Every decision made while writing the spec is an ADR, recorded with the `adr` skill
- [ ] The ledger is a list of `### Stream S<s> — <slug>` headings, each with a `**Scenario:**` and an `**E2E:**` line, then its `#### TODO-S<s>-<n>` entries, each with `**Layer:**` / `**Outcome:**` / `**Concretely:**` (Today | After table) / `**Done when:**` / `**Commit:**` / `**Why:**` lines — no bodies, no checkboxes, no file paths
- [ ] Every `Commit` is a ≤ 72-char imperative subject and every `Why` states the reason the commit exists
- [ ] Every `Concretely` is a one-row **Today | After** table plus a **Done when** line, and names something that required opening the repo. A `Concretely` that paraphrases its own `Outcome` is not one
- [ ] No bare symbol (`α`, `β`, `w_struct`, `top-k`) appears without its meaning in words at first use; no parameter is added without a `| Parameter | Default | What it moves |` row and a line on what was deliberately **not** added; a structural change carries a diagram in `CONCEPTS.md` naming what does **not** move (§ Write it for a reader who does not hold your context)
- [ ] Every `todos/TODO-N.md` carries `increment: 0/<total>`, `<total>` = the count of its `## Increments` H3s (§ Progress) — `bin/spec-lint.py` check B11
- [ ] `## Plan` carries the stream table; every stream of the ledger has one row, its TODOs in stack order; every cross-stream `depends_on` is in **Waits for**, and every same-stream `depends_on` points to an earlier TODO (§ The stream table — the execution order)
- [ ] Every stream has a folder `stream-<s>-<slug>/todos/` with `AGENTS.md`, and each of its pairs sits there
- [ ] Every outcome is a post-condition (what is true after), ≤ 25 words, no implementation nouns, GLOSSARY.md terms verbatim
- [ ] No outcome hides two behind "and"; no two entries share an outcome
- [ ] No row is an **enabler with one consumer** — a shared package, asset, fixture or taxonomy whose only reader is one other row belongs to that row as its first increments (§ Merges that fall out of this rule). It stays a row only for another repo, or for two or more consumers
- [ ] Every stream names the TODO that lands its E2E test, and that TODO's `TODO-N.test.md` carries the test
- [ ] When the repo has Greptile settings, every row obeys their PR-level rules, and a row a rule shaped names the rule `id` in its `Why` (§ Fit each row to the repo's PR reviewer)
- [ ] The entries of each stream are contiguous from 1, sorted by ascending `Ln` depth; no TODO depends on a component a later TODO of its stream introduces
- [ ] Nothing was written under `todos/` during this spec pass
- [ ] Description + Goal convey the target picture in plain language
- [ ] Format/protocol decisions are ADRs, not deferred into bodies

## Interpreting user input

| User says | You do |
|-----------|--------|
| "add X" / "fix Y" | Update Description / Goal + GLOSSARY.md (the user approves each term — `code:ref-subcommand-rules.md` § Glossary), record an ADR for any choice it forces, **and** add or revise a ledger row in its stream. No body file — that's `todo`. |
| "the outcome of TODO-N should be Z" | Edit entry N; confirm it follows the outcome rules. |
| "split TODO-N" / "merge N and M" | Rewrite the rows, renumber the stream contiguously, update the `## Plan` stream table. |
| "use approach Z" | Run the `adr` skill on it. A strategic choice becomes one ADR, no matter how many TODOs it binds; a tactical one goes where the `adr` skill sends it. |
| "looks good" | Signal readiness. |
| Option selection ("option A") | Execute immediately, don't re-ask. |
