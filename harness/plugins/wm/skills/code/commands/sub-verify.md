# code — verify (the audit)

Run a Goldfish audit before implementation. Use `wm:GLOSSARY.md`, `arch:ref-write.md`, and `arch:sub-todo.md` for vocabulary, readiness, and TODO elements.

Obeys the shared subcommand rules — see `ref-subcommand-rules.md`.

## Execution

Resolve the absolute `<notes-dir>` and reviewer instruction paths. Use the host's fresh-context subagent mode for every reviewer. In Codex, use `fork_turns: "none"` or `fork_context: false`, according to the tool schema. In Claude, use a new `Agent` invocation. Give each reviewer its role, rubric, and evidence paths. Keep the existing role permissions.

Exclude the parent transcript, private drafting rationale, and prior reviewer verdicts. Use the assigned evidence for all project context. Keep session history and memory out of the review.

If the host cannot start isolated reviewers or a required review returns no result, name the reviewer and the reason in chat. Stop before you write `spec-verify.md` or change the spec status. Use the Phase 1b rule for a hypothesis checker that returns no verdict.

### Phase 0 — static gate (one call, no agent)

```
${CLAUDE_PLUGIN_ROOT}/bin/spec-lint.py <notes-dir>
```

It parses `spec.md` and both halves of every ledger row and prints every countable check with its
verdict. **Exit 1 → write the report `Result: NEEDS REVISION` with the findings under `## Checks`
and stop.**

Take the remedy each finding names — never a raised budget, never a loosened check.

**A green line is evidence the check ran.** The script prints every check, passed or failed, so a
missing id means a missing check rather than a clean corpus.

### Comprehension pass

Start one read-only reviewer at {medium}. Resolve the tier through the active harness effort ledger. Give it only the absolute path to `spec.md` and this task:

> Read the spec as a new reader. In your own words, state the current problem, what changes for the user, and how a reader can tell the work is complete. Cite the spec heading for each claim. Mark any part you cannot explain as unclear. After the paraphrase, list each gap with the heading or line, the question the text leaves open, and the edit that would answer it. Use only the spec as evidence.

Copy the paraphrase into `## Comprehension` even when it has no findings. Compare it with the written Description, Goal, and ledger. A gap is blocking when the text leaves the intended behavior, scope, or success criteria unclear. Record the passage and the required edit. Continue the audit to collect the other findings.

### Phase 1 — adversarial hunt (parallel agents)

After the comprehension pass, dispatch **one `spec-verifier` per TODO** and one cross-TODO agent.

**Run every spec verifier and hypothesis checker at {medium}.** Resolve {medium} through the active harness effort ledger. Use each named agent's `harness-effort`, not the caller's model.

Per-TODO:
```
Agent(subagent_type="wm:spec-verifier", prompt=
  "[VERIFY TODO-N] Hunt contradictions / missing-parts / edge-cases in the <notes-dir>/stream-<s>-<slug>/todos/TODO-N.md
   + TODO-N.agent.md pair and TODO-N.test.md. Use those files, the rules `~/.claude/scripts/wm-constraints.py
   <notes-dir>/adr` prints, and the evidence the rubric calls for. Follow ${CLAUDE_PLUGIN_ROOT}/skills/code/commands/sub-verify.md
   § Mission and § What the script cannot judge — the countable checks already ran, so report none of them.
   Run the claim pass first, then the missed-change pass. Return the claim table, the hypothesis
   table, and your findings.")
```

Cross-TODO — the contradiction agent. It reads `spec.md`, the live ADRs in `adr/`, and from **every** TODO: the ledger row, Outcome, Depends on, `## Files`, and the signatures in the `## Increments` diffs. Headers alone hide the conflicts: two TODOs give one function two signatures inside their diffs, not in their outcomes.
```
Agent(subagent_type="wm:spec-verifier", prompt=
  "[VERIFY CROSS] Read <notes-dir>/spec.md, the live ADRs in adr/, and every TODO's row, Outcome,
   Depends on, Files, and the signatures in its increment diffs.
   Run the claim pass over the whole set — pairwise, not per-TODO. Report every collision plus
   Depends-on cycles. Follow ${CLAUDE_PLUGIN_ROOT}/skills/code/commands/sub-verify.md § Mission.
   Return the claim table with your findings.")
```

### Phase 1b — verify every missed-change hypothesis (after Phase 1 returns)

Collect the hypothesis tables of every per-TODO agent. Drop a row whose file another TODO's `## Files` lists. Merge rows from any TODOs that name one `file:line` and one changed item, and name every such TODO in `source:` and `look:`. A checker that returns no verdict gives an UNSURE row. Spawn **one `wm:hypothesis-checker` per hypothesis, all in one message**:

