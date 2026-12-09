---
name: to-user
description: Hand work to the operator as a self-contained file they read cold and answer outside the chat — a markdown file in the editor, or an interactive HTML page in the Claude Desktop panel. The file first explains the topic from zero, then asks. Use for a batch of items that each need a verdict or reply ("list the PR comments with recommended answers", "give me a file to decide on each"), a findings or status handoff ("write up what you found", "explain it to me in a file"), a draft they rewrite in their own words ("draft it and I'll edit it"), and the open choices of an artifact, page, deck, or design before you build it — palette, typefaces, navigation, theme, fidelity to a source file. A file that only explains and asks nothing is `tell-me`.
allowed-tools: Skill
version: 1.0.0
---

# to-user

**The operator reads the file cold.** They did not see the code, the chat, or the research. A question without a model of the topic gets a guess, not an answer. So the file explains first and asks second: the Explain section builds the model, and each item then uses it.

Take the medium and the answer channel from `agent-to-user`. Take each figure from `show-me`. Apply the ASD-STE100 rules to every field.

## Steps

1. **Load `agent-to-user`.** Its environment row gives the medium and the figure forms. Done when the medium is known.
2. **Read before you write.** Open every source the items touch: the thread, the diff, the code, the notes, the chat. A fact you did not read this session goes under Not checked. Done when every claim has a source.
3. **Write Explain first.** Pick the approach of the `tell-me` skill that fits the topic ([Approaches](../tell-me/SKILL.md#approaches)): Gap for work in progress, Mechanism for how a thing works, Reasons for a design choice, and so on. Fill [Explain](#explain) with it, at most 300 words of prose. Done when a reader who stops after Explain can say what the thing is, how it works today, and why the file asks anything.
4. **Write the items** as [blocks](#block). Each block uses the words and parts that Explain defined, and adds only what is local to that item. Done when a reader who sees Explain and one `[decide]` block can say what each option changes.
5. **Hand it over through `agent-to-user`**, in the row "Draft or decision file the operator edits". Name the file for the task: `pr-answers`, `decisions`, `findings`. Put it in the repo, or in the scratchpad when no repo owns it. Tell the operator the path, how many items need an answer, and how to answer. Run `check-answers` on the answers. Done when the file is on screen.

Open design choices before a build go through the same steps, also inside another skill. Build from the answers.

## File shape

```markdown
# <task in plain words>: <what the operator must do, in one sentence>

## Explain

### In one sentence
<what the thing is and why it exists — no symbol names>

### The rule
<the one fact that always holds: at most 3 nouns and 1 verb>

### The parts
<one show-me figure: at most 7 boxes; each box says what the part does and its symbol or path; each arrow says what moves>

<the sections of the tell-me approach: for example "Should be vs is" for Gap, "How it works" and "One example" for Mechanism>

### Why you get this file
<what is open, and what the operator must do: "Answer 3 of 5 items; 2 are for your information.">

## Terms

- **<term>** — <what it is and what it does>

## Items

<blocks: [do] first, then [decide], then [review], then [info]>

## Not checked

- <what was not opened, run, or verified>
```

### Explain

- Explain is the model that every item needs. A fact that two items need goes here once, and the items refer to it by the part name.
- Write The rule before any detail. When you cannot write it in 3 nouns and 1 verb, read more.
- Gloss each term once, where the file first uses it: plain words first, the symbol after.
- Show the real artifact where it helps: the payload, the row, the state file, the comment thread.
- Explain holds no options and no recommendation. It describes the state today.

### Terms and Not checked

- **Terms** lists every symbol, project word, and abbreviation that the file uses. Omit it when there are none.
- **Not checked** is required. It tells the operator how far to trust the file.

## Item kinds

| Kind | Title tag | Slot | Empty slot means |
| --- | --- | --- | --- |
| Decide — pick an option, or send a reply | `[decide]` | `**Answer:**` | not answered yet |
| Review — the work is done, check it | `[review]` | `**Comment:**` | accept |
| Inform — a fact to know, no action | `[info]` | none | — |
| Do — a step only the operator can take: log in, grant access, enter a secret | `[do]` | `**Result:**` | not done yet |

## Block

```markdown
### 1. [decide] <the question, in plain words, ending with "?">

- **Source:** [thread](<url>) · `path/to/file.go:42` — <where this comes from, in words>
- **Original:** > <verbatim text>
- **Where it sits:** <the part of Explain this item touches, and what is different about this case>
- **Why asked:** <the fork>. <what the operator faces on the path you do not recommend>. If empty: <your default>.
- **Options:**

  | Option | What changes | <plain-word dimension> |
  | --- | --- | --- |
  | A — <name> | <effect the operator sees> | … |
  | B — <name> | <effect the operator sees> | … |

- **Recommended:** <A, or the reply ready to send> — <what the operator faces on this path, one sentence>

**Answer:**

---
```

- **Source** — a link or `file:line`, plus words on where the item comes from.
- **Original** — verbatim. Omit it when the item has no source text.
- **Where it sits** — one or two sentences that tie the item to a part of Explain. Add a figure when the options touch more than one part, or when one sentence per option loses what the operator decides on.
- **Why asked** — at most three sentences. When neither path changes a behavior, an output, a contract, or a cost, there is no block: pick the path yourself.
- **Options** — each column header is a plain question ("Files touched", "Breaks callers?"). Each cell is a value read with no lookup.
- **Recommended** — the answer the operator would give after doing the work, acceptable as written. The slot below stays empty, so an answer tells consent apart from silence.
- `[review]` replaces Options and Recommended with **Done**: the change as a `diff` or a short list.
- `[info]` carries Source and Where it sits only.
- `[do]` carries Source, Why asked, and the step as one command or one link. When two steps clear the blocker, pick one. A question whose every option is an action outside the file is a `[do]`.

## Prose

A draft the operator rewrites — a spec section, a PR description, a changelog entry, an email — goes out as prose.

| The operator returns | Shape |
| --- | --- |
| a verdict per item | Explain, then blocks with empty slots |
| rewritten sentences | Explain, then the prose, above Not checked |
| both | Explain, the prose, then the choices as blocks under `## Open` |

Bracket the passages you are unsure of, so the operator reads those first.

## Deck review

One `[review]` block per slide, for the words the audience sees.

- **Source** is the slide anchor in the rendered deck (`deck.html:295`), not the outline.
- **Original** is the on-screen text. Say in Explain that speaker notes are left out.
- Empty `**Comment:**` means accept.
- Where the outline and the rendered deck differ, make the block `[decide]`, mark it **⚠ Divergence**, and give lettered options.
- Say per block what was cut to fit the slide, and where it went.
