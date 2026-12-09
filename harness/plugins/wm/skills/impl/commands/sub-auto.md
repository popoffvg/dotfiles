# code — auto

Drive the whole ledger unattended: every open TODO through implement → the `review` run, then
deploy, then verify end-to-end. One invocation, no per-increment approval — the review replaces
the human.

Deterministic driver: the `wm-code-auto` workflow (`.claude/workflows/wm-code-auto.js`), which calls
`wm-code-impl` once per TODO for Step 2's review. Run this file by hand only when no workflow
tool is available.

Obeys the shared subcommand rules (`code:ref-subcommand-rules.md`), except **source is written**: `auto`
drives `impl`, so the project source changes.

## Step 0 — the goal

/goal every TODO in the notes-dir ledger has status done, the deploy command ran green, and the E2E verification command ran green

The Stop hook is now armed. Start Step 1 — never pause to ask what to do; the condition is the
directive, and it clears itself once it holds.

## Step 1 — load the ledger

Read `<notes-dir>/spec.md` (frontmatter + ledger) and every `<notes-dir>/stream-*/todos/TODO-N.md` — the human
halves carry the `status`, so they alone build the work list: each TODO whose `status` is not `done`, in
stream order (`arch:ref-write.md` § The stream table — the execution order): the streams one after another, the TODOs of a stream in stack order, respecting `depends_on`. Each TODO's `TODO-N.agent.md` is read
when its turn comes, not now.

Create `<notes-dir>/LESSONS.md` if it is missing. Each round appends the real findings as rules with their failure, the rejected findings with the command that refuted them, and the deferred gaps with the TODO that owns them. Group them by when they bite: before code, during code, during tests, process. Never write a status ("TODO-N is BLOCKED") into it; the ledger owns status.

An empty work list skips to Step 3.

Run `~/.claude/scripts/wm-constraints.py <notes-dir>/adr --unapproved` before the first TODO. Exit 4 stops the run: report the ADRs that wait for the human. An unattended run never approves an ADR, and never edits an approved one.

## Step 2 — the TODO loop

For **every** TODO in the work list, in order — not the first, not the easy ones:

1. **Read `<notes-dir>/LESSONS.md` and `<notes-dir>/GOTCHAS.md` in full.** Mandatory, every round,
   before any edit. They carry what the earlier rounds and the earlier specs already cost.
2. **Implement one TODO** — follow `sub-impl.md`, with one change: it runs as `approve: none`
   (its § Approval) whatever the spec's or the TODO's key says, and skips its TODO review: step 3
   runs it. Nobody is watching. Apply each increment, keep the one-commit-per-TODO
   rule, and pass the lessons entries that touch this TODO's **Files** in the @implementer brief.
3. **The review** — follow `review:sub-todo.md`: one `reviewrules` run over the TODO's commits. Exit 1 →
   return to 2 as a fixup commit with the FAIL findings quoted, then run the review again. Exit 2 blocks the
   TODO. `review:ref-reviewrules.md` owns the run and the budget of five runs; this step owns nothing but the call.
4. **Squash this round's fixups** — follow `sub-squash.md`, scoped to this TODO: fold every `--fixup`
   commit the review produced into the commit it fixes (`git rebase --autosquash`), so the TODO
   leaves one commit per `### Commit` section behind. Its distill step is where a fixup becomes a skill.
5. **Append to `<notes-dir>/LESSONS.md`** — what this round taught: findings that were real, findings
   rejected plus the command that settled them, gaps carried to a later TODO, process facts. Group by
   when the lesson bites, not by which rule produced it.
6. **Capture the traps the round met outside the fixups** — follow the `capture-gotcha` skill for every
   repeatable trap that produced no fixup: a repo convention the reviewer named, a command that failed in a
   non-obvious way. `LESSONS.md` holds the run; `GOTCHAS.md` holds the traps for every later spec.
7. **Commit the notes-dir** (`code:ref-jj-notes.md`). The `review:sub-todo.md` run already set the
   TODO `status`; this step writes none.

A fifth red review run (`review:ref-reviewrules.md` § A FAIL goes back to impl) blocks the TODO: record the
blocker in `LESSONS.md` and continue with the next TODO that no blocked TODO blocks. A blocked round
**skips the squash** — its fixups have nothing green to fold into — and still runs 5 and 6. Never
abandon the remaining work list because one TODO is stuck.

## Step 3 — deploy (optional)

Deploy is a step that may be **skipped**, never one that fails by being absent:

| The caller said | Step 3 does |
|---|---|
| nothing | probe for the task — the notes-dir `AGENTS.md`, then `mise run deploy` / `make deploy` / a package script. Found → run it. None configured → **skip** |
| a command | run that command, no probe |
| no deploy | **skip** without probing — this ledger does not deploy |

Red → treat the failure as a new gap: `sub-fix.md`, then re-run the deploy. A skip is reported as a
skip with its reason, never left silent — an unmentioned deploy reads as a green one.

## Step 4 — verify end-to-end

Run the E2E test of each stream: the `E2E` command from the `TODO-N.test.md` `## Autotest` of the TODO
that the stream's **E2E** line in the ledger names (`none` → skip, and say which TODO declared it). Red → `sub-fix.md`, then re-run: **from Step 3 when the deploy ran**, from
Step 4 when it was skipped. Nothing waits on a step that never ran. Green → the goal condition holds
and the Stop hook clears itself.

## Step 5 — report

State, with real output and no summary of intent: **one plain-words outcome line per TODO that got done** (`sub-impl.md` step 9 — what the system does now, in the domain's words, no symbols and no paths), TODOs done, TODOs blocked and why, TODOs skipped
because a blocked TODO blocks them, the deploy command and its result **or the skip and its reason**,
the E2E command and its result, and the new lines in `LESSONS.md`.