```
Agent(subagent_type="wm:hypothesis-checker", prompt=
  "id: <slug>
   range: HEAD — the code before the spec lands
   at: <file:line of the search hit, or the search itself for a seam with no control>
   question: Must <file> change when TODO-N lands, while no TODO's Files lists it?
   source: missed-change — TODO-N <section>: <the item it changes and how>
   look: <notes-dir>/stream-<s>-<slug>/todos/TODO-N.md, TODO-N.agent.md, the seam the hypothesis names")
```

Do not skip a hypothesis because it looks unlikely. A hypothesis with no verdict is an unchecked place, and the report names it as UNSURE.

| Verdict | Becomes |
|---|---|
| CONFIRMED | a blocking finding under `## Missed changes`: the file, the TODO that must list it, the checker's Edit |
| UNSURE | a row under `## Missed changes` with what the checker could not decide; not blocking |
| REFUTED | a row in the hypothesis table only |

### Phase 2 — the naming pass (after the round returns)

Every round ends with one naming review over the names this spec **mints**, before `status` moves to
`impl`.

**Only the new names are in scope.** A term `GLOSSARY.md` marks `existing` names something the code
already calls that, and renaming it is a refactor with its own TODO — not a finding against this
spec. The gate reads each entry's `Status` field and judges the `new` terms alone
(the common `terms` skill). A glossary whose entries carry no `Status` is not ready for this
phase: fill it in first, or every existing name is re-litigated every round.

Run the mechanical half first — it hands the agent its list:

```
${CLAUDE_PLUGIN_ROOT}/bin/term-variants.py <notes-dir>/stream-*/todos/*.md <notes-dir>/spec.md
```

Exit 1 means one concept is spelled two ways (`idpId` beside `IdPID`). Each group is a finding: pick
the spelling `GLOSSARY.md` carries, and fix the others.

Then the judgment half, one agent over the whole corpus:

Resolve {light} through the active harness effort ledger for `wm:name-critic`.

```
Agent(subagent_type="wm:name-critic", prompt=
  "[NAME spec] Judge the names <notes-dir> MINTS, not a diff. In scope: every `## New terms` row,
   every `## Components` symbol marked `+`, and every symbol an `## Increments` diff adds,
   across all TODO pairs. Out of scope, silently: every term GLOSSARY.md marks `Status: existing`,
   and every symbol the code already carries — the diff modifies it, it does not name it.
   GLOSSARY.md is the domain vocabulary; a new name that contradicts a row there is a Failure.
   Also judge these term-variants groups, where the existing spelling wins: <term-variants.py output>.
   report: <notes-dir>/review/spec/name.md")
```

A Failure keeps the spec at `review`: fold the renames into the pair and `GLOSSARY.md` together, then
re-run this phase alone — a rename cannot break a countable check that already passed.

## Mission — hunt three failure modes (Phase 1)

Find what breaks the spec before code does. **Contradictions come first:** the claim pass below runs before any missing-part or edge-case reading.

### 1. Contradictions — run the claim pass

**Step 1 — extract claims.** Read the TODO (per-TODO agent) or the whole set (cross agent) and write one row per claim. A claim is any statement the implementation must honour:

| Kind | Where it hides | Example claim |
|---|---|---|
| Signature | `## Increments` diffs | `loadSpec(dir: string): Spec` |
| Term meaning | Outcome, a printed rule, GLOSSARY row | `"stream" = one user scenario covered end to end by a chain of TODOs` |
| File ownership | `## Files`, increment **Files** | `TODO-S1-3 rewrites src/gate.ts` |
| Order | `Depends on`, stream table, increment `n` | `TODO-S1-5 lands after TODO-S1-2` |
| State transition | Outcome, increment summary, **Surprises** | `status moves review → impl` |
| Decision | the Properties of the `adr/` ADRs | `no new dependency in the plugin dir` |

**Step 2 — collide pairwise.** Compare every claim against every other claim of the same kind. A collision is two claims that cannot both hold:

