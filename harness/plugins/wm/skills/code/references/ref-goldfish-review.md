# Goldfish review — fresh readers, the author resolves

A **Goldfish** is a reviewer that starts with no memory of the session. It reads only the files the caller names, so it sees the gaps that the author fills from memory. The **author** is the caller that resolves the findings: it sorts each finding and applies the fixes. A session that resumes a review has no memory of the grill, so it contests only with files. The **TODO gate** is `arch:sub-todo.md` Step 6, where the human reads the drafts and approves each row.

## Isolation

1. Start each Goldfish with a new `Agent` call, never a fork. In Codex, use `fork_turns: "none"` or `fork_context: false`, as the tool schema allows.
2. Give each Goldfish its lens and every absolute path it may read, with `~` and `${CLAUDE_PLUGIN_ROOT}` resolved; never a glob it must resolve. A lens that must search the source gets the absolute root of the repo. Give it no transcript, no drafting reason, no earlier finding or tag, and no memory. A list of headings to look at is allowed; the reason they were picked is not.
3. A Goldfish is read-only on the notes and on the source, and writes no file. It returns its findings as its final message; the caller writes them to disk.
4. Start all Goldfish of one round in one assistant message, so they run in parallel. A retry (§ A failed reviewer) may go in a later message of the same round.
5. If the host cannot start a fresh agent, stop. Tell the user that a review in the same context is not a Goldfish review.

## A failed reviewer

A Goldfish that times out, fails, or returns no report did not review. Start it once more. If it fails again, record it as `not run` with the reason. A `not run` lens never counts as a lens with zero findings, and its run is not clean.

## Every lens says what it checked

Each lens ends with one line per check it ran. With no finding, the line is `none — <what it checked>`, for example `none — 14 claims extracted, 91 pairs checked`. An empty section is a skipped check, not a clean draft. The line also gives the lens a legal way to find nothing, so it does not invent a finding.

## Severity

| Severity | Meaning | Stops a clean run |
|---|---|---|
| `blocker` | The implementer builds the wrong thing, or cannot build it without a design decision | yes |
| `major` | A reader must guess, or a case that the draft names has no answer | yes |
| `nit` | Wording or form; the behavior is clear | no |

A finding needs its proof: the scenario that fails, or, for a comprehension gap, the question the text leaves open. A finding without one is a `nit`.

Rate by the main path: the human reads the draft, approves it, and the implementer builds it. A case that only a crash, a resume, a renumber, or a second run reaches is a `nit`, unless it ships wrong code or loses a decision the human made. Each Goldfish prompt carries this rule, because a Goldfish does not read this file.

## Resolve — the author sorts each finding

Give each finding one tag:

| Tag | When | What happens |
|---|---|---|
| `FIX` | The finding is valid | Edit the draft. Write the edit in the round file |
| `CONTEST` | The finding is wrong, and a file the Goldfish could read proves it | Cite the file and the symbol, or the line of the draft. No edit |
| `ESCALATE` | The proof is outside every file the Goldfish could read — a team convention, a spoken decision — or the finding is on text the human wrote or approved | No edit. The human decides at the TODO gate |
| `DECLINE` | A `nit` that is not worth an edit | No edit |

Five rules apply to the tags:

- **A contest must be checkable.** "This was intentional" is not proof, and neither is the wish to defend your own draft. No citation → `ESCALATE` or `FIX`.
- **Do not contest a comprehension gap.** If a fresh reader cannot follow the draft, the human reader cannot either, and the draft is missing context.
- **Do not add text only for a Goldfish.** This rule does not apply to the comprehension lens. A fact that the implementer reads in the source, and only a zero-context reviewer misses, is `ESCALATE`, not new text.
- **Text the human wrote or approved is never a `FIX`.** Tag it `ESCALATE`, so the human sees the finding and keeps the decision.
- **Do not change a severity.** To call a `blocker` a `nit`, contest it and give the reason.

## Rounds

A **lens instance** is one lens over one input set: the comprehension lens of one row, the critic lens of one stream. Findings are kept per row, in `<review-dir>/TODO-N/`; a finding of a stream or a run is copied into each row it names, or into every row of the run when it names none.

A round:

1. Start each lens instance that has no clean run on its current input. An edit made only for a `nit` does not change the input for this rule. Every other instance is done.
2. Collect the findings and tag each one. A finding tagged `CONTEST`, `ESCALATE`, or `DECLINE` is settled from that moment, in this round too.
3. Write `<review-dir>/TODO-N/round-<k>.md` for each row the round touched: the status of each lens instance on that row, and each finding with its id, severity, heading, and tag. The id is the round plus a slug that names the place and the problem: `r2-s1-2-retry-limit-unset`.
4. Apply every `FIX` edit, a `nit` too.

The rules of the loop:

- **Settled stays settled.** A later Goldfish that raises a settled problem under the same heading does not open it again.
- **Fixed is not settled.** If a later Goldfish raises the same problem at the same place, the fix failed. Open the finding again.
- **A clean run:** the instance raised no `blocker` or `major` that is not settled, and it was not `not run`. Decide this before you apply the edits of that round.
- **Converged:** every lens instance is done.
- **Churn:** a new finding sits under the heading of an applied fix, and the text before that fix did not have the problem. Judge it from the `FIX` edit in the earlier round file; do not revert to test it. Stop at the first churn.
- **Cap:** 5 rounds.
- **Stale:** an edit to a draft that the author makes outside a round, and a `revise` that changes the pair, delete the row's `resolve.md`. A row folder with round files and no `resolve.md` continues at its next round, and its settled findings carry over.

On cap or churn, stop the loop. The open findings go to the human at the TODO gate, under the escalated ones.

## The report

After the last round, the caller writes `<review-dir>/TODO-N/resolve.md` for each row from its round files. The round files keep the fixed and declined findings.

```markdown
# Goldfish review — TODO-N

Result: converged after <k> rounds | stopped at cap | stopped on churn
Lenses: <lens instance>: done | not run (<reason>)

## Paraphrase
<the last comprehension paraphrase of this row, verbatim>

## Escalated — the human decides
- <id> · <severity> · <section> — <the finding> — <why no file proves it, or the human text it touches>

## Open — cap or churn
- <id> · <severity> · <section> — <the finding> — <the rounds it came back in>

## Contested — the author's own verdict
- <id> · <severity> · <section> — <the finding> — <the file:line or draft line that proves it wrong>
```

An empty section reads `none`.

The TODO gate appends each human correction to `<review-dir>/TODO-N/corrections.md`, one line per change: `<date> · <section> — <what the human changed>`. That file survives a stale `resolve.md`. The author reads it in every later round and tags a finding on that text `ESCALATE`.
