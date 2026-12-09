---
name: mental-model
description: Break a whole system into a few small linked pieces, give each piece a known pattern (workflow, state machine, command, event log, queue and worker, scheduler, reconcile loop, store, cache, gateway, lease), and draw the bird view with the open questions each pattern raises. Use for "mental model of this system", "bird view", "break the system into pieces", "how do the parts fit together", "map this service", or `/mental-model <system>`. One mechanism or one task status is `tell-me`; data movement only is `dataflow`; the states of one machine are `state-machine`.
---

# mental-model

**A system is easy to think about when it is a few pieces, each piece is a pattern the reader already knows, and each link says what moves.**

## Steps

1. **Fix the boundary.** Name the system, the question the operator asks (default: "how do the parts fit together?"), and the entry points: HTTP routes, CLI commands, consumers, cron jobs, `main`. When the code of the system is not in the working directories, ask the operator for its path, and do not draw a map from general knowledge. Done when each entry point has a `file:line`.
2. **Find the pieces.** Follow each entry point to the code that owns a responsibility, the stores it writes, and the external systems it calls. A piece is one responsibility with a name from the code. Keep at most 9 pieces at the top level. Merge small pieces, and mark a large piece as `zoom` for its own map later. Done when every entry point lands in a piece.
3. **Give each piece a pattern.** Match the signals in the code to a row of [patterns.md](references/patterns.md). A piece that matches two patterns is two pieces: split it. When no row fits, write `plain` and the reason. Do not force a pattern. Done when each piece has one pattern and the code signal that proves it.
4. **Link the pieces.** Each link has a kind from [Link kinds](#link-kinds), the payload that moves, and a `file:line`. A link without a payload is not a link: remove it. Done when every piece has at least one link, or the map says why it stands alone.
5. **Ask the pattern questions.** Each pattern row lists the questions that the pattern always raises. Answer each one from the code. A question the code does not answer goes under `Open questions`. Done when each question has an answer with a source, or an open question.
6. **Write the map** in [Frame](#frame). Write `mental-model-<system>.md` to the scratchpad, or to `.notes/` when the repo has one. Done when the map has at most 80 lines and every claim cites a source or says `assumption`.
7. **Hand it over** through `agent-to-user`. Done when the reply gives the path, the piece count, and the most important open question.

## Link kinds

| Kind | Meaning | Arrow label |
|---|---|---|
| `calls` | sync request and reply | `--calls Op(args)-->` |
| `sends` | async job or message, one receiver | `--sends Job-->` |
| `emits` | event, zero or many readers | `--emits Event-->` |
| `writes` / `reads` | data at rest in a store | `--writes row-->` |
| `triggers` | time starts the work | `--every 15m-->` |

## Frame

```markdown
# <system>: <the system in one sentence>
Question: <what the operator asked> · Entry: <entry points>

## Bird view
<one figure: each box is a piece with its pattern; each arrow has a link kind and a payload>

## Pieces
| Piece | Pattern | Owns | Source |
|---|---|---|---|
| <name from code> | <pattern> | <the one responsibility> | <file:line> |

## Inside the pieces
<only for a piece whose pattern has a shape: the states and transitions of a state machine, the steps of a workflow. Use the notation of the pattern row.>

## Open questions
- <pattern question the code does not answer> — <piece>

## Zoom next
- <a piece marked zoom, and why>

## Not checked
- <what was not read or run>
```

- Put the pattern in the box label, for example `[Order · state machine]`, so the figure reads alone.
- Keep the figure at 9 boxes or fewer. A larger system needs a `Zoom next` entry, not a larger figure.
- A state machine with more than 3 states goes to the `state-machine` skill for its rules.