- same symbol, two signatures (or one call site passing the other TODO's arity)
- same term, two meanings
- same file changed by two streams with no `depends_on` between them
- an order claim whose edge reverses another, or closes a `Depends on` cycle
- a state transition whose start state an earlier Outcome already consumed
- a Decision that a TODO's diff violates

**Step 3 — report the collision, not the suspicion.** Each contradiction names both sides with `TODO-N § section` and quotes the two conflicting lines verbatim. Then state which one the rest of the spec supports, and the edit to the loser.

**Step 4 — report the pass itself.** The `## Contradictions` section is never left blank. With no collision, write `none — N claims extracted, M pairs checked` so the reader can tell a clean spec from a skipped hunt.

### 2. Missing parts

**The public surface.** For each package the spec changes, list every public symbol its TODOs create and the caller each one names (the Component tree section of `show-me` `references/show-code.md`, "Every public member names its caller"). A public symbol with no `called by` or `implements`, a planned caller with no link to the design step that calls it, a caller that is only a test, or a caller that calls several public members in a fixed order to keep one invariant, is a finding: the edit makes it private or folds the sequence into one operation.

Work the Goal implies but no TODO covers: error paths, teardown for every setup, a caller left unmigrated after a signature change, auth/validation on a new boundary, a persistence write with no read, config referenced but never defined.

**Missed changes — the hypothesis pass (per-TODO agent).** A TODO misses a change when a file must change for its Outcome to hold, but no TODO's `## Files` lists that file. Do not judge these places. Write each one as a hypothesis; Phase 1b verifies every one.

1. List what the TODO changes: each symbol whose name, signature, or meaning changes or goes away; each new enum value, kind, row, or command; each changed file format, config key, flag, or path.
2. Search the repo for each item at every seam below. Use the item's name, its old name, and its string forms.
3. Write one hypothesis for each hit in a file that this pair's `## Files` does not list. Ground each one in its hit. The caller drops the hits that another TODO lists.
4. Give every seam that returns no hit a positive control: the same search for an item that exists, and its hit. No control → write the seam as a hypothesis with `at:` set to the search and the question "Does a file at this seam use <item>?".

| Seam | Search for | A missed change |
|---|---|---|
| Callers | each use of the changed symbol | a caller still passes the old arguments |
| Siblings | other implementations of the same interface, other cases of the same switch, other rows of the same table | a new enum value with no case in a switch in another package |
| Registries | the places that list the item: a router, a help table, an index, a manifest, DI wiring, a codegen input | a new command that the help table does not show |
| Counterparts | the other half: read for a write, decode for an encode, teardown for a setup, the client for a server, a down migration for an up | a new field that is written but never read |
| Tests and fixtures | tests, golden files, and fixtures that assert the old behavior | a golden file that still holds the old output |
| Docs and config | README, `GLOSSARY.md`, docs, env files, CI, deploy manifests | a renamed flag that the deploy manifest still sets |

Return the hypotheses as a table, at most 15 per TODO, in this order: production code, registries, tests, docs. Give the count of rows dropped by the cap. Each row has a slug id that names the place and the item (`help-table-misses-sync-command`), the `file:line`, the changed item, the seam, and the yes/no question. Report the count of seams searched beside it, so a reader can tell an empty table from a skipped pass.

### 3. Edge cases

Inputs and states the outcomes ignore: empty/nil/zero, concurrent access, retry/idempotency, partial failure, boundary limits (TTL, size, count), first-run vs steady-state, ordering.

Each finding names the exact TODO/section, states the concrete scenario that fails, and the edit that closes it. A finding without a reproducing scenario is a nit, not a blocker.
## What the script cannot judge — the agents' second job

`spec-lint.py` rules on every countable field. What is left needs a reader, so each per-TODO agent
carries it beside the three hunts. Each one is a hard block when it fires.

**A body in an increment diff.** Read every ```diff for
content that *is* the implementation rather than the surface a caller sees: a function body, a loop
or branch chain, a shell script, a SQL query, a regex, a fixture, a table of literal expected
values, a test file's assertions. The edit is the same each time — delete the body, keep the
signature, move each decision a reader cannot guess into the increment's **Surprises**, and use a plain contract block
when the file has no surface at all (`arch:ref-todo-sections.md` § A diff carries the surface, not a
body).
**The one legal body is one the human asked for**, and it carries a `**Body requested:**` bullet
naming the symbol. Judge `## Autotest` by the rule *Cases, never the test* in `arch:examples/todo-test.md` § Autotest.

**Self-containment.** Read one TODO with `spec.md` and the `adr/` ADRs closed and the printed
rule set open — that is what the implementer sees. A term or a test expectation knowable only from
the closed files is a missing restatement, named as the finding.

**Readable at one pass — the human half only.** `TODO-N.md` is written under the ASD-STE100 rules (`~/.claude/rules/language.md`)
(`arch:ref-todo-sections.md` § Every prose line). Read them —
`~/.claude/rules/language.md` — then judge every prose line against them: Outcome,
`New terms` **Meaning**, `Components` **Role** and **Change**, `Autotest` cases, each `### Commit` **Body**. Apply its own test:
read the first sentence of each section, then the bold phrases, and rule whether that skim carries
the approval decision. Two ideas in one sentence, a stacked clause chain, a metaphor standing in for
a plain word, and a fact restated a second way each fire. A finding quotes the sentence and gives the
rewrite, never "tighten this". The agent half is out of scope.

**Over-statement, the same gate in reverse.** It fires when a rule was copied out of the printed rule
set into a TODO, when spec Description/Goal prose was copied into the human half, or when
an increment diff carries a symbol no component claims. Name the cut, never a move into the agent
half — that half has no line budget to absorb it.

**A `new` that a search refutes.** `spec-lint.py` counts the **Extends** bullet; only a reader can
check its claim. For each increment whose **Extends** is `new`, search the repo for the subject's
existing state machine, gateway, table, or helper — the subject's domain word, its states, its
external system — and read `PATTERNS.md` § Need → use. A symbol the increment could grow instead is
a hard block: name it, `file:line`, and rewrite the increment as a change to it — a new transition,
method, or row. A `new` that names no checked symbol is the same block.

**A rule that is not a rule.** A decision no increment in any TODO can violate is a fact, not a
constraint: the finding is to retype that note as `fact`, and the generator then skips it
(`arch:ref-todo-sections.md` § Constraints).

**Scope discipline.** The TODOs align with the current Goal — no unrelated expansion, and no missing
blocker TODO that the referenced files surface.

**Test honesty.** Read **Files** per TODO and classify its surface. A file in a category below cannot
justify `Manual test: skip` with "covered by unit tests", and its Autotest command has to run against
the boundary that changed — `go test ./pkg/server/...` for an RPC change, not `./pkg/types/...`. When
a TODO claims existing tests cover it, open one of those files and confirm it asserts the changed
behavior.

| Category | Match signal | Required |
|---|---|---|
| RPC / gRPC handler | server, handler, `*_grpc.pb.go`, `pb.RegisterX`, `mux.Handle`, `http.HandlerFunc` | integration test OR manual test with concrete request/response |
| Persistence | rocksdb, sqlite, sql.DB, KV store, migration, schema | manual test verifying state survives restart, OR integration test with real backend |
| Cross-process / IPC | gRPC client+server, message queue, pubsub, websocket | e2e test crossing the boundary, OR manual test from a real client |
| Code generation | `.proto`, `buf.gen.yaml`, generator templates | manual test: regenerate, build downstream, verify wire bytes |
| Concurrency primitive | new goroutine, lock, channel, atomic | `go test -race` OR explicit justification why a race is impossible |
| External integration | k8s, S3, OAuth, HTTP client to third party | manual test or recorded fixture — never "unit-tested" alone |
| UI / frontend | `.vue`, `.tsx`, `.svelte`, css | manual test with screenshot or browser steps |

**An E2E deferral is legal only when the named TODO carries the case.** `none — observable only via
TODO-S1-3` binds TODO-S1-3's `TODO-S1-3.test.md` `## Autotest` `E2E` to a case that asserts this path. The other deferral rules, among them that a `Manual test` never counts, are in `arch:examples/todo-test.md` § Autotest.

## Output contract

Return this report as the final message (the caller persists it to `<notes-dir>/spec-verify.md`):

```markdown
# Spec Verification Report

Date: YYYY-MM-DD HH:MM
Result: READY | NEEDS REVISION

## Summary
- <1-3 bullets>

## Comprehension
- <the reviewer's paraphrase of the current problem, user-visible change, and success criteria>
- <gap: spec heading or line, the open question, whether it blocks, and the required edit>

## Contradictions
Claim pass: <N> claims extracted, <M> pairs checked.
- <TODO-A § section vs TODO-B § section — the two quoted lines + which side the spec supports + the edit to the loser>

## Missing parts
- <what the Goal implies + which TODO should cover it + the edit>

## Missed changes
Hypothesis pass: <N> raised, <C> confirmed, <U> unsure, <R> refuted, over <S> seams.
- <file:line — the changed item — the TODO whose Files must list it — the checker's Edit>  (CONFIRMED, blocking)
- <file:line — what the checker could not decide>  (UNSURE)

| Id | At | Seam | Question | Verdict |
|---|---|---|---|---|
| <slug> | <file:line> | <seam> | <the yes/no question> | CONFIRMED \| REFUTED \| UNSURE |

## Edge cases
- <the ignored input/state + the TODO whose Outcome must handle it + how>

## Readability
- <TODO-N § section — the quoted sentence + the rewrite; `none` when the half passes the skim test>

## Checks
- <the spec-lint.py verdict lines, verbatim — every check id, passed or failed>

## Required spec edits
- <specific change request>
```

## Verdict + transition (caller, after the agents return)

Decide and transition immediately — no generic follow-up question.

- **READY** — all blocking checks pass, no critical unknowns → transition the spec frontmatter `status` to `impl`. `jj commit -m "Spec verification passed"` in `<notes-dir>`.
- **NEEDS REVISION** — ≥1 blocking issue or unclear dependency → stay at `review` with concise feedback. `jj commit -m "Spec verification failed"`. **Any collision from the claim pass is blocking.** **Any CONFIRMED missed change is blocking.**

Report the next command (`/code todo` or `/code impl`) plus the blocking list. Strict on blockers, concise on style nits.
