---
name: test-suite
description: >
  One entry point for all testing work. Use when the user wants to design a test strategy
  (pairwise tiering across unit/integration/manual), enumerate scenarios before implementation,
  audit/score an existing test set for missed cases and readability, apply black-box
  techniques (equivalence partitioning, boundary values, decision tables, state transition,
  state-combination, property-based over a whole input domain), write BDD Given/When/Then
  scenarios, drive a feature/bug-fix spec-before-code
  (TDD), test a harness plugin in isolation, or run the verify phase where the user reviews an
  implementation. Invoke as `/test-suite <subcommand>`.
argument-hint: [create, write, verify — full list /test-suite:help]
---

# Test Suite — subcommand router

`/test-suite <subcommand>`. Pick the operation, read its reference, follow it. Default subcommand is
[`create`](references/sub-create.md). Most real tasks chain two or three.

## The output contract — read it first

[`references/ref-readable-output.md`](references/ref-readable-output.md) defines the shape every
document this skill writes must take, and every subcommand below fills it. Load it before
`create`, `write`, `case-design`, `bdd`, `tdd`, `review`, or `verify`.

## Subcommands

| `/test-suite …` | You need to… | Reference |
|---|---|---|
| [`create`](references/sub-create.md) *(default)* | Size a test set for a TODO/task with pairwise across unit / integration / manual tiers; ship every case as a Gherkin scenario: a unit pairwise outline and E2E scenarios. | [`references/sub-create.md`](references/sub-create.md) |
| [`write`](references/sub-write.md) | Enumerate the scenarios before implementation — a readable `.md` test set of Gherkin scenarios plus runnable feature files. | [`references/sub-write.md`](references/sub-write.md) |
| [`verify`](references/sub-verify.md) | Audit an existing test set for missed cases and readability — Ready / Not Ready verdict. | [`references/sub-verify.md`](references/sub-verify.md) |
| [`case-design`](references/sub-case-design.md) | Derive cases systematically — equivalence partitioning, boundary values, decision tables, state transition, state-combination, property-based. | [`references/sub-case-design.md`](references/sub-case-design.md) |
| [`bdd`](references/sub-bdd.md) | Shape integration/e2e cases as Cucumber Given/When/Then. | [`references/sub-bdd.md`](references/sub-bdd.md) |
| [`tdd`](references/sub-tdd.md) | Drive a feature or bug-fix spec-before-code with Red-Green-Refactor. | [`references/sub-tdd.md`](references/sub-tdd.md) |
| [`harness`](references/sub-harness.md) | Test a harness plugin in isolation — MCP server, unit tests, typecheck, Claude plugin loading. | [`references/sub-harness.md`](references/sub-harness.md) |
| [`review`](references/sub-review.md) | Run the verify phase — present results, let the user review an implementation against acceptance criteria. | [`references/sub-review.md`](references/sub-review.md) |

Supporting references (not direct subcommands): [`references/ref-readable-output.md`](references/ref-readable-output.md) — the output
contract for every subcommand; [`references/ref-property-based.md`](references/ref-property-based.md) — the
property-based technique in full, backing the `property-based` row of [`case-design`](references/sub-case-design.md).

## How they combine

- **[case-design](references/sub-case-design.md)** is the technique toolbox — it fills the scratch matrices that feed **[create](references/sub-create.md)** and **[write](references/sub-write.md)**.
- **[create](references/sub-create.md)** sizes the set across cost tiers with pairwise, then groups the rows into big cases; **[write](references/sub-write.md)** turns them into the `.md` scenarios and their runnable `.feature` copy.
- **[bdd](references/sub-bdd.md)** / **[tdd](references/sub-tdd.md)** govern *how* behavioural cases read and how implementation is driven from them.
- **[verify](references/sub-verify.md)** audits the finished set on both axes — coverage and readability — and returns Ready / Not Ready.
- **[harness](references/sub-harness.md)** and **[review](references/sub-review.md)** are standalone — execution (plugin smoke tests) and review (user sign-off), not case design.

Typical chain for a TODO: [`case-design`](references/sub-case-design.md) (derive) → [`create`](references/sub-create.md) (tier + pairwise) → [`write`](references/sub-write.md) (write artifacts) → [`verify`](references/sub-verify.md) (audit).

## Output shape — `examples/`

`examples/` holds one file per artifact this skill writes, over the same `POST /auth/refresh`
handler: [`examples/strategy-auth-refresh.md`](examples/strategy-auth-refresh.md) is the `.md`
test set — the function block, the Factors table and the unit pairwise outline, three big cases of Gherkin scenarios, coverage, and the prunes — and
[`examples/auth-refresh.feature`](examples/auth-refresh.feature) is its runnable copy.

Each example is the finished artifact filled with real content, and every piece of it carries its
own rules as a `>` block underneath in the `.md` and a `#` block above in the `.feature`: what that piece must do, what it must contain, when it is
wrong. Copy the file, replace the content, delete the rule lines. A rule about one section is
written there and nowhere else; `references/` holds only what no single piece owns.

Per-TODO output goes into `## Autotest` in `<notes-dir>/stream-<s>-<slug>/todos/TODO-N.test.md` and `## Manual test` in `<notes-dir>/stream-<s>-<slug>/todos/TODO-N.agent.md` (follow the `arch` skill's
`todo` subcommand) — cases as sentences, never test source; task-wide output goes to `<notes-dir>/test-strategy.md`.
