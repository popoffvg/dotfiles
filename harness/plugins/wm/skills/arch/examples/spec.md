---
status: init                   # init → review → impl. Phase machine: ref-write.md § Status
approve: increment             # increment | todo | none — what the human approves during impl. ref-write.md § Approval
where: in-place                # in-place | worktree — the checkout impl writes into; worktree = one tree per stream. ref-write.md § Where the work happens
branch: feat/auth-refresh      # the branch this spec belongs to; set once at init. ref-write.md § Spec ownership by branch
drives: A stolen refresh token stops working the moment the real client refreshes.   # one sentence — what this work delivers, user-facing
---

# Spec

> A filled `<notes-dir>/spec.md`. Copy the file, replace the content, delete the `>` lines — each one
> states the rules for the section above it. The contract around the file — status machine, the gate,
> streams and TODO ordering, the readiness checklist — is `arch:ref-write.md`.
> The line budget and the over-budget rule are in the `spec.md` row of the readiness checklist in `arch:ref-write.md` § Spec-Readiness Checklist.
> The prose follows `harness-dev:text-style`, and — because a human reads this file to make a
> decision — the ASD-STE100 rules for that human half.

## Description

The components, the token's lifecycle, and the refresh flow are drawn in `@CONCEPTS.md`.

`/auth/refresh` hands back a new access token and keeps the same refresh token alive forever, so a
leaked refresh token is a permanent account key. Nothing in the store can tell a replay from a
legitimate call. This spec rotates the refresh token on every exchange and revokes the session when
a spent one comes back, behind the existing `auth.v2` flag.

> 2–5 sentences. Name the entry point the request actually enters (`/auth/refresh`, the handler, the
> subscriber) — not the top of a file.
> **Draw nothing here.** App architecture, data flow, and the flow this work changes are diagrams,
> and they live in the sibling `@CONCEPTS.md`, drawn with the `show-me` skill (example:
> `examples/concepts.md`). Mention the file, and write the Description as the prose a reader lands on
> after looking at it.
> Terms live in the sibling `@GLOSSARY.md`, patterns in the sibling `@PATTERNS.md` — mentioned here,
> restated never.

## Goal

A stolen refresh token stops working the moment the real client refreshes: every exchange mints a
new pair and invalidates the previous token, and a replayed token revokes the whole session instead
of minting a pair. Everything stays behind the `auth.v2` flag, so the old path is one config change
away.

> Plain language, 2–5 sentences, no IDs and no TODO references.
> It must contain the **one-sentence trace** — entry to exit in one line. A flow you cannot state in
> one sentence is a flow you have not understood (`ref-write.md` § Reading chain).

## What we're NOT doing

- SDK auto-retry on a 401 — the app still routes to the login screen until the `auth.v2` clients ship; separate spec.
- Refresh-token binding to device or IP — needs a device registry that does not exist.
- Rate limiting on `/auth/refresh` — the gateway limiter already covers `/auth/*`; walked past deliberately.

> Say what you walked past, so a gap reads as intentional rather than missed (`ref-write.md`
> § Reading chain, step 4).
> Decisions live in `adr/` as ADRs, open questions as sections of `QUESTIONS.md` — never as sections here.
> A choice made while writing this spec that has no ADR yet is unrecorded: record it with the `adr`
> skill, then continue.

## TODO List (the ledger)

### Stream S1 — refresh-rotation

**Scenario:** A client that refreshes gets a new `TokenPair`, and its previous refresh token stops working.

**E2E:** `POST /auth/refresh` on the running server returns a refresh token different from the one it was called with, and the old one gets `401` — landed by TODO-S1-2.

#### TODO-S1-1
**Layer:** L0 — leaf

**Outcome:** A rotation swaps the stored refresh token only while the presented token is the current one.

**Concretely:**

| Today | After |
|---|---|
| `Store.Rotate` overwrites the stored token and returns the new pair, so the same token works twice. | The swap fires only while the presented token is still the current one, and reports a spent token to the caller. |

**Done when:** the store test rotates a token twice and the second call gets "spent" and no new pair.

**Commit:** `auth: swap the refresh token only while it is current`

**Why:** Without a conditional swap two exchanges of one token both succeed, and no later step can tell a replay from a legitimate call.

#### TODO-S1-2
**Layer:** L1 — calls the store

**Outcome:** `RotateToken` returns a new `TokenPair` and emits `TokenRotated`.

**Concretely:**

| Today | After |
|---|---|
| The handler re-signs the access token and hands back the same refresh token. | The handler mints a fresh pair through the store's conditional swap and emits `TokenRotated`. |

**Done when:** the stream's E2E test passes.

**Commit:** `auth: rotate the refresh token on every exchange`

**Why:** Rotation is what makes the conditional swap reachable — without a new token per exchange, TODO-S1-1 protects nothing.

### Stream S2 — replay-revoke

**Scenario:** A replayed refresh token revokes the whole `Session` and mints no `TokenPair`.

**E2E:** replaying a spent refresh token on `POST /auth/refresh` gets `401`, and the next call with the session's current token also gets `401` — landed by TODO-S2-1.

#### TODO-S2-1
**Layer:** L0 — leaf

**Outcome:** A spent refresh token leaves the `Session` revoked.

**Concretely:**

| Today | After |
|---|---|
| A spent token reaches the store's "spent" result and the handler answers `401`; the session stays alive. | The store revokes the session in the same transaction that reports the spent token. |

**Done when:** the stream's E2E test passes.

**Commit:** `auth: revoke the session on a replayed refresh token`

**Why:** A `401` alone lets the thief retry with the token the real client got next; only a revoked session ends both.

> Index only — outcomes, not bodies. Each row is a discussion object the user aligns on before any
> body is drafted; the bodies in `todos/TODO-N.md` restate the outcome verbatim.
>
> **Stream** — one `### Stream S<s> — <slug>` heading per user scenario, the rows of that stream
> under it in stack order (`ref-write.md` § Streams). **Scenario** is `<actor> can <capability>` in
> `GLOSSARY.md` terms. **E2E** names the check through the real entry point and the TODO that lands it.
>
> **Layer** — the `Ln` depth inside the stream: `L0` is a leaf, `Ln` calls something below it
> (`ref-write.md` § TODO ordering inside a stream).
>
> **Outcome** — a post-condition (what is true after), ≤ 25 words, `GLOSSARY.md` terms verbatim, no
> implementation nouns. Full rules: `change-review` § Outcome. A row hiding an "and" splits; two
> rows sharing an outcome merge.
>
> **`Concretely` is the plain-language twin of `Outcome`, and it is not optional.** `Concretely` is written
> for a reader who does not hold the design: a two-column
> **Today | After** table, then one **Done when** line.
>
> |  | **Today** | **After** |
> |---|---|---|
> | Holds | the current behaviour, one or two sentences | the same behaviour once the row lands, in a verb a non-author would use (*moves, deletes, teaches, throws away, puts the choice in the user's hands*) |
> | Wrong when | it could be written without opening the repo | it says *improves, handles, wires up* |
>
> **Done when** goes on its own line below the table: the observable check. It is wrong when nobody
> can run it. A pure refactor's is often *"output is byte-identical before and after"* — a real
> check, and the strongest one such a row can have.
>
> One row in the table. Two rows means two TODOs. The columns compare the *same* behaviour, so a
> reader sees the change by reading across. Module and symbol names are **allowed here** and banned
> in `Outcome` only — they are what makes "today" concrete.
>
> **Commit** — a ≤ 72-char imperative subject. **Why** — the commit body: the problem or constraint
> that forced this commit, and what breaks without it.

## Plan

Rotation lands in the store first, where the conditional swap lives and can be tested with no HTTP.
The handler then mints through it and emits `TokenRotated`, which is the point the endpoint's
contract changes. The revoke builds on the same swap in its own stream. The `auth.v2` flag stays the
on/off switch throughout — no row removes the old path.

### Streams — execution order

| Stream | TODOs (stack order) | Waits for |
|---|---|---|
| S1 refresh-rotation | TODO-S1-1, TODO-S1-2 | — |
| S2 replay-revoke | TODO-S2-1 | TODO-S1-1 — revokes inside the conditional swap |

> The Plan is the target picture in 3–5 sentences, one per major branch of the work.
> One row per stream; the streams run in parallel, the TODOs of one stream in stack order.
> **Waits for** lists the `depends_on` TODOs of other streams, with the reason: `ref-write.md`
> § The stream table — the execution order.
>
> **spec.md ends after the Plan.** Four rules govern the prose of every section above — a symbol
> named in words at first use, an ordered list instead of rationale prose, a parameter table when the
> work adds a knob, a diagram when the change is structural: `ref-write.md` § Write it for a reader
> who does not hold your context.
